package factory

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/observability"
	"github.com/naren-chakraview/dim/internal/ordering"
	"github.com/naren-chakraview/dim/internal/steps"
	"github.com/naren-chakraview/dim/internal/tenant"
)

// Pipeline is a running multi-route pipeline. It is what startup builds, and what a route added
// or removed at runtime is wired into.
type Pipeline struct {
	Gens    map[string]*engine.GenerationManager
	Router  *MessageRouter
	Sources []SourceAdapter
	Sinks   []SinkAdapter

	// openLineage exports the runs of the routes that ask for it.
	openLineage *openLineageRouter

	// keeper keeps records and lineage; nil when the build has neither store.
	keeper *keeper

	// outputCh is the channel every route that names no sinks writes its results to; sinkChs holds
	// the channel of each named sink, and errorChs one channel per error sink (a named sink's error
	// channel is its own channel). The sinks read these, so a route added later writes to the same
	// sinks. lifetime is the context the route forwarders run under.
	outputCh       *engine.Channel
	outputBuilt    bool // a sink reads outputCh; without it, routes that name no sinks have nowhere to go
	sinkChs        map[string]*engine.Channel
	errorChs       map[string]*engine.Channel
	lifetime       context.Context
	sourcesDefined bool
	deadLetters    *deadLetters
	tracing        *observability.TracingProvider
	tenants        *tenant.Manager
	functions      steps.FunctionRuntime // nil when the instance has no database
}

// AddRoute builds a route that is not in the running pipeline and connects it to the running
// sinks. It returns the route's executor, which the caller starts. The route is registered with
// the router before it returns, so it receives messages once the caller starts the executor.
//
// A route can be added only where the running pipeline already has what it needs: its source must
// be running (or the config must define no sources, so messages name the route), and its error
// target must be a running sink. Anything else needs a restart, and is refused here.
func (p *Pipeline) AddRoute(ctx context.Context, name string, spec config.RouteSpec) (*engine.Executor, error) {
	if p.Router.Generation(name) != nil {
		return nil, fmt.Errorf("route %q is already running", name)
	}
	if err := p.checkConnected(spec); err != nil {
		return nil, err
	}
	source := ""
	if spec.From != "" && p.Router.HasSource(spec.From) {
		source = spec.From
	}
	var errCh *engine.Channel
	if spec.ErrorPath != nil {
		errCh = p.errorChs[spec.ErrorPath.Target]
	}
	out := routeOutput(p.lifetime, spec, p.outputCh, p.sinkChs)
	gm, err := newRouteGeneration(ctx, name, spec, out, errCh, p.tracing, p.tenants, p.functions)
	if err != nil {
		return nil, err
	}
	if err := p.keeper.set(name, spec); err != nil {
		return nil, err
	}
	if spec.ErrorPath != nil {
		p.deadLetters.register(name, errCh)
	}
	if err := p.Router.AddRoute(name, gm, source); err != nil {
		return nil, err
	}
	p.openLineage.configure(name, spec)
	return gm.GetActiveGeneration().Executor, nil
}

// checkConnected refuses a route that names a source or a sink that is not running.
func (p *Pipeline) checkConnected(spec config.RouteSpec) error {
	if p.sourcesDefined && !(spec.From != "" && p.Router.HasSource(spec.From)) {
		return fmt.Errorf("reads from source %q, which is not running: a source added to the config needs a restart", spec.From)
	}
	if spec.ErrorPath != nil {
		if _, ok := p.errorChs[spec.ErrorPath.Target]; !ok {
			return fmt.Errorf("error_path targets sink %q, which is not running: a sink added to the config needs a restart", spec.ErrorPath.Target)
		}
	}
	// A route delivers to the sinks it names, or to output.
	if len(spec.Sinks) == 0 && !p.sinkRuns(outputSinkName) {
		return fmt.Errorf("delivers to sink %q, which is not running: a sink added to the config needs a restart", outputSinkName)
	}
	for _, s := range spec.Sinks {
		if !p.sinkRuns(s) {
			return fmt.Errorf("sends to sink %q, which is not running: a sink added to the config needs a restart", s)
		}
	}
	return nil
}

