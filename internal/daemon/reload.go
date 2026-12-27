package daemon

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/factory"
	"github.com/naren-chakraview/dim/internal/management"
	"github.com/naren-chakraview/dim/internal/observability/viewer"
	"github.com/naren-chakraview/dim/internal/pgstore"
)

// reloadState is the running configuration and the machinery that changes it. mu serializes
// every change: a SIGHUP reload, and a database poll, both take it.
//
// Two sources can change the routes, and they apply the same way:
//   - the YAML file, when it is read (startup, and SIGHUP). Its routes are recorded as the new
//     versions, and the database then decides what runs.
//   - the database, polled on an interval. A route the API created or changed is applied here.
//
// Without a database there is no poll, and a route added to the file still needs a restart.
type reloadState struct {
	mu       sync.Mutex
	store    *pgstore.Store
	cfg      *config.RouteConfig
	pipe     *factory.Pipeline // the running pipeline; nil only in tests that build state by hand
	gens     map[string]*engine.GenerationManager
	viewer   *viewer.ViewerServer
	exits    chan exitResult
	cancelMu sync.Mutex
	cancels  map[*engine.Executor]context.CancelFunc
	// drains tracks routes removed at runtime whose messages are still finishing.
	drains  sync.WaitGroup
	refused map[string]string // route -> version whose refusal has already been logged
	// pinSigs is each running route's function pins when it was built. A poll that finds the
	// database resolving a different pin rebuilds the route (R6).
	pinSigs map[string]string
	lineage bool // whether this instance keeps lineage
	pollOff bool // whether the repeated check of the database is off
	// fromFile is the routes that the file had when it was last read.
	fromFile map[string]bool
}

// setFileRoutes notes which routes the file has. Callers hold mu, or run before anything else does.
func (s *reloadState) setFileRoutes(cfg *config.RouteConfig) {
	s.fromFile = make(map[string]bool, len(cfg.Routes))
	for name := range cfg.Routes {
		s.fromFile[name] = true
	}
}

// needsRestart names a changed setting that a running route cannot take, or gives "". Its source and sinks
// are bound to its channels when it starts, and their secrets are read in its domain.
func needsRestart(old, new config.RouteSpec) string {
	switch {
	case old.From != new.From:
		return "from"
	case old.Domain != new.Domain:
		return "domain"
	case (old.ErrorPath == nil) != (new.ErrorPath == nil) || old.ErrorPath != nil && old.ErrorPath.Target != new.ErrorPath.Target:
		return "error_path"
	case !sameSinks(old.Sinks, new.Sinks):
		return "sinks"
	}
	return ""
}

// checkWrite answers for a route that the management API is asked to store: refused when this instance could
// not run it, so that a write that is answered with success is one that takes effect. It holds mu until the
// route is stored: a poll in between could start another version, which cannot change into this one.
func (s *reloadState) checkWrite(name string, spec config.RouteSpec, store func() error) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	refuse := func(format string, args ...any) error {
		return &management.ValidationError{Msg: fmt.Sprintf("route %q: ", name) + fmt.Sprintf(format, args...)}
	}
	if s.pollOff && s.fromFile[name] {
		return nil, refuse("it is in the file, and with %s=0 the file is read again before the database is; change it in the file", RoutePollIntervalEnv)
	}
	if err := s.pipe.CheckRoute(spec); err != nil {
		return nil, refuse("%v", err)
	}
	if old, running := s.cfg.Routes[name]; running {
		if key := needsRestart(old, spec); key != "" {
			return nil, refuse("%s changed, which a running route cannot take: disable the route, and write it again once it has stopped", key)
		}
	}
	if err := store(); err != nil {
		return nil, err
	}
	if s.pollOff {
		return []string{fmt.Sprintf("the route is stored, and runs from the next SIGHUP or start: %s is 0", RoutePollIntervalEnv)}, nil
	}
	return nil, nil
}

// runningRoutes lets the management API, which starts before the routes do, ask about them.
type runningRoutes struct {
	ready chan struct{} // closed once state is set
	state *reloadState
}

func (r *runningRoutes) set(state *reloadState) {
	r.state = state
	close(r.ready)
}

