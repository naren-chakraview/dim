package factory

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"reflect"
	"sort"
	"sync"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/lineage"
)

// InstanceIDEnv names this instance. OpenLineage events are namespaced by it, so two instances of the
// same route can be told apart. Unset, the namespace is defaultOpenLineageNamespace.
const (
	InstanceIDEnv               = "DIMD_INSTANCE_ID"
	defaultOpenLineageNamespace = "dim"
	openLineageDeadLetterStage  = "openlineage_dead_letter" // a message the export could not send, delivered to on_export_failure
	errorPathStage              = "error_path"              // a message on a route's error path (set by the dead-letter path and the executor)
	openLineageDeadLetterBuffer = 100
	openLineageStopTimeout      = 10 * time.Second
)

type openLineageKey struct{}

// WithOpenLineage returns a context carrying the router that exports route runs. A build without one
// exports nothing.
func WithOpenLineage(ctx context.Context, r *openLineageRouter) context.Context {
	return context.WithValue(ctx, openLineageKey{}, r)
}

func openLineageFrom(ctx context.Context) *openLineageRouter {
	r, _ := ctx.Value(openLineageKey{}).(*openLineageRouter)
	return r
}

// openLineageRouter exports each configured route's runs. It holds one emitter per route with export
// enabled, merges a run's deliveries to several sinks into one event, and sends a FAIL event for a
// message that reaches the route's error path.
type openLineageRouter struct {
	lifetime  context.Context
	namespace string
	sinkChs   map[string]*engine.Channel // the channel each named sink reads; the dead-letter bridge sends to them

	mu      sync.Mutex
	routes  map[string]*olRoute
	pending map[string]*pendingRun // a run waiting for its other sinks, by route and run ID
}

// olRoute is one route's export: the settings it was started with, the emitter, and what an event needs.
type olRoute struct {
	spec    config.OpenLineageSpec
	emitter *lineage.OpenLineageEmitter
	source  string
	sinks   []string
	schema  []lineage.SchemaField
	window  time.Duration // how long a run waits for its other sinks before it is sent with the sinks it has
}

// pendingRun is a delivered message waiting for its other sinks, so one event covers them all.
type pendingRun struct {
	route   string
	corrID  string
	outputs map[string]bool
	timer   *time.Timer
}

// newOpenLineageRouter makes a router whose emitters run under lifetime.
func newOpenLineageRouter(lifetime context.Context, sinkChs map[string]*engine.Channel) *openLineageRouter {
	ns := os.Getenv(InstanceIDEnv)
	if ns == "" {
		ns = defaultOpenLineageNamespace
	}
	return &openLineageRouter{
		lifetime:  lifetime,
		namespace: ns,
		sinkChs:   sinkChs,
		routes:    make(map[string]*olRoute),
		pending:   make(map[string]*pendingRun),
	}
}

// anyOpenLineage reports whether a route in cfg exports.
func anyOpenLineage(cfg *config.RouteConfig) bool {
	for _, spec := range cfg.Routes {
		if spec.OpenLineage != nil && spec.OpenLineage.Enabled {
			return true
		}
	}
	return false
}

// configure brings a route's export in line with its spec. An unchanged openlineage block keeps the
// running emitter; a changed one replaces it, flushing the old one first. A route with no enabled block
// has no export. The nil router does nothing, so builds without OpenLineage pass through.
func (r *openLineageRouter) configure(name string, spec config.RouteSpec) {
	if r == nil {
		return
	}
	var stop []*olRoute
	r.mu.Lock()
	old := r.routes[name]
	sinks := spec.Sinks
	if len(sinks) == 0 {
		sinks = []string{outputSinkName}
	}
	if spec.OpenLineage == nil || !spec.OpenLineage.Enabled {
		if old != nil {
			delete(r.routes, name)
			stop = append(stop, old)
		}
		r.mu.Unlock()
		stopRoutes(stop)
		return
	}
	if old != nil && reflect.DeepEqual(old.spec, *spec.OpenLineage) {
		// Same export: keep the emitter, refresh what an event names.
		old.source, old.sinks, old.schema = spec.From, sinks, schemaFieldsOf(spec.Contracts)
		r.mu.Unlock()
		return
	}
	if old != nil {
		delete(r.routes, name)
		stop = append(stop, old)
	}
	rt := r.start(name, *spec.OpenLineage)
	rt.source, rt.sinks, rt.schema = spec.From, sinks, schemaFieldsOf(spec.Contracts)
	r.routes[name] = rt
	r.mu.Unlock()
	stopRoutes(stop)
}