// sinkRuns reports whether a sink that routes deliver to is running. The channel of the output sink is there
// even when nothing reads it.
func (p *Pipeline) sinkRuns(name string) bool {
	return p.sinkChs[name] != nil && (name != outputSinkName || p.outputBuilt)
}

// CheckRoute refuses a route that this pipeline could not run as it is written. The management API asks
// before it stores one. Unlike AddRoute it also wants the sink of on_export_failure: a stored route without
// one runs, and logs each event that it cannot deliver.
func (p *Pipeline) CheckRoute(spec config.RouteSpec) error {
	if err := p.checkConnected(spec); err != nil {
		return err
	}
	if ol := spec.OpenLineage; ol != nil && ol.Enabled && ol.OnExportFailure != "" && !p.sinkRuns(ol.OnExportFailure) {
		return fmt.Errorf("openlineage on_export_failure names sink %q, which is not running: a sink added to the config needs a restart", ol.OnExportFailure)
	}
	return nil
}

// RemoveRoute stops a route receiving messages and returns its generation manager, for the caller to
// drain. Messages already accepted by the route are finished by its executor.
func (p *Pipeline) RemoveRoute(name string) (*engine.GenerationManager, error) {
	gm := p.Router.Generation(name)
	if gm == nil {
		return nil, fmt.Errorf("route %q is not running", name)
	}
	p.Router.RemoveRoute(name)
	p.openLineage.remove(name)
	return gm, nil
}

// BuildExecutor builds a replacement executor for a running route, writing to the channels the
// route already uses. A hot reload takes over with it.
func (p *Pipeline) BuildExecutor(ctx context.Context, name string, spec config.RouteSpec, outputCh, errorCh *engine.Channel) (*engine.Executor, error) {
	ex, err := newRouteExecutor(ctx, name, spec, outputCh, errorCh, p.tracing, p.tenants, p.functions)
	if err != nil {
		return nil, err
	}
	if err := p.keeper.set(name, spec); err != nil {
		return nil, err
	}
	// A changed openlineage block restarts that route's export; an unchanged one keeps it.
	p.openLineage.configure(name, spec)
	return ex, nil
}

// newRouteGeneration builds a route's executor and wraps it in a generation manager. Startup and
// routes added at runtime both use it.
func newRouteGeneration(ctx context.Context, name string, spec config.RouteSpec, outputCh, errorCh *engine.Channel, tracing *observability.TracingProvider, tenants *tenant.Manager, fns steps.FunctionRuntime) (*engine.GenerationManager, error) {
	executor, err := newRouteExecutor(ctx, name, spec, outputCh, errorCh, tracing, tenants, fns)
	if err != nil {
		return nil, err
	}
	return engine.NewGenerationManager(name, executor, spec.RouteVersion, 3), nil
}

