package factory

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/naren-chakraview/dim/internal/adapters/file"
	"github.com/naren-chakraview/dim/internal/adapters/http"
	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/observability"
	"github.com/naren-chakraview/dim/internal/ordering"
	"github.com/naren-chakraview/dim/internal/steps"
	"github.com/naren-chakraview/dim/internal/tenant"
)

// getHTTPPort returns the port for HTTP source from DIM_HTTP_PORT env var, or 8080 as default
func getHTTPPort() int {
	if portStr := os.Getenv("DIM_HTTP_PORT"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil && port > 0 && port < 65536 {
			return port
		}
	}
	return 8080
}

// SourceAdapter wraps a source adapter with lifecycle methods
type SourceAdapter interface {
	// Start begins listening for messages
	Start(ctx context.Context) error

	// GetOutputChannel returns the channel to which messages are written
	GetOutputChannel() *engine.Channel

	// Stop gracefully shuts down the adapter
	Stop() error
}

// SinkAdapter wraps a sink adapter with lifecycle methods
type SinkAdapter interface {
	// Start begins listening to the input channel and processing messages
	Start(ctx context.Context) error

	// Stop gracefully shuts down the adapter
	Stop() error
}

// HTTPSourceAdapter wraps the HTTPSource to implement SourceAdapter
type HTTPSourceAdapter struct {
	source *http.HTTPSource
	outCh  *engine.Channel
}

func (a *HTTPSourceAdapter) Start(ctx context.Context) error {
	return a.source.Start(ctx)
}

func (a *HTTPSourceAdapter) GetOutputChannel() *engine.Channel {
	return a.outCh
}

func (a *HTTPSourceAdapter) Stop() error {
	return a.source.Close()
}

// FileSinkAdapter wraps the FileSink to implement SinkAdapter
type FileSinkAdapter struct {
	sink *file.FileSink
}

func (a *FileSinkAdapter) Start(ctx context.Context) error {
	a.sink.Start(ctx)
	return nil
}

func (a *FileSinkAdapter) Stop() error {
	return a.sink.Close()
}

// Drain writes what the sink has queued, then returns (see drainableSink).
func (a *FileSinkAdapter) Drain(ctx context.Context) error {
	return a.sink.Drain(ctx)
}

// BuildPipeline constructs the end-to-end pipeline from a RouteConfig.
// Handles both single-route and multi-route scenarios:
// - Single route: returns executor, channels, sources, sinks (backward compatible)
// - Multiple routes: returns multiple executors coordinated via MessageRouter
//
// For single route, returns (executor, inputCh, outputCh, errorCh, sources, sinks, error)
// For multiple routes, returns (nil, nil, nil, nil, sources, sinks, error) and manages executors internally
//
// Deprecated: Use BuildMultiRoutePipeline for multi-route scenarios.
// This function maintains backward compatibility but delegates to BuildMultiRoutePipeline.
func BuildPipeline(ctx context.Context, cfg *config.RouteConfig) (
	*engine.Executor,
	*engine.Channel,
	*engine.Channel,
	*engine.Channel,
	[]SourceAdapter,
	[]SinkAdapter,
	error,
) {
	if len(cfg.Routes) == 0 {
		return nil, nil, nil, nil, nil, nil, fmt.Errorf("no routes configured")
	}

	// For single route, use the old implementation
	if len(cfg.Routes) == 1 {
		return BuildSingleRoutePipeline(ctx, cfg)
	}

	// For multiple routes, use the new multi-route implementation
	// Note: This returns nil for executor/channels and manages them internally via router
	generationMgrs, router, sources, sinks, err := BuildMultiRoutePipeline(ctx, cfg)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}

	// Start the router (it will coordinate message routing)
	if err := router.Start(ctx); err != nil {
		return nil, nil, nil, nil, nil, nil, fmt.Errorf("failed to start message router: %w", err)
	}

	// Return router as a special executor wrapper for compatibility
	// Actually, for multi-route we need a different approach in main.go
	// For now, we'll return nil and let main.go handle multiple generation managers directly
	log.Printf("[INFO] BuildPipeline: configured %d routes", len(generationMgrs))
	_ = router // router is managed by the caller

	return nil, nil, nil, nil, sources, sinks, nil
}