// check is a management.RouteCheck. A write that arrives while the routes start waits for them.
func (r *runningRoutes) check(ctx context.Context, name string, spec config.RouteSpec, store func() error) ([]string, error) {
	select {
	case <-r.ready:
		return r.state.checkWrite(name, spec, store)
	case <-ctx.Done():
		return nil, fmt.Errorf("the routes are still starting: %w", ctx.Err())
	}
}

// warnNotKept logs the settings of a route that this instance does not honour. It is called when a version of
// a route starts. The management API refuses the same settings, but a file can be written for more than one
// instance, and a route can be in the database from when the instance had the store.
func (s *reloadState) warnNotKept(name string, spec config.RouteSpec) {
	if spec.Records != nil && s.store == nil {
		log.Printf("[WARN] route %q has a records block, but no records are kept: set %s", name, DatabaseURLEnv)
	}
	if (spec.RetentionPolicy != "" || spec.RetentionPolicyExpr != "" || spec.SubjectIDExpr != "") && !s.lineage {
		log.Printf("[WARN] route %q has lineage settings, but no lineage is kept: set %s", name, LineagePathEnv)
	}
}

// pinSignature names the module each function step of a route resolves to right now. It is "" for a
// route with no function steps and nil store (no database: no pins to change).
func pinSignature(ctx context.Context, st *pgstore.Store, route string, spec config.RouteSpec) (string, error) {
	if st == nil {
		return "", nil
	}
	var parts []string
	for _, step := range spec.Steps {
		if step.Function == nil {
			continue
		}
		hash, err := st.ResolvePin(ctx, route, step.Function.Name)
		if errors.Is(err, pgstore.ErrNotPinned) {
			hash = "unpinned"
		} else if err != nil {
			return "", fmt.Errorf("resolve pin for %q: %w", step.Function.Name, err)
		}
		parts = append(parts, step.Function.Name+"="+hash)
	}
	sort.Strings(parts)
	return strings.Join(parts, ";"), nil
}

// generation returns a route's generation manager, or nil if the route is not running.
func (s *reloadState) generation(name string) *engine.GenerationManager {
	if s.pipe != nil {
		return s.pipe.Router.Generation(name)
	}
	return s.gens[name]
}

// allGenerations returns every running route's generation manager.
func (s *reloadState) allGenerations() map[string]*engine.GenerationManager {
	if s.pipe != nil {
		return s.pipe.Router.Generations()
	}
	out := make(map[string]*engine.GenerationManager, len(s.gens))
	for name, gm := range s.gens {
		out[name] = gm
	}
	return out
}

// startExecutor runs an executor under its own context, so that it can be stopped on its own
// once a reload has drained it.
func (s *reloadState) startExecutor(ctx context.Context, route string, ex *engine.Executor) {
	execCtx, cancel := context.WithCancel(ctx)
	s.cancelMu.Lock()
	s.cancels[ex] = cancel
	s.cancelMu.Unlock()
	go func() {
		s.exits <- exitResult{route: route, err: ex.Run(execCtx)}
	}()
}