// newRouteExecutor is the one place a route's executor is constructed: its contracts, steps,
// worker count, retry policy, tenant limits and tracing. Startup, SIGHUP reload and runtime
// additions all build a route here, so they cannot diverge.
func newRouteExecutor(ctx context.Context, name string, spec config.RouteSpec, outputCh, errorCh *engine.Channel, tracing *observability.TracingProvider, tenants *tenant.Manager, fns steps.FunctionRuntime) (*engine.Executor, error) {
	stepsInstances, stepNames, err := buildRouteSteps(ctx, name, spec, fns)
	if err != nil {
		return nil, err
	}

	// Default to 4 workers for parallel processing; ordering=required constrains it to 1.
	numWorkers := ordering.GetWorkerCount(&spec, 4)
	if ordering.IsOrderingRequired(&spec) {
		log.Printf("[INFO] Route %q has ordering=required, constraining to 1 worker for serial processing", name)
	}

	var retryPolicy *engine.RetryPolicy
	if spec.Retry != nil {
		retryPolicy = &engine.RetryPolicy{
			MaxAttempts: spec.Retry.MaxAttempts,
			BackoffMs:   spec.Retry.BackoffMs,
			JitterMs:    spec.Retry.JitterMs,
		}
	}

	// Tenant isolation (M3.4+) when a tenant manager is provided and the route has a domain.
	domain := spec.Domain
	var rateLimiter *tenant.MessageRateLimiter
	var slotManager *tenant.WorkerSlotManager
	if tenants != nil && domain != "" {
		tenantCfg := tenants.GetTenant(domain)
		rateLimiter = tenant.NewMessageRateLimiter(tenants)
		slotManager = tenant.NewWorkerSlotManager(tenants)
		log.Printf("[INFO] Route %q: tenant isolation enabled for domain %q (rate_limit=%d msg/sec, worker_slots=%d)", name, domain, tenantCfg.MessageRateLimit, tenantCfg.WorkerSlots)
	}

	executorInputCh := engine.NewChannel(fmt.Sprintf("router-to-executor-%s", name), 100)
	if rateLimiter != nil || slotManager != nil {
		return engine.NewExecutorWithTenantLimiting(name, executorInputCh, outputCh, errorCh, stepsInstances, stepNames, numWorkers, retryPolicy, tracing, rateLimiter, slotManager, domain), nil
	}
	return engine.NewExecutorWithTracing(name, executorInputCh, outputCh, errorCh, stepsInstances, stepNames, numWorkers, retryPolicy, tracing), nil
}

// drainableSink is a sink that can write what it has queued before it stops.
type drainableSink interface {
	Drain(ctx context.Context) error
}

// Shutdown finishes the work the pipeline has accepted and returns when it is written, or when ctx
// ends. It cancels nothing: the caller cancels the pipeline's context once Shutdown returns. In
// pipeline order: sources stop taking input; routers forward what they hold; each route's
// executors finish what they hold; each sink writes what it holds.
func (p *Pipeline) Shutdown(ctx context.Context) error {
	for _, source := range p.Sources {
		if err := source.Stop(); err != nil {
			log.Printf("[WARN] error stopping source: %v", err)
		}
	}
	if err := p.Router.Drain(ctx); err != nil {
		return fmt.Errorf("routers did not drain: %w", err)
	}
	for name, gm := range p.Router.Generations() {
		if err := gm.DrainAll(ctx, drainTimeout(ctx)); err != nil {
			log.Printf("[WARN] route %q drain error: %v", name, err)
		}
	}
	for _, sink := range p.Sinks {
		d, ok := sink.(drainableSink)
		if !ok {
			log.Printf("[WARN] a sink cannot drain; its queued messages are dropped at stop")
			continue
		}
		if err := d.Drain(ctx); err != nil {
			return fmt.Errorf("sinks did not drain: %w", err)
		}
	}
	// Last: the routes and sinks have finished, so every run they produced can be sent.
	p.openLineage.shutdown()
	return nil
}

// drainTimeout is how long a generation may take to finish its in-flight work: the time left on ctx.
func drainTimeout(ctx context.Context) time.Duration {
	if d, ok := ctx.Deadline(); ok {
		return time.Until(d)
	}
	return 30 * time.Second
}

// buildRouteSteps builds a route's steps: its contracts first, then each step. Startup, reload and
// the management API's validation all build through here, so a route that builds at startup is the
// same route the API accepted.
func buildRouteSteps(ctx context.Context, name string, spec config.RouteSpec, fns steps.FunctionRuntime) ([]engine.Step, []string, error) {
	contractStore := config.NewContractStore()
	if len(spec.Contracts) > 0 {
		if err := contractStore.LoadContracts(name, spec.Contracts); err != nil {
			return nil, nil, fmt.Errorf("failed to load contracts for route %q: %w", name, err)
		}
	}
	if err := checkRecords(name, spec, contractStore); err != nil {
		return nil, nil, err
	}
	// The dedup store is nil for single-instance mode.
	built, names, err := steps.BuildStepsFromSpecWithFunctions(ctx, spec.Steps, contractStore, name, dedupStoreFrom(ctx), fns, spec.Domain)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to build steps for route %q: %w", name, err)
	}
	return built, names, nil
}
