// Package daemon runs a route configuration: it builds the routes, starts their
// adapters and executors, records their state in the Tier 1 viewer, and applies
// hot reloads on SIGHUP. `dimctl run` and `dimd` both run through it, so there is
// one implementation of startup, reload and shutdown.
package daemon

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	restsrc "github.com/naren-chakraview/dim/internal/adapters/rest"
	"github.com/naren-chakraview/dim/internal/cluster"
	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/factory"
	"github.com/naren-chakraview/dim/internal/functions"
	"github.com/naren-chakraview/dim/internal/observability"
	"github.com/naren-chakraview/dim/internal/observability/viewer"
	"github.com/naren-chakraview/dim/internal/ops"
	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/naren-chakraview/dim/internal/registry"
	"github.com/naren-chakraview/dim/internal/sandbox"
	"github.com/naren-chakraview/dim/internal/secrets"
	"github.com/naren-chakraview/dim/internal/tenant"
)

// ViewerAddrEnv overrides the debug listener's address (default 127.0.0.1:8082). The debug routes
// are loopback-only by default; see docs/decisions/0001-split-probe-and-debug-listeners.md.
const ViewerAddrEnv = "DIM_VIEWER_ADDR"

// OpsAddrEnv overrides the probe listener's address (default :8081). Probes must be reachable from
// the orchestrator, so this listener is on all interfaces by default.
const OpsAddrEnv = "DIM_OPS_ADDR"

const (
	defaultOpsAddr    = ":8081"
	defaultViewerAddr = "127.0.0.1:8082"
)

// listenerAddrs returns the probe and debug listener addresses, from the environment or the defaults.
func listenerAddrs() (ops, viewer string) {
	ops = os.Getenv(OpsAddrEnv)
	if ops == "" {
		ops = defaultOpsAddr
	}
	viewer = os.Getenv(ViewerAddrEnv)
	if viewer == "" {
		viewer = defaultViewerAddr
	}
	return ops, viewer
}

// debugExposed reports whether addr can be reached from beyond this host. Anything that is not
// loopback counts, including a bare ":port" (all interfaces) and any hostname other than localhost.
func debugExposed(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return true
	}
	if host == "localhost" {
		return false
	}
	ip := net.ParseIP(host)
	return ip == nil || !ip.IsLoopback()
}

// viewerRingSize is the number of recent messages each route's viewer keeps.
const viewerRingSize = 100

// Serve runs cfg until SIGINT or SIGTERM: observability, the Tier 1 viewer, the
// routes, and hot reload from configPath on SIGHUP.
func Serve(configPath string, cfg *config.RouteConfig) error {
	return ServeWithDedup(configPath, cfg, nil)
}

