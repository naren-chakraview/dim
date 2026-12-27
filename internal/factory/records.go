package factory

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/expr"
)

// Record is one delivered message kept for a route that declares a records block.
type Record struct {
	FunctionHash    string // the last registry function that changed the body, or "" for none
	Route           string
	Schema          string // the route's first contract ID, or "" when it declares none
	RecordID        string // the correlation ID: stable for one version of a source record
	RouteVersion    string
	ContractVersion string
	Headers         map[string]interface{}
	Body            interface{}
	IngestedAt      time.Time
	ExpiresAt       time.Time
}

// RecordWriter stores one record. The daemon supplies it from the instance database.
type RecordWriter func(ctx context.Context, rec Record) error

type recordsKey struct{}

// WithRecords returns a context carrying the record writer. A build without one keeps no records,
// even for routes that declare a records block: the store is an instance-database feature.
func WithRecords(ctx context.Context, w RecordWriter) context.Context {
	return context.WithValue(ctx, recordsKey{}, w)
}

func recordsFrom(ctx context.Context) RecordWriter {
	w, _ := ctx.Value(recordsKey{}).(RecordWriter)
	return w
}

// recordPolicy is one route's retention window and schema.
type recordPolicy struct {
	days   int
	schema string
}

// keeping is what one version of a route keeps of the messages it delivers.
type keeping struct {
	records *recordPolicy // nil when the route has no records block
	lineage lineageRoute
}

// keeper gives each delivered message to the record and lineage writers, under the settings of the route
// that processed it. A route is set when it is built: at startup, on a reload, and when it is added or changed
// at run time. A nil keeper keeps nothing.
type keeper struct {
	records RecordWriter
	lineage LineageWriter

	mu     sync.RWMutex
	routes map[string]*keptRoute
}

// keptRoute is a route's settings by route version. A message can be delivered after its route has changed
// or stopped, and is kept under the version that processed it. So versions stay until the daemon stops: one
// small entry for each change to a route.
type keptRoute struct {
	versions map[string]keeping
	latest   keeping // for a message with no version, or one that was not set
}

// newKeeper makes the keeper for a build, with the routes of cfg. It is nil when the build has no writer.
func newKeeper(ctx context.Context, cfg *config.RouteConfig) (*keeper, error) {
	k := &keeper{records: recordsFrom(ctx), lineage: lineageFrom(ctx), routes: map[string]*keptRoute{}}
	if k.records == nil && k.lineage == nil {
		return nil, nil
	}
	for name, spec := range cfg.Routes {
		if err := k.set(name, spec); err != nil {
			return nil, err
		}
	}
	return k, nil
}