// BuildSingleRoutePipeline constructs the pipeline for a single route (original M0.1 implementation).
// Exported for use in testing and direct single-route scenarios.
// Deprecated: Use BuildSingleRoutePipelineWithTracing for tracing support
func BuildSingleRoutePipeline(ctx context.Context, cfg *config.RouteConfig) (
	*engine.Executor,
	*engine.Channel,
	*engine.Channel,
	*engine.Channel,
	[]SourceAdapter,
	[]SinkAdapter,
	error,
) {
	return BuildSingleRoutePipelineWithTracing(ctx, cfg, nil, nil)
}

// BuildSingleRoutePipelineWithTracing constructs the pipeline for a single route with tracing support (M0.5.1+).
// tracingProvider may be nil (no tracing).
// tenantManager may be nil (no multi-tenant isolation); if provided, enables per-domain rate limiting and worker slot allocation (M3.4+).
// Exported for use in testing and direct single-route scenarios.
func BuildSingleRoutePipelineWithTracing(ctx context.Context, cfg *config.RouteConfig, tracingProvider *observability.TracingProvider, tenantManager *tenant.Manager) (
	*engine.Executor,
	*engine.Channel,
	*engine.Channel,
	*engine.Channel,
	[]SourceAdapter,
	[]SinkAdapter,
	error,
) {
	// Get the first (and only) route
	var routeName string
	var routeSpec config.RouteSpec
	for name, spec := range cfg.Routes {
		routeName = name
		routeSpec = spec
		break
	}

	// Create bounded channels
	inputCh := engine.NewChannel("http-to-executor", 100)
	outputCh := engine.NewChannel("executor-to-sink", 100)
	errorCh := engine.NewChannel("executor-to-error-sink", 100)

	// A route that names sinks writes to a channel per sink, through a forwarder. An error_path that
	// targets a named sink writes to that sink's channel, so the sink gets both kinds of message.
	sinkChs := namedSinkChannels(routeSpec.Sinks)
	if routeSpec.ErrorPath != nil {
		if ch, ok := sinkChs[routeSpec.ErrorPath.Target]; ok {
			errorCh = ch
		}
	}
	execOut := routeOutput(ctx, routeSpec, outputCh, sinkChs)

	// The route's source adapters (from its `sources:` entries) write into inputCh.
	resolver, err := secretResolver(ctx)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, fmt.Errorf("secret provider: %w", err)
	}
	bindings, err := buildSourceBindings(ctx, cfg, resolver)
	if err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}
	var sources []SourceAdapter
	for _, b := range bindings {
		if !containsString(b.routes, routeName) {
			continue
		}
		sources = append(sources, b.adapter)
		go forwardMessages(ctx, b.out, inputCh)
	}

	// Build contract store from route config (M0.3.5)
	contractStore := config.NewContractStore()
	if len(routeSpec.Contracts) > 0 {
		if err := contractStore.LoadContracts(routeName, routeSpec.Contracts); err != nil {
			return nil, nil, nil, nil, nil, nil, fmt.Errorf("failed to load contracts for route %q: %w", routeName, err)
		}
	}

	// Build steps from route config. The dedup store is nil for single-instance mode.
	stepsInstances, stepNames, err := steps.BuildStepsFromSpec(routeSpec.Steps, contractStore, routeName, dedupStoreFrom(ctx))
	if err != nil {
		return nil, nil, nil, nil, nil, nil, fmt.Errorf("failed to build steps: %w", err)
	}

	// Determine worker count based on ordering requirement
	// Default to 4 workers for parallel processing (M0.2+)
	// Constrain to 1 worker if ordering is required
	defaultWorkers := 4
	numWorkers := ordering.GetWorkerCount(&routeSpec, defaultWorkers)
	if ordering.IsOrderingRequired(&routeSpec) {
		log.Printf("[INFO] Route %q has ordering=required, constraining to 1 worker for serial processing", routeName)
	}

	// Extract retry policy from route config if present
	var retryPolicy *engine.RetryPolicy
	if routeSpec.Retry != nil {
		retryPolicy = &engine.RetryPolicy{
			MaxAttempts: routeSpec.Retry.MaxAttempts,
			BackoffMs:   routeSpec.Retry.BackoffMs,
			JitterMs:    routeSpec.Retry.JitterMs,
		}
	}

	// Extract domain for multi-tenant isolation (M3.4+)
	domain := routeSpec.Domain
	var rateLimiter *tenant.MessageRateLimiter
	var slotManager *tenant.WorkerSlotManager

	// Create tenant limiters if tenant manager is provided (M3.4+)
	if tenantManager != nil && domain != "" {
		tenantCfg := tenantManager.GetTenant(domain)
		rateLimiter = tenant.NewMessageRateLimiter(tenantManager)
		slotManager = tenant.NewWorkerSlotManager(tenantManager)
		log.Printf("[INFO] Route %q: tenant isolation enabled for domain %q (rate_limit=%d msg/sec, worker_slots=%d)", routeName, domain, tenantCfg.MessageRateLimit, tenantCfg.WorkerSlots)
	}

	// Create executor with appropriate worker count, error channel, tracing, and tenant isolation (M0.5.1+, M3.4+)
	var executor *engine.Executor
	if rateLimiter != nil || slotManager != nil {
		// Use tenant-aware executor
		executor = engine.NewExecutorWithTenantLimiting(routeName, inputCh, execOut, errorCh, stepsInstances, stepNames, numWorkers, retryPolicy, tracingProvider, rateLimiter, slotManager, domain)
	} else if routeSpec.ErrorPath != nil {
		executor = engine.NewExecutorWithTracing(routeName, inputCh, execOut, errorCh, stepsInstances, stepNames, numWorkers, retryPolicy, tracingProvider)
	} else {
		executor = engine.NewExecutorWithTracing(routeName, inputCh, execOut, nil, stepsInstances, stepNames, numWorkers, retryPolicy, tracingProvider)
	}

	// Create sinks
	var sinks []SinkAdapter
	dl := newDeadLetters()
	if routeSpec.ErrorPath != nil {
		dl.register(routeName, errorCh)
	}

	// The route's sinks: the ones it names, or output when it names none
	if len(routeSpec.Sinks) == 0 {
		outputSinkSpec, ok := cfg.Sinks[outputSinkName]
		if !ok {
			return nil, nil, nil, nil, nil, nil, fmt.Errorf("required sink 'output' not configured")
		}
		outputSink, err := buildSinkAdapter(ctx, outputSinkName, outputSinkSpec, outputCh, sinkDefaultPath(outputSinkName), routeSpec.Domain, resolver, dl)
		if err != nil {
			return nil, nil, nil, nil, nil, nil, fmt.Errorf("failed to create output sink: %w", err)
		}
		if err := attachDelivery(ctx, outputSink, cfg, outputSinkName); err != nil {
			return nil, nil, nil, nil, nil, nil, err
		}
		sinks = append(sinks, outputSink)
	}
	for _, name := range routeSpec.Sinks {
		spec, ok := cfg.Sinks[name]
		if !ok {
			return nil, nil, nil, nil, nil, nil, fmt.Errorf("sink %q is named by route %q but not configured", name, routeName)
		}
		adapter, err := buildSinkAdapter(ctx, name, spec, sinkChs[name], sinkDefaultPath(name), routeSpec.Domain, resolver, dl)
		if err != nil {
			return nil, nil, nil, nil, nil, nil, fmt.Errorf("failed to create sink %q: %w", name, err)
		}
		if err := attachDelivery(ctx, adapter, cfg, name); err != nil {
			return nil, nil, nil, nil, nil, nil, err
		}
		sinks = append(sinks, adapter)
	}

	// Error sink (optional)
	if routeSpec.ErrorPath != nil {
		errorSinkName := routeSpec.ErrorPath.Target
		errorSinkSpec, ok := cfg.Sinks[errorSinkName]
		if !ok {
			return nil, nil, nil, nil, nil, nil, fmt.Errorf("error sink '%s' not configured", errorSinkName)
		}

		// A sink the route names is already built, on the channel its errors use.
		if _, named := sinkChs[errorSinkName]; !named {
			errorSink, err := buildSinkAdapter(ctx, errorSinkName, errorSinkSpec, errorCh, "./output/errors.jsonl", routeSpec.Domain, resolver, nil)
			if err != nil {
				return nil, nil, nil, nil, nil, nil, fmt.Errorf("failed to create error sink: %w", err)
			}
			sinks = append(sinks, errorSink)
		}
	}

	return executor, inputCh, outputCh, errorCh, sources, sinks, nil
}