// remove stops a route's export, flushing what it has queued. A route that is not exporting is a no-op.
func (r *openLineageRouter) remove(name string) {
	if r == nil {
		return
	}
	r.mu.Lock()
	old := r.routes[name]
	delete(r.routes, name)
	r.mu.Unlock()
	if old != nil {
		stopRoutes([]*olRoute{old})
	}
}

// start builds and starts a route's emitter. A dead-letter channel and its bridge are made when
// on_export_failure names a sink. The caller holds r.mu.
func (r *openLineageRouter) start(name string, spec config.OpenLineageSpec) *olRoute {
	var dl chan interface{}
	if spec.OnExportFailure != "" {
		dl = make(chan interface{}, openLineageDeadLetterBuffer)
		go r.bridge(name, spec.OnExportFailure, dl)
	}
	em := lineage.NewOpenLineageEmitterWithDeadLetter(spec.MarquezURL, spec.EffectiveBatchSize(), spec.EffectiveFlushIntervalMs(), dl)
	em.Start(r.lifetime)
	return &olRoute{
		spec:    spec,
		emitter: em,
		window:  time.Duration(spec.EffectiveFlushIntervalMs()) * time.Millisecond,
	}
}

// stopRoutes flushes and stops each route's emitter. It runs without r.mu, so a slow export does not hold
// up deliveries for other routes.
func stopRoutes(routes []*olRoute) {
	for _, rt := range routes {
		ctx, cancel := context.WithTimeout(context.Background(), openLineageStopTimeout)
		if err := rt.emitter.Stop(ctx); err != nil {
			log.Printf("[WARN] openlineage: export did not finish on stop: %v", err)
		}
		cancel()
	}
}

// bridge delivers each event the export could not send to the on_export_failure sink, as a message. The
// message carries the stage that keeps the sink from exporting it again.
func (r *openLineageRouter) bridge(route, sink string, dl chan interface{}) {
	for {
		select {
		case <-r.lifetime.Done():
			return
		case v, ok := <-dl:
			if !ok {
				return
			}
			ev, ok := v.(*lineage.OpenLineageEvent)
			if !ok {
				continue
			}
			ch := r.sinkChs[sink]
			if ch == nil {
				log.Printf("[WARN] openlineage: route %q: on_export_failure sink %q is not running; event dropped", route, sink)
				continue
			}
			msg := &engine.Message{
				Headers: make(map[string]interface{}),
				Body:    ev,
				Metadata: engine.Metadata{
					Stage:         openLineageDeadLetterStage,
					CorrelationID: ev.Run.RunID,
				},
			}
			if err := ch.Send(r.lifetime, msg); err != nil {
				log.Printf("[WARN] openlineage: route %q: could not deliver failed event to %q: %v", route, sink, err)
			}
		}
	}
}

// hook is the delivery callback for one sink. A message a sink delivered is a COMPLETE for its route,
// merged with the route's other sinks. A message on the error path is a FAIL. The dead-letter bridge's own
// messages are never exported.
func (r *openLineageRouter) hook(sink string) func(context.Context, *engine.Message) error {
	return func(_ context.Context, msg *engine.Message) error {
		if msg == nil {
			return nil
		}
		switch msg.Metadata.Stage {
		case openLineageDeadLetterStage:
			return nil
		case errorPathStage:
			r.emitFail(msg.Metadata.Route, msg.Metadata.CorrelationID, sink)
		default:
			r.complete(msg.Metadata.Route, msg.Metadata.CorrelationID, sink)
		}
		return nil
	}
}