// set makes spec the route's current settings. Call it before a message can reach that version of the route.
func (k *keeper) set(name string, spec config.RouteSpec) error {
	if k == nil {
		return nil
	}
	lr, err := newLineageRoute(name, spec)
	if err != nil {
		return err
	}
	s := keeping{lineage: lr}
	if spec.Records != nil {
		s.records = &recordPolicy{days: spec.Records.RetentionDays}
		if len(spec.Contracts) > 0 {
			s.records.schema = spec.Contracts[0].ID
		}
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	r := k.routes[name]
	if r == nil {
		r = &keptRoute{versions: map[string]keeping{}}
		k.routes[name] = r
	}
	r.versions[spec.RouteVersion], r.latest = s, s
	return nil
}

// of gives the route that processed a message and what it keeps. That is not always the route the message
// names: a route step puts its target there.
func (k *keeper) of(msg *engine.Message) (string, keeping, bool) {
	name := msg.Metadata.ExecutedBy
	if name == "" {
		name = msg.Metadata.Route
	}
	k.mu.RLock()
	defer k.mu.RUnlock()
	r := k.routes[name]
	if r == nil {
		return name, keeping{}, false
	}
	if s, ok := r.versions[msg.Metadata.RouteVersion]; ok {
		return name, s, true
	}
	return name, r.latest, true
}

// keepRecord keeps a delivered message as a record when its route opts in. A failed message is not a record,
// although an error path may target a sink that the route also delivers to.
func (k *keeper) keepRecord(ctx context.Context, msg *engine.Message) error {
	name, s, ok := k.of(msg)
	if !ok || s.records == nil || msg.Metadata.Stage == errorPathStage {
		return nil
	}
	ingested := msg.Metadata.IngestedAt
	if ingested.IsZero() {
		ingested = time.Now()
	}
	ingested = ingested.UTC()
	return k.records(ctx, Record{
		Route:           name,
		Schema:          s.records.schema,
		RecordID:        msg.Metadata.CorrelationID,
		RouteVersion:    msg.Metadata.RouteVersion,
		ContractVersion: msg.Metadata.ContractVersion,
		FunctionHash:    msg.Metadata.FunctionHash,
		Headers:         msg.Headers,
		Body:            msg.Body,
		IngestedAt:      ingested,
		ExpiresAt:       ingested.Add(time.Duration(s.records.days) * 24 * time.Hour),
	})
}

// LineageEvent is one delivered message as lineage keeps it: where it came from and whose it was. It
// carries no body and no headers.
type LineageEvent struct {
	CorrelationID   string
	Route           string
	RouteVersion    string
	ContractVersion string
	RetentionPolicy string
	Subject         string // the subject ID from the route's subject_id_expr; "" when there is none
	IngestedAt      time.Time
}

// LineageWriter stores one lineage event. The daemon supplies it when lineage is configured.
type LineageWriter func(ctx context.Context, ev LineageEvent) error

type lineageKey struct{}

// WithLineage returns a context carrying the lineage writer. A build without one keeps no lineage.
func WithLineage(ctx context.Context, w LineageWriter) context.Context {
	return context.WithValue(ctx, lineageKey{}, w)
}

func lineageFrom(ctx context.Context) LineageWriter {
	w, _ := ctx.Value(lineageKey{}).(LineageWriter)
	return w
}

// lineageRoute is one route's lineage settings, compiled once at build.
type lineageRoute struct {
	retention     string
	retentionExpr *expr.Evaluator // nil unless the route has retention_policy_expr
	subject       *expr.Evaluator // nil when the route has no subject_id_expr
}

// newLineageRoute reads a route's lineage settings. One that cannot work is an error, so the route is refused.
func newLineageRoute(name string, route config.RouteSpec) (lineageRoute, error) {
	if route.RetentionPolicy != "" && route.RetentionPolicyExpr != "" {
		return lineageRoute{}, fmt.Errorf("route %q: set retention_policy or retention_policy_expr, not both", name)
	}
	lr := lineageRoute{retention: route.RetentionPolicy}
	if route.RetentionPolicyExpr != "" {
		ev, err := expr.CompileExpression(route.RetentionPolicyExpr)
		if err != nil {
			return lineageRoute{}, fmt.Errorf("route %q: retention_policy_expr: %w", name, err)
		}
		lr.retentionExpr = ev
	}
	if route.SubjectIDExpr != "" {
		ev, err := expr.CompileExpression(route.SubjectIDExpr)
		if err != nil {
			return lineageRoute{}, fmt.Errorf("route %q: subject_id_expr: %w", name, err)
		}
		lr.subject = ev
	}
	return lr, nil
}

// keepLineage keeps a delivered message as lineage.
func (k *keeper) keepLineage(ctx context.Context, msg *engine.Message) error {
	name, s, ok := k.of(msg)
	if !ok {
		return nil
	}
	subject, err := subjectOf(s.lineage.subject, msg)
	if err != nil {
		return fmt.Errorf("route %q: subject_id_expr: %w", name, err)
	}
	// A policy that cannot be worked out keeps nothing rather than a row under the wrong window.
	policy, err := retentionOf(s.lineage, msg)
	if err != nil {
		return fmt.Errorf("route %q: retention_policy_expr: %w", name, err)
	}
	ingested := msg.Metadata.IngestedAt
	if ingested.IsZero() {
		ingested = time.Now()
	}
	return k.lineage(ctx, LineageEvent{
		CorrelationID:   msg.Metadata.CorrelationID,
		Route:           name,
		RouteVersion:    msg.Metadata.RouteVersion,
		ContractVersion: msg.Metadata.ContractVersion,
		RetentionPolicy: policy,
		Subject:         subject,
		IngestedAt:      ingested.UTC(),
	})
}

// retentionOf gives the retention policy name for one message: the route's static name, or what its expression
// yields. The expression must yield a string; anything else is an error.
func retentionOf(lr lineageRoute, msg *engine.Message) (string, error) {
	if lr.retentionExpr == nil {
		return lr.retention, nil
	}
	v, err := lr.retentionExpr.Eval(exprContext(msg))
	if err != nil {
		return "", err
	}
	s, ok := v.(string)
	if !ok || s == "" {
		return "", fmt.Errorf("must yield a policy name, got %v", v)
	}
	return s, nil
}

// exprContext is what the route's expressions see: the body, the headers and the principal's subject.
func exprContext(msg *engine.Message) map[string]interface{} {
	principal := map[string]interface{}{}
	if msg.Metadata.Principal != nil {
		principal["subject"] = msg.Metadata.Principal.Subject
	}
	return map[string]interface{}{"body": msg.Body, "headers": msg.Headers, "principal": principal}
}

// subjectOf evaluates a route's subject expression over the message's body, headers and principal.
// An expression that yields nothing gives "".
func subjectOf(ev *expr.Evaluator, msg *engine.Message) (string, error) {
	if ev == nil {
		return "", nil
	}
	v, err := ev.Eval(exprContext(msg))
	if err != nil {
		return "", err
	}
	if v == nil {
		return "", nil
	}
	if s, ok := v.(string); ok {
		return s, nil
	}
	return fmt.Sprint(v), nil
}

// attachDelivery makes a sink keep what the routes of cfg keep. It is for a build whose routes do not change;
// a runtime pipeline attaches its own keeper.
func attachDelivery(ctx context.Context, sink SinkAdapter, cfg *config.RouteConfig, sinkName string) error {
	k, err := newKeeper(ctx, cfg)
	if err != nil {
		return err
	}
	k.attach(ctx, sink, sinkName)
	return nil
}

// attach makes a sink report each delivered message to the records and lineage. A sink has one delivery
// callback, so the hooks share it. A message delivered to several sinks gives one record and one lineage row:
// the stores keep the first write per ID.
// sinkName is the sink the adapter writes to: an OpenLineage run is merged across a route's sinks by name.
func (k *keeper) attach(ctx context.Context, sink SinkAdapter, sinkName string) {
	var hooks []func(context.Context, *engine.Message) error
	if k != nil && k.records != nil {
		hooks = append(hooks, k.keepRecord)
	}
	if k != nil && k.lineage != nil {
		hooks = append(hooks, k.keepLineage)
	}
	if olHook := openLineageHookFrom(ctx, sinkName); olHook != nil {
		hooks = append(hooks, olHook)
	}
	if len(hooks) == 0 {
		return
	}
	setDeliveryCallback(sink, func(ctx context.Context, msg *engine.Message) error {
		var first error
		for _, hook := range hooks {
			if err := hook(ctx, msg); err != nil && first == nil {
				first = err
			}
		}
		return first
	})
}

// attachOpenLineageHook connects only the OpenLineage hook to a sink. An error sink that no route names
// as a sink uses it: its messages are FAILs, and nothing else is recorded for it.
func attachOpenLineageHook(ctx context.Context, sink SinkAdapter, sinkName string) {
	if hook := openLineageHookFrom(ctx, sinkName); hook != nil {
		setDeliveryCallback(sink, hook)
	}
}

// openLineageHookFrom is the OpenLineage hook for a sink, or nil when the build exports nothing.
func openLineageHookFrom(ctx context.Context, sinkName string) func(context.Context, *engine.Message) error {
	if r := openLineageFrom(ctx); r != nil {
		return r.hook(sinkName)
	}
	return nil
}

// setDeliveryCallback sets the callback a sink calls for each message it delivered. Each sink kind has its
// own delivery path.
func setDeliveryCallback(sink SinkAdapter, keep func(context.Context, *engine.Message) error) {
	switch s := sink.(type) {
	case *channelSink:
		s.onDelivered = keep
	case *FileSinkAdapter:
		s.sink.OnWritten(keep)
	}
}