// BuildMultiRoutePipeline constructs an end-to-end pipeline with multiple independent routes.
// Each route gets its own executor wrapped in a GenerationManager for hot reload support.
// Messages are routed based on Metadata.Route and always sent to the active generation.
//
// Returns (generationManagers, router, sources, sinks, error)
// M0.2.10: Updated to use GenerationManager for hot reload support (SIGHUP).
// Deprecated: Use BuildMultiRoutePipelineWithTracing for tracing support
// Callers should manage the lifecycle of returned sources, sinks, managers, and router.
func BuildMultiRoutePipeline(ctx context.Context, cfg *config.RouteConfig) (
	map[string]*engine.GenerationManager,
	*MessageRouter,
	[]SourceAdapter,
	[]SinkAdapter,
	error,
) {
	return BuildMultiRoutePipelineWithTracing(ctx, cfg, nil, nil)
}

// BuildMultiRoutePipelineWithTracing constructs the pipeline and returns its parts. Routes added
// while it runs need BuildRuntimePipeline.
func BuildMultiRoutePipelineWithTracing(ctx context.Context, cfg *config.RouteConfig, tracingProvider *observability.TracingProvider, tenantManager *tenant.Manager) (
	map[string]*engine.GenerationManager,
	*MessageRouter,
	[]SourceAdapter,
	[]SinkAdapter,
	error,
) {
	p, err := BuildRuntimePipeline(ctx, cfg, tracingProvider, tenantManager)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	return p.Gens, p.Router, p.Sources, p.Sinks, nil
}