// stopExecutor cancels an executor's run loop. Called once its generation has drained.
func (s *reloadState) stopExecutor(ex *engine.Executor) {
	s.cancelMu.Lock()
	cancel := s.cancels[ex]
	delete(s.cancels, ex)
	s.cancelMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// reload handles SIGHUP: it re-reads the config file. With a database, the file's routes are
// recorded as their new versions and the database decides what runs. Without one, a changed
// route is taken over in place, and a route the file adds needs a restart.
func (s *reloadState) reload(ctx context.Context, configPath string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if configPath == "" {
		log.Printf("[WARN] reload requested but config path not provided")
		return
	}
	newCfg, err := config.LoadRouteConfig(configPath)
	if err != nil {
		log.Printf("[ERROR] reload failed: %v", err)
		return
	}
	log.Printf("[INFO] hot reload triggered, checking %d route(s)", len(newCfg.Routes))
	s.setFileRoutes(newCfg)

	if s.store != nil {
		names := sortedRouteNames(newCfg.Routes)
		for _, name := range names {
			// Not recorded, so the version in the database stays the one that runs.
			if err := factory.ValidateKept(name, newCfg.Routes[name]); err != nil {
				log.Printf("[ERROR] route from the file was not applied: %v", err)
				continue
			}
			if err := s.store.RecordRoute(ctx, name, newCfg.Routes[name]); err != nil {
				log.Printf("[ERROR] route %q from the file was not recorded: %v", name, err)
			}
		}
		s.reconcile(ctx)
		return
	}

	for _, routeName := range sortedRouteNames(newCfg.Routes) {
		newRoute := newCfg.Routes[routeName]
		oldRoute, ok := s.cfg.Routes[routeName]
		if !ok {
			log.Printf("[WARN] route %q added (not reloading, requires restart)", routeName)
			continue
		}
		if oldRoute.RouteVersion == newRoute.RouteVersion {
			log.Printf("[INFO] route %q unchanged (version=%s)", routeName, truncateVersion(newRoute.RouteVersion))
			continue
		}
		log.Printf("[INFO] reloading route %q (version %s → %s)",
			routeName, truncateVersion(oldRoute.RouteVersion), truncateVersion(newRoute.RouteVersion))
		if err := s.takeOver(ctx, routeName, newRoute); err != nil {
			log.Printf("[WARN] route %q not reloaded: %v", routeName, err)
		}
	}
}

// pollDatabase brings the running routes in line with the database. It is the poll's entry point.
func (s *reloadState) pollDatabase(ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reconcile(ctx)
}

// reconcile applies the recorded route state: an active route not running is started, a running
// route whose recorded version differs is taken over, and a route that is no longer active is
// stopped. Callers hold mu.
func (s *reloadState) reconcile(ctx context.Context) {
	if s.pipe == nil || s.store == nil {
		return
	}
	states, err := s.store.RouteStates(ctx)
	if err != nil {
		log.Printf("[WARN] route poll failed: %v", err)
		return
	}
	for _, name := range sortedRecordNames(states) {
		rec := states[name]
		_, running := s.cfg.Routes[name]
		if rec.State != "active" {
			if running {
				s.removeRoute(name)
			}
			continue
		}
		spec := rec.Definition
		spec.RouteVersion = rec.VersionHash
		if !running {
			s.addRoute(ctx, name, spec)
			continue
		}
		if s.cfg.Routes[name].RouteVersion != spec.RouteVersion {
			s.changeRoute(ctx, name, spec)
			continue
		}
		// The same version can still resolve a function to a new module: rebuild the route then.
		current := s.cfg.Routes[name]
		sig, err := pinSignature(ctx, s.store, name, current)
		if err != nil {
			log.Printf("[WARN] route %q: %v", name, err)
			continue
		}
		if sig != s.pinSigs[name] {
			s.changeRoute(ctx, name, current)
		}
	}
}

// addRoute starts a route the database has and the daemon does not run.
func (s *reloadState) addRoute(ctx context.Context, name string, spec config.RouteSpec) {
	sig, err := pinSignature(ctx, s.store, name, spec)
	if err != nil {
		s.refuse(name, spec.RouteVersion, err)
		return
	}
	ex, err := s.pipe.AddRoute(ctx, name, spec)
	if err != nil {
		s.refuse(name, spec.RouteVersion, err)
		return
	}
	s.setPinSig(name, sig)
	attachViewer(s.viewer, name, ex)
	s.startExecutor(ctx, name, ex)
	s.cfg.Routes[name] = spec
	s.warnNotKept(name, spec)
	delete(s.refused, name)
	log.Printf("[INFO] route %q started (version %s)", name, truncateVersion(spec.RouteVersion))
}

// changeRoute applies a recorded new version to a running route.
func (s *reloadState) changeRoute(ctx context.Context, name string, spec config.RouteSpec) {
	sig, err := pinSignature(ctx, s.store, name, spec)
	if err != nil {
		s.refuse(name, spec.RouteVersion, err)
		return
	}
	if err := s.takeOver(ctx, name, spec); err != nil {
		s.refuse(name, spec.RouteVersion, err)
		return
	}
	s.setPinSig(name, sig)
	delete(s.refused, name)
	log.Printf("[INFO] route %q changed (version %s)", name, truncateVersion(spec.RouteVersion))
}

// removeRoute stops a route the database no longer runs. Its accepted messages finish before its
// executor stops; the daemon waits for that at shutdown.
func (s *reloadState) removeRoute(name string) {
	gm, err := s.pipe.RemoveRoute(name)
	if err != nil {
		log.Printf("[WARN] route %q not stopped: %v", name, err)
		return
	}
	delete(s.cfg.Routes, name)
	prev := gm.GetActiveGeneration()
	s.drains.Add(1)
	go func() {
		defer s.drains.Done()
		drainCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := gm.DrainAll(drainCtx, 10*time.Second); err != nil {
			log.Printf("[WARN] route %q drain error on stop: %v", name, err)
		}
		s.stopExecutor(prev.Executor)
	}()
	log.Printf("[INFO] route %q stopped", name)
}

// sameSinks reports whether two routes name the same sinks, in the same order. nil and empty are
// different: a route that names no sinks delivers to output.
func sameSinks(a, b []string) bool {
	if (a == nil) != (b == nil) || len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// takeOver replaces a running route's executor with one built from spec. A change that a running route cannot
// take (needsRestart) is refused.
func (s *reloadState) takeOver(ctx context.Context, name string, spec config.RouteSpec) error {
	gm := s.generation(name)
	if gm == nil {
		return fmt.Errorf("route %q is not running", name)
	}
	oldRoute := s.cfg.Routes[name]
	if key := needsRestart(oldRoute, spec); key != "" {
		return fmt.Errorf("%s changed: requires restart", key)
	}
	previous := gm.GetActiveGeneration()
	newExecutor, err := s.pipe.BuildExecutor(ctx, name, spec, previous.Executor.GetOutputChannel(), previous.Executor.GetErrorChannel())
	if err != nil {
		return fmt.Errorf("failed to build executor: %w", err)
	}
	attachViewer(s.viewer, name, newExecutor)
	if err := gm.Takeover(ctx, newExecutor, spec.RouteVersion); err != nil {
		return fmt.Errorf("takeover failed: %w", err)
	}
	// Takeover only makes the new generation active. Start its executor, or its input is never
	// read. Stop the previous executor once it has drained.
	s.startExecutor(ctx, name, newExecutor)
	go func(prev *engine.Generation) {
		if err := prev.WaitForDrained(ctx); err != nil && ctx.Err() == nil {
			log.Printf("[WARN] generation %d of %q did not drain: %v", prev.ID, name, err)
		}
		s.stopExecutor(prev.Executor)
	}(previous)
	s.cfg.Routes[name] = spec
	if oldRoute.RouteVersion != spec.RouteVersion { // not when only a function's pin changed
		s.warnNotKept(name, spec)
	}
	return nil
}

// refuse logs why a recorded change was not applied. Each version is logged once, not on every poll.
func (s *reloadState) refuse(name, version string, err error) {
	if s.refused == nil {
		s.refused = make(map[string]string)
	}
	if s.refused[name] == version {
		return
	}
	s.refused[name] = version
	log.Printf("[WARN] route %q version %s not applied: %v", name, truncateVersion(version), err)
}

// RoutePollIntervalEnv names the database poll interval. See routePollInterval.
const RoutePollIntervalEnv = "DIM_ROUTE_POLL_INTERVAL"

// routePollInterval reads DIM_ROUTE_POLL_INTERVAL: how often the daemon checks the database for
// route changes. Zero disables the poll. The default is two seconds.
func routePollInterval() (time.Duration, error) {
	v := os.Getenv(RoutePollIntervalEnv)
	if v == "" {
		v = "2s"
	}
	if v == "0" {
		return 0, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < 0 {
		return 0, fmt.Errorf("%s=%q: want a duration such as 2s, or 0 to disable", RoutePollIntervalEnv, v)
	}
	return d, nil
}

func sortedRouteNames(m map[string]config.RouteSpec) []string {
	names := make([]string, 0, len(m))
	for name := range m {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func sortedRecordNames(m map[string]pgstore.RouteRecord) []string {
	names := make([]string, 0, len(m))
	for name := range m {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// setPinSig records the pins a route was built with. Callers hold mu.
func (s *reloadState) setPinSig(name, sig string) {
	if s.pinSigs == nil {
		s.pinSigs = make(map[string]string)
	}
	s.pinSigs[name] = sig
}