// complete records that a message reached sink. When every sink of the route has it, the run is sent as one
// COMPLETE event. Otherwise the run waits up to the route's flush interval for the others, then is sent
// with the sinks it has.
func (r *openLineageRouter) complete(route, corrID, sink string) {
	if corrID == "" {
		return
	}
	r.mu.Lock()
	rt := r.routes[route]
	if rt == nil {
		r.mu.Unlock()
		return
	}
	key := route + "|" + lineage.RunIDFor(corrID)
	p := r.pending[key]
	if p == nil {
		p = &pendingRun{route: route, corrID: corrID, outputs: make(map[string]bool)}
		r.pending[key] = p
		p.timer = time.AfterFunc(rt.window, func() { r.expire(key) })
	}
	p.outputs[sink] = true
	var done *pendingRun
	if len(p.outputs) >= len(rt.sinks) {
		delete(r.pending, key)
		p.timer.Stop()
		done = p
	}
	r.mu.Unlock()
	if done != nil {
		r.emitRun(route, corrID, "COMPLETE", done.outputs)
	}
}

// expire sends a run that did not reach all its sinks within the window, with the sinks it did reach.
func (r *openLineageRouter) expire(key string) {
	r.mu.Lock()
	p := r.pending[key]
	delete(r.pending, key)
	r.mu.Unlock()
	if p != nil {
		r.emitRun(p.route, p.corrID, "COMPLETE", p.outputs)
	}
}

// emitFail sends the FAIL event for a message that reached the error path, with the error sink as output.
func (r *openLineageRouter) emitFail(route, corrID, sink string) {
	r.emitRun(route, corrID, "FAIL", map[string]bool{sink: true})
}

// emitRun builds and queues one event for a route. A route whose export has stopped, or whose queue is full,
// loses the event: the emitter already logs and counts that.
func (r *openLineageRouter) emitRun(route, corrID, typ string, outputs map[string]bool) {
	r.mu.Lock()
	rt := r.routes[route]
	r.mu.Unlock()
	if rt == nil || corrID == "" {
		return
	}
	names := make([]string, 0, len(outputs))
	for o := range outputs {
		names = append(names, o)
	}
	sort.Strings(names)
	ev, err := lineage.BuildRunEvent(lineage.RunEvent{
		Type: typ, Time: time.Now(), Namespace: r.namespace, Route: route,
		Source: rt.source, Outputs: names, Schema: rt.schema, CorrelationID: corrID,
	})
	if err != nil {
		log.Printf("[WARN] openlineage: route %q: %v", route, err)
		return
	}
	if err := rt.emitter.Emit(ev); err != nil {
		log.Printf("[WARN] openlineage: route %q: event not queued: %v", route, err)
	}
}

// shutdown sends every run still waiting for its sinks, then stops every export, flushing what is queued.
// Call it after the routes and sinks have drained, so no delivery is still to come.
func (r *openLineageRouter) shutdown() {
	if r == nil {
		return
	}
	r.mu.Lock()
	waiting := make([]*pendingRun, 0, len(r.pending))
	for key, p := range r.pending {
		p.timer.Stop()
		waiting = append(waiting, p)
		delete(r.pending, key)
	}
	routes := make([]*olRoute, 0, len(r.routes))
	for name, rt := range r.routes {
		routes = append(routes, rt)
		delete(r.routes, name)
	}
	r.mu.Unlock()
	for _, p := range waiting {
		r.emitRun(p.route, p.corrID, "COMPLETE", p.outputs)
	}
	stopRoutes(routes)
}

// schemaFieldsOf names the fields of a route's first contract, with their JSON types. Names and types only;
// no value.
func schemaFieldsOf(contracts []config.ContractSpec) []lineage.SchemaField {
	if len(contracts) == 0 {
		return nil
	}
	schema := contracts[0].Schema
	if s, ok := schema.(string); ok {
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			return nil
		}
		schema = m
	}
	m, ok := schema.(map[string]interface{})
	if !ok {
		return nil
	}
	props, ok := m["properties"].(map[string]interface{})
	if !ok {
		return nil
	}
	names := make([]string, 0, len(props))
	for n := range props {
		names = append(names, n)
	}
	sort.Strings(names)
	fields := make([]lineage.SchemaField, 0, len(names))
	for _, n := range names {
		typ, _ := props[n].(map[string]interface{})["type"].(string)
		fields = append(fields, lineage.SchemaField{Name: n, Type: typ})
	}
	return fields
}