// BuildRuntimePipeline builds the multi-route pipeline and keeps what is needed to add and remove
// routes while it runs: the shared output and error channels, and the dead-letter registry.
func BuildRuntimePipeline(ctx context.Context, cfg *config.RouteConfig, tracingProvider *observability.TracingProvider, tenantManager *tenant.Manager) (*Pipeline, error) {
	if len(cfg.Routes) == 0 {
		return nil, fmt.Errorf("no routes configured")
	}

	// Create a shared channel for the HTTP source
	// The router will read from this and distribute to individual generation managers
	// One adapter per configured source; each source feeds the routes that read from it.
	resolver, err := secretResolver(ctx)
	if err != nil {
		return nil, fmt.Errorf("secret provider: %w", err)
	}
	bindings, err := buildSourceBindings(ctx, cfg, resolver)
	if err != nil {
		return nil, err
	}
	var sources []SourceAdapter
	var routerInputs []RouterInput
	for _, b := range bindings {
		sources = append(sources, b.adapter)
		routerInputs = append(routerInputs, RouterInput{
			Ch:                b.out,
			Source:            b.name,
			Routes:            b.routes,
			HonorMessageRoute: b.typ == "http" || b.typ == "",
		})
	}

	// Build generation managers for each route
	generationMgrs := make(map[string]*engine.GenerationManager)
	var sinks []SinkAdapter
	dl := newDeadLetters()

	// Routes that name no sinks write to one shared output channel, read by the output sink. A route
	// that names sinks writes to a channel per sink it names (routeOutput). Each sink is built once,
	// reading its channel. An error_path that targets a named sink writes to that sink's channel, so
	// the sink gets both kinds of message.
	outputCh := engine.NewChannel("executors-to-output-sink", 100)
	var customSinks []string
	for _, s := range namedSinks(cfg.Routes) {
		if s != outputSinkName {
			customSinks = append(customSinks, s)
		}
	}
	sinkChs := namedSinkChannels(customSinks)
	sinkChs[outputSinkName] = outputCh
	errorChs := make(map[string]*engine.Channel)
	for _, s := range namedSinks(cfg.Routes) {
		errorChs[s] = sinkChs[s]
	}
	// OpenLineage: one router for the build, reachable from the sinks' delivery hooks. It is there even when
	// no route exports yet, because a route that does can be added, or changed to, at run time.
	olRouter := newOpenLineageRouter(ctx, sinkChs)
	ctx = WithOpenLineage(ctx, olRouter)

	keeper, err := newKeeper(ctx, cfg)
	if err != nil {
		return nil, err
	}

	// The output sink is needed only if a route delivers to it. Named sinks are always needed.
	createdSinks := make(map[string]bool)
	var sinkNames []string
	for _, spec := range cfg.Routes {
		if len(spec.Sinks) == 0 {
			sinkNames = append(sinkNames, outputSinkName)
			break
		}
	}
	if containsString(namedSinks(cfg.Routes), outputSinkName) && !containsString(sinkNames, outputSinkName) {
		sinkNames = append(sinkNames, outputSinkName)
	}
	sinkNames = append(sinkNames, customSinks...)
	domains := sinkDomains(cfg)
	for _, name := range sinkNames {
		spec, ok := cfg.Sinks[name]
		if !ok {
			if name == outputSinkName {
				return nil, fmt.Errorf("required sink 'output' not configured")
			}
			return nil, fmt.Errorf("sink %q is named by a route but not configured", name)
		}
		adapter, err := buildSinkAdapter(ctx, name, spec, sinkChs[name], sinkDefaultPath(name), domains[name], resolver, dl)
		if err != nil {
			return nil, fmt.Errorf("failed to create sink %q: %w", name, err)
		}
		// Records are kept for every sink a route delivers to. A message delivered to several sinks is
		// one record: the record store keeps the first write per route, schema and record ID.
		keeper.attach(ctx, adapter, name)
		sinks = append(sinks, adapter)
		createdSinks[name] = true
	}

	// First pass: create all route executors wrapped in generation managers, and the error sinks
	for routeName, routeSpec := range cfg.Routes {
		var errorCh *engine.Channel
		if routeSpec.ErrorPath != nil {
			target := routeSpec.ErrorPath.Target
			if errorChs[target] == nil {
				errorChs[target] = engine.NewChannel(fmt.Sprintf("executors-to-error-sink-%s", target), 100)
			}
			errorCh = errorChs[target]
			dl.register(routeName, errorCh)
		}

		generationMgr, err := newRouteGeneration(ctx, routeName, routeSpec, routeOutput(ctx, routeSpec, outputCh, sinkChs), errorCh, tracingProvider, tenantManager, functionsFrom(ctx))
		if err != nil {
			return nil, err
		}
		generationMgrs[routeName] = generationMgr

		// Error sink for this route (if configured, and not already built as a named sink)
		if routeSpec.ErrorPath != nil {
			errorSinkName := routeSpec.ErrorPath.Target
			if !createdSinks[errorSinkName] {
				errorSinkSpec, ok := cfg.Sinks[errorSinkName]
				if !ok {
					return nil, fmt.Errorf("error sink '%s' not configured for route %q", errorSinkName, routeName)
				}

				errorSink, err := buildSinkAdapter(ctx, errorSinkName, errorSinkSpec, errorChs[errorSinkName], "./output/errors.jsonl", domains[errorSinkName], resolver, nil)
				if err != nil {
					return nil, fmt.Errorf("failed to create error sink for route %q: %w", routeName, err)
				}
				attachOpenLineageHook(ctx, errorSink, errorSinkName)
				sinks = append(sinks, errorSink)
				createdSinks[errorSinkName] = true
			}
		}
	}

	// Determine default route (first route in map)
	var defaultRoute string
	for routeName := range generationMgrs {
		defaultRoute = routeName
		break
	}

	// Create the message router with generation managers
	router := NewSourceRouter(routerInputs, generationMgrs, defaultRoute)

	// Each route's OpenLineage export starts with the route.
	for routeName, routeSpec := range cfg.Routes {
		olRouter.configure(routeName, routeSpec)
	}

	return &Pipeline{
		openLineage:    olRouter,
		keeper:         keeper,
		lifetime:       ctx,
		functions:      functionsFrom(ctx),
		Gens:           generationMgrs,
		Router:         router,
		Sources:        sources,
		Sinks:          sinks,
		outputCh:       outputCh,
		outputBuilt:    createdSinks[outputSinkName],
		sinkChs:        sinkChs,
		errorChs:       errorChs,
		sourcesDefined: len(cfg.Sources) > 0,
		deadLetters:    dl,
		tracing:        tracingProvider,
		tenants:        tenantManager,
	}, nil
}

// forwardMessages copies messages from a source's output to a route's input until ctx ends.
func forwardMessages(ctx context.Context, from, to *engine.Channel) {
	for {
		msg, err := from.Recv(ctx)
		if err != nil || msg == nil {
			return
		}
		if err := to.Send(ctx, msg); err != nil {
			return
		}
	}
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