// ServeWithDedup is Serve for an instance in a cluster: route steps deduplicate across instances
// through dedup. A nil dedup means a single instance.
func ServeWithDedup(configPath string, cfg *config.RouteConfig, dedup cluster.DedupStore) error {
	var store *pgstore.Store
	if dsn := os.Getenv(DatabaseURLEnv); dsn != "" {
		st, err := pgstore.Open(context.Background(), dsn)
		if err != nil {
			return fmt.Errorf("instance database: %w", err)
		}
		defer st.Close()
		if err := requireFunctionTrust(); err != nil {
			return err
		}
		store = st
		log.Printf("[INFO] instance database ready (migrations applied)")
	}

	obsConfig := observability.FromRouteConfig(cfg)
	if err := obsConfig.Validate(); err != nil {
		return fmt.Errorf("observability config validation failed: %w", err)
	}

	mgmtServer, err := startManagement(context.Background(), store)
	if err != nil {
		return err
	}

	var metricsServer *http.Server
	if obsConfig.MetricsEnabled {
		collector := observability.NewMetricsCollector(obsConfig.PrometheusAddr)
		ms, err := startMetricsServer(context.Background(), obsConfig.PrometheusAddr, collector)
		if err != nil {
			return err
		}
		metricsServer = ms
		log.Printf("[INFO] metrics enabled on %s/metrics", obsConfig.PrometheusAddr)
	}

	var tracing *observability.TracingProvider
	if obsConfig.TracingEnabled {
		tracing = observability.NewTracingProvider(obsConfig.OtelExporter, obsConfig.JaegerEndpoint, obsConfig.SampleRate)
		log.Printf("[INFO] tracing enabled with %s exporter (sample_rate=%.2f)", obsConfig.OtelExporter, obsConfig.SampleRate)
	}

	opsAddr, viewerAddr := listenerAddrs()
	checker := &ops.Checker{}
	if store != nil {
		checker.DB = store.Ping
	}
	opsServer, err := ops.Listen(opsAddr, checker)
	if err != nil {
		return fmt.Errorf("failed to start probe listener: %w", err)
	}
	viewerSrv, viewerServer, err := viewer.StartServer(viewerAddr)
	if err != nil {
		opsServer.Close()
		return fmt.Errorf("failed to start viewer server: %w", err)
	}
	log.Printf("[INFO] probes on http://%s/health, /ready, /version", opsAddr)
	log.Printf("[INFO] Tier 1 viewer enabled on http://%s/debug/routes", viewerAddr)
	if debugExposed(viewerAddr) {
		log.Printf("[WARN] debug endpoints are listening on %s, which is reachable beyond this host; they expose route names, traffic figures and correlation IDs without a login. Keep %s on loopback unless that exposure is intended.", viewerAddr, ViewerAddrEnv)
	}

	runErr := Run(Options{
		ConfigPath: configPath,
		Config:     cfg,
		Tracing:    tracing,
		Tenants:    tenant.NewManager(),
		Viewer:     viewerSrv,
		Store:      store,
		Ops:        checker,
		Dedup:      dedup,
	})

	if metricsServer != nil {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		metricsServer.Shutdown(shutdownCtx)
		cancel()
	}
	if mgmtServer != nil {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		mgmtServer.Shutdown(shutdownCtx)
		cancel()
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	viewerServer.Shutdown(shutdownCtx)
	opsServer.Shutdown(shutdownCtx)
	cancel()
	return runErr
}

// DatabaseURLEnv names the instance database. Pull sources keep their cursor there, and route
// versions are recorded there. Without it, a config with a rest source fails to build.
const DatabaseURLEnv = "DIM_DATABASE_URL"

// Options configures Run.
type Options struct {
	ConfigPath string
	Config     *config.RouteConfig
	Tracing    *observability.TracingProvider
	Tenants    *tenant.Manager
	// Viewer, if set, receives the outcome of every message on every route.
	Viewer *viewer.ViewerServer
	// Store, if set, is the instance database: it provides pull-source state and records route
	// versions at start and on each applied reload.
	Store *pgstore.Store
	// Ops, if set, is told when shutdown begins, so readiness fails while accepted work drains.
	Ops *ops.Checker
	// Dedup, if set, is the cluster dedup store: route steps deduplicate across instances through it.
	Dedup cluster.DedupStore
}

// shutdownDrainTimeout bounds how long shutdown waits for accepted messages to be written.
const shutdownDrainTimeout = 30 * time.Second

// Run builds and starts every route in opts.Config and blocks until SIGINT or
// SIGTERM, or until an executor fails. With a database it also polls the database
// for route changes; see reloadState.
func Run(opts Options) error {
	pollInterval, err := routePollInterval()
	if err != nil {
		return err
	}
	if opts.Store == nil && pollInterval > 0 && os.Getenv(RoutePollIntervalEnv) != "" {
		return fmt.Errorf("%s needs the instance database: set %s", RoutePollIntervalEnv, DatabaseURLEnv)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	lin, err := startLineageFromEnv(ctx, secrets.ResolverFromEnv)
	if err != nil {
		return err
	}
	defer lin.close()
	ctx = lin.ctx
	if opts.Store != nil {
		store := opts.Store
		ctx = factory.WithState(ctx, func(source string) restsrc.State { return store.Source(source) })
		ctx = factory.WithRecords(ctx, func(ctx context.Context, rec factory.Record) error {
			return store.PutRecord(ctx, pgstore.RecordRow{
				Route: rec.Route, Schema: rec.Schema, RecordID: rec.RecordID,
				RouteVersion: rec.RouteVersion, ContractVersion: rec.ContractVersion,
				FunctionHash: rec.FunctionHash,
				Headers:      rec.Headers, Body: rec.Body,
				IngestedAt: rec.IngestedAt, ExpiresAt: rec.ExpiresAt,
			})
		})
		go purgeRecordsLoop(ctx, store)
	}

	// Function steps run in a sandbox whose pins and records come from the instance database. With no
	// database there is no runtime, and a route with a function step is refused at build.
	var pinSigs map[string]string
	if opts.Store != nil {
		scfg, err := sandbox.ConfigFromEnv(os.Getenv)
		if err != nil {
			return fmt.Errorf("function sandbox: %w", err)
		}
		eng, err := sandbox.New(ctx, scfg, registry.Source{St: opts.Store}, nil,
			sandbox.WithRecords(registry.Records{St: opts.Store}))
		if err != nil {
			return fmt.Errorf("function sandbox: %w", err)
		}
		defer func() { _ = eng.Close(context.Background()) }()
		ctx = factory.WithFunctions(ctx, registry.Runtime{St: opts.Store, Eng: eng})
		pinSigs = make(map[string]string, len(opts.Config.Routes))
		for name, spec := range opts.Config.Routes {
			sig, err := pinSignature(ctx, opts.Store, name, spec)
			if err != nil {
				return fmt.Errorf("route %q: %w", name, err)
			}
			pinSigs[name] = sig
		}
	}

	ctx = factory.WithDedupStore(ctx, opts.Dedup)
	pipe, err := factory.BuildRuntimePipeline(ctx, opts.Config, opts.Tracing, opts.Tenants)
	if err != nil {
		return fmt.Errorf("failed to build pipeline: %w", err)
	}
	log.Printf("[INFO] configured %d route(s)", len(pipe.Gens))

	warnNotKept(opts.Config, opts.Store != nil, lin.store != nil)

	for name, gm := range pipe.Gens {
		gen := gm.GetActiveGeneration()
		if gen == nil {
			return fmt.Errorf("no active generation for route %q", name)
		}
		attachViewer(opts.Viewer, name, gen.Executor)
	}

	if opts.Store != nil {
		if err := recordAll(ctx, opts.Store, opts.Config); err != nil {
			return err
		}
	}
	state := &reloadState{
		cfg:     opts.Config,
		pipe:    pipe,
		viewer:  opts.Viewer,
		store:   opts.Store,
		exits:   make(chan exitResult, 256),
		cancels: make(map[*engine.Executor]context.CancelFunc),
		pinSigs: pinSigs,
	}
	for name, gm := range pipe.Gens {
		state.startExecutor(ctx, name, gm.GetActiveGeneration().Executor)
	}
	// The routes in the database start before any source does. A source that is read while one of its routes
	// is missing gives that route's messages to no one.
	if opts.Store != nil {
		state.pollDatabase(ctx)
	}

	// Adapters block in Start while they serve (an HTTP source serves until its
	// context is cancelled), so each one runs in its own goroutine. A start
	// failure while the daemon is running is reported on adapterErrs.
	adapterErrs := make(chan error, len(pipe.Sources)+len(pipe.Sinks))
	for _, source := range pipe.Sources {
		go func(source factory.SourceAdapter) {
			if err := source.Start(ctx); err != nil && ctx.Err() == nil {
				adapterErrs <- fmt.Errorf("source failed: %w", err)
			}
		}(source)
	}
	for _, sink := range pipe.Sinks {
		go func(sink factory.SinkAdapter) {
			if err := sink.Start(ctx); err != nil && ctx.Err() == nil {
				adapterErrs <- fmt.Errorf("sink failed: %w", err)
			}
		}(sink)
	}
	if err := pipe.Router.Start(ctx); err != nil {
		return fmt.Errorf("failed to start message router: %w", err)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	hupCh := make(chan os.Signal, 1)
	signal.Notify(hupCh, syscall.SIGHUP)

	// One goroutine applies both triggers, so a SIGHUP reload and a database poll never run
	// at the same time. The poll channel is nil when polling is off.
	var poll <-chan time.Time
	if opts.Store != nil && pollInterval > 0 {
		ticker := time.NewTicker(pollInterval)
		defer ticker.Stop()
		poll = ticker.C
	}
	reloadDone := make(chan struct{})
	go func() {
		defer close(reloadDone)
		for {
			select {
			case _, ok := <-hupCh:
				if !ok {
					return
				}
				state.reload(ctx, opts.ConfigPath)
			case <-poll:
				state.pollDatabase(ctx)
			}
		}
	}()
	if opts.Store != nil && pollInterval > 0 {
		log.Printf("[INFO] routes running; the database is checked every %s", pollInterval)
	} else {
		log.Printf("[INFO] routes running; send SIGHUP to reload %s", opts.ConfigPath)
	}

	var runErr error
wait:
	for {
		select {
		case <-sigCh:
			log.Printf("[INFO] shutdown signal received")
			if opts.Ops != nil {
				opts.Ops.StartDraining()
			}
			break wait
		case e := <-state.exits:
			// An executor that exits with "context canceled" was stopped on purpose
			// after a reload drained it. Only a real failure ends the daemon.
			if e.err != nil && !strings.Contains(e.err.Error(), "context canceled") {
				runErr = fmt.Errorf("route %q executor failed: %w", e.route, e.err)
				break wait
			}
		case err := <-adapterErrs:
			runErr = err
			break wait
		}
	}

	signal.Stop(sigCh)
	signal.Stop(hupCh)
	close(hupCh)
	<-reloadDone
	// Finish the work already accepted, then stop. Routes removed at runtime finish first.
	// Nothing is cancelled until the pipeline has written what it holds.
	state.drains.Wait()
	drainCtx, drainCancel := context.WithTimeout(context.Background(), shutdownDrainTimeout)
	if err := pipe.Shutdown(drainCtx); err != nil {
		log.Printf("[WARN] shutdown drain incomplete: %v", err)
	}
	drainCancel()
	cancel()
	for _, sink := range pipe.Sinks {
		if err := sink.Stop(); err != nil {
			log.Printf("[WARN] error stopping sink: %v", err)
		}
	}
	log.Printf("[INFO] shutdown complete")
	return runErr
}

// warnNotKept logs the settings of a file's routes that this instance does not honour. The management API
// refuses the same settings; a file can be written for more than one instance.
func warnNotKept(cfg *config.RouteConfig, records, lineage bool) {
	for _, name := range sortedRouteNames(cfg.Routes) {
		spec := cfg.Routes[name]
		if spec.Records != nil && !records {
			log.Printf("[WARN] route %q has a records block, but no records are kept: set %s", name, DatabaseURLEnv)
		}
		if (spec.RetentionPolicy != "" || spec.RetentionPolicyExpr != "" || spec.SubjectIDExpr != "") && !lineage {
			log.Printf("[WARN] route %q has lineage settings, but no lineage is kept: set %s", name, LineagePathEnv)
		}
	}
}

// exitResult reports that a route's executor returned.
type exitResult struct {
	route string
	err   error
}

// recordAll records every route the daemon started, as its versions.
func recordAll(ctx context.Context, store *pgstore.Store, cfg *config.RouteConfig) error {
	if err := store.RecordRoutes(ctx, cfg.Routes); err != nil {
		return fmt.Errorf("record route versions: %w", err)
	}
	return nil
}

// attachViewer makes a route's executor report its messages to the viewer.
func attachViewer(v *viewer.ViewerServer, route string, ex *engine.Executor) {
	if v == nil || ex == nil {
		return
	}
	ex.SetObserver(v.GetOrCreateViewer(route, viewerRingSize))
}

// recordPurgeInterval is how often expired records are deleted. Retention is measured in days,
// so an hourly sweep keeps rows at most an hour past their window.
const recordPurgeInterval = time.Hour

// successRetention is how long a function success is kept for a harness report to match it.
const successRetention = 7 * 24 * time.Hour

// purgeRecordsLoop deletes expired records until ctx ends.
func purgeRecordsLoop(ctx context.Context, store *pgstore.Store) {
	t := time.NewTicker(recordPurgeInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			if n, err := store.PurgeExpiredRecords(ctx, now); err != nil {
				log.Printf("[ERROR] purge expired records: %v", err)
			} else if n > 0 {
				log.Printf("[INFO] purged %d expired record(s)", n)
			}
			// A harness report needs its success row. Rows older than the window go, so a report
			// past it is refused (design/model-calls-avoided-design.md).
			if n, err := store.PurgeSuccesses(ctx, now.Add(-successRetention)); err != nil {
				log.Printf("[ERROR] purge function successes: %v", err)
			} else if n > 0 {
				log.Printf("[INFO] purged %d function success row(s)", n)
			}
		}
	}
}

// requireFunctionTrust refuses to start an instance with a database whose signer trust list is
// unset. The list must be named, even if empty ("none"), so the instance decides which signers it
// trusts before it runs.
func requireFunctionTrust() error {
	if _, err := functions.ParseTrust(os.Getenv(functions.TrustEnv)); err != nil {
		return fmt.Errorf("function registry: %w", err)
	}
	if _, err := sandbox.ConfigFromEnv(os.Getenv); err != nil {
		return fmt.Errorf("function sandbox: %w", err)
	}
	return nil
}
