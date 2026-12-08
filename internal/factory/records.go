package factory

import (
	"context"
	"fmt"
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

func recordPolicies(cfg *config.RouteConfig) map[string]recordPolicy {
	out := map[string]recordPolicy{}
	for name, route := range cfg.Routes {
		if route.Records == nil {
			continue
		}
		p := recordPolicy{days: route.Records.RetentionDays}
		if len(route.Contracts) > 0 {
			p.schema = route.Contracts[0].ID
		}
		out[name] = p
	}
	return out
}

// recordHook returns the function that keeps a route's delivered messages as records, or nil when the build
// has no record writer or no route opts in.
func recordHook(ctx context.Context, cfg *config.RouteConfig) func(context.Context, *engine.Message) error {
	write := recordsFrom(ctx)
	policies := recordPolicies(cfg)
	if write == nil || len(policies) == 0 {
		return nil
	}
	return func(ctx context.Context, msg *engine.Message) error {
		p, ok := policies[msg.Metadata.Route]
		if !ok {
			return nil
		}
		ingested := msg.Metadata.IngestedAt
		if ingested.IsZero() {
			ingested = time.Now()
		}
		ingested = ingested.UTC()
		return write(ctx, Record{
			Route:           msg.Metadata.Route,
			Schema:          p.schema,
			RecordID:        msg.Metadata.CorrelationID,
			RouteVersion:    msg.Metadata.RouteVersion,
			ContractVersion: msg.Metadata.ContractVersion,
			FunctionHash:    msg.Metadata.FunctionHash,
			Headers:         msg.Headers,
			Body:            msg.Body,
			IngestedAt:      ingested,
			ExpiresAt:       ingested.Add(time.Duration(p.days) * 24 * time.Hour),
		})
	}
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

// lineageHook returns the function that keeps a route's delivered messages as lineage, or nil when the build
// has no lineage writer. A subject_id_expr that does not compile is an error, so the route is refused.
func lineageHook(ctx context.Context, cfg *config.RouteConfig) (func(context.Context, *engine.Message) error, error) {
	write := lineageFrom(ctx)
	if write == nil {
		return nil, nil
	}
	routes := map[string]lineageRoute{}
	for name, route := range cfg.Routes {
		if route.RetentionPolicy != "" && route.RetentionPolicyExpr != "" {
			return nil, fmt.Errorf("route %q: set retention_policy or retention_policy_expr, not both", name)
		}
		lr := lineageRoute{retention: route.RetentionPolicy}
		if route.RetentionPolicyExpr != "" {
			ev, err := expr.CompileExpression(route.RetentionPolicyExpr)
			if err != nil {
				return nil, fmt.Errorf("route %q: retention_policy_expr: %w", name, err)
			}
			lr.retentionExpr = ev
		}
		if route.SubjectIDExpr != "" {
			ev, err := expr.CompileExpression(route.SubjectIDExpr)
			if err != nil {
				return nil, fmt.Errorf("route %q: subject_id_expr: %w", name, err)
			}
			lr.subject = ev
		}
		routes[name] = lr
	}
	return func(ctx context.Context, msg *engine.Message) error {
		lr, ok := routes[msg.Metadata.Route]
		if !ok {
			return nil
		}
		subject, err := subjectOf(lr.subject, msg)
		if err != nil {
			return fmt.Errorf("route %q: subject_id_expr: %w", msg.Metadata.Route, err)
		}
		// A policy that cannot be worked out keeps nothing rather than a row under the wrong window.
		policy, err := retentionOf(lr, msg)
		if err != nil {
			return fmt.Errorf("route %q: retention_policy_expr: %w", msg.Metadata.Route, err)
		}
		ingested := msg.Metadata.IngestedAt
		if ingested.IsZero() {
			ingested = time.Now()
		}
		return write(ctx, LineageEvent{
			CorrelationID:   msg.Metadata.CorrelationID,
			Route:           msg.Metadata.Route,
			RouteVersion:    msg.Metadata.RouteVersion,
			ContractVersion: msg.Metadata.ContractVersion,
			RetentionPolicy: policy,
			Subject:         subject,
			IngestedAt:      ingested.UTC(),
		})
	}, nil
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

// attachDelivery makes a sink report each delivered message to the route's records and lineage. A sink
// has one delivery callback, so both hooks share it. A message delivered to several sinks gives one record
// and one lineage row: the stores keep the first write per ID.
// sinkName is the sink the adapter writes to: an OpenLineage run is merged across a route's sinks by name.
func attachDelivery(ctx context.Context, sink SinkAdapter, cfg *config.RouteConfig, sinkName string) error {
	records := recordHook(ctx, cfg)
	lineage, err := lineageHook(ctx, cfg)
	if err != nil {
		return err
	}
	olHook := openLineageHookFrom(ctx, sinkName)
	if records == nil && lineage == nil && olHook == nil {
		return nil
	}
	keep := func(ctx context.Context, msg *engine.Message) error {
		var first error
		if records != nil {
			first = records(ctx, msg)
		}
		if lineage != nil {
			if err := lineage(ctx, msg); err != nil && first == nil {
				first = err
			}
		}
		if olHook != nil {
			if err := olHook(ctx, msg); err != nil && first == nil {
				first = err
			}
		}
		return first
	}
	setDeliveryCallback(sink, keep)
	return nil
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
