package factory

import (
	"context"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
)

func lineageConfig(expr string) *config.RouteConfig {
	return &config.RouteConfig{Routes: map[string]config.RouteSpec{
		"orders": {SubjectIDExpr: expr, RetentionPolicy: "default"},
	}}
}

// A delivered message gives one lineage event: the subject from the route's expression, the route's versions
// and retention, and no body or headers. The event type has no field for either.
func TestLineageEventTakesTheSubjectFromTheBody(t *testing.T) {
	var got []LineageEvent
	ctx := WithLineage(context.Background(), func(_ context.Context, ev LineageEvent) error {
		got = append(got, ev)
		return nil
	})
	cs := &channelSink{name: "output", in: engine.NewChannel("out", 1), write: func(context.Context, *engine.Message) error { return nil }}
	if err := attachDelivery(ctx, cs, lineageConfig("body.customer"), "out"); err != nil {
		t.Fatal(err)
	}

	msg := engine.NewMessage(map[string]interface{}{"customer": "alice", "card": "4111"}, "orders", "rv-2")
	msg.Metadata.CorrelationID = "corr-9"
	msg.Metadata.IngestedAt = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	cs.deliver(ctx, msg)

	if len(got) != 1 {
		t.Fatalf("events = %d, want 1", len(got))
	}
	ev := got[0]
	if ev.Subject != "alice" || ev.CorrelationID != "corr-9" || ev.Route != "orders" || ev.RouteVersion != "rv-2" || ev.RetentionPolicy != "default" {
		t.Errorf("event = %+v", ev)
	}
}

// A subject expression that does not compile refuses the route at build, not on the first message.
func TestBadSubjectExpressionRefusesTheRoute(t *testing.T) {
	ctx := WithLineage(context.Background(), func(context.Context, LineageEvent) error { return nil })
	if _, err := newKeeper(ctx, lineageConfig("body.(")); err == nil {
		t.Fatal("a subject_id_expr that does not compile was accepted")
	}
}

// A route with no subject expression gives events with an empty subject.
func TestRouteWithoutSubjectGivesEmptySubject(t *testing.T) {
	var got LineageEvent
	ctx := WithLineage(context.Background(), func(_ context.Context, ev LineageEvent) error {
		got = ev
		return nil
	})
	k, err := newKeeper(ctx, lineageConfig(""))
	if err != nil {
		t.Fatal(err)
	}
	if err := k.keepLineage(ctx, engine.NewMessage(map[string]interface{}{"x": 1}, "orders", "rv-1")); err != nil {
		t.Fatal(err)
	}
	if got.Subject != "" {
		t.Errorf("subject = %q, want empty", got.Subject)
	}
}

func retentionConfig(static, dynamic string) *config.RouteConfig {
	return &config.RouteConfig{Routes: map[string]config.RouteSpec{
		"orders": {RetentionPolicy: static, RetentionPolicyExpr: dynamic},
	}}
}

// retention_policy_expr is evaluated for each message, so the policy follows the message.
func TestRetentionExpressionChoosesThePolicyPerMessage(t *testing.T) {
	var got []LineageEvent
	ctx := WithLineage(context.Background(), func(_ context.Context, ev LineageEvent) error {
		got = append(got, ev)
		return nil
	})
	cs := &channelSink{name: "output", in: engine.NewChannel("out", 1), write: func(context.Context, *engine.Message) error { return nil }}
	if err := attachDelivery(ctx, cs, retentionConfig("", `body.kind = "card" ? "pci" : "default"`), "out"); err != nil {
		t.Fatal(err)
	}
	cs.deliver(ctx, engine.NewMessage(map[string]interface{}{"kind": "card"}, "orders", "rv-1"))
	cs.deliver(ctx, engine.NewMessage(map[string]interface{}{"kind": "book"}, "orders", "rv-1"))

	if len(got) != 2 || got[0].RetentionPolicy != "pci" || got[1].RetentionPolicy != "default" {
		t.Fatalf("policies = %+v, want pci then default", got)
	}
}

// An expression that does not give a policy name keeps nothing: a row under the wrong window is not kept.
func TestRetentionExpressionThatIsNotAStringKeepsNothing(t *testing.T) {
	var got []LineageEvent
	ctx := WithLineage(context.Background(), func(_ context.Context, ev LineageEvent) error {
		got = append(got, ev)
		return nil
	})
	cs := &channelSink{name: "output", in: engine.NewChannel("out", 1), write: func(context.Context, *engine.Message) error { return nil }}
	if err := attachDelivery(ctx, cs, retentionConfig("", `body.amount`), "out"); err != nil {
		t.Fatal(err)
	}
	cs.deliver(ctx, engine.NewMessage(map[string]interface{}{"amount": 12}, "orders", "rv-1"))

	if len(got) != 0 {
		t.Errorf("a non-string policy kept %d rows", len(got))
	}
}

// A route with both keys is ambiguous, so it is refused at build, and so is an expression that does not compile.
func TestRetentionKeysAreRefusedWhenAmbiguousOrBroken(t *testing.T) {
	ctx := WithLineage(context.Background(), func(context.Context, LineageEvent) error { return nil })
	cs := &channelSink{name: "output", in: engine.NewChannel("out", 1), write: func(context.Context, *engine.Message) error { return nil }}
	if err := attachDelivery(ctx, cs, retentionConfig("pci", `"pci"`), "out"); err == nil {
		t.Error("a route with both retention keys was accepted")
	}
	if err := attachDelivery(ctx, cs, retentionConfig("", `body.(`), "out"); err == nil {
		t.Error("an uncompilable retention_policy_expr was accepted")
	}
}
