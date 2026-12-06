package steps

import (
	"context"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
)

// runRoute builds a route's steps from its spec and runs one message through them.
func runRoute(t *testing.T, specs []config.StepSpec, body interface{}) ([]*engine.Message, error) {
	t.Helper()
	steps, names, err := BuildStepsFromSpec(specs, nil, "r", nil)
	if err != nil {
		t.Fatalf("BuildStepsFromSpec: %v", err)
	}
	if len(names) != len(specs) {
		t.Fatalf("step names = %v, want one per spec", names)
	}
	e := engine.NewExecutorWithStepNames("wired", engine.NewChannel("in", 1), engine.NewChannel("out", 1), nil, steps, names)
	return e.ProcessMessageAll(context.Background(), engine.NewMessage(body, "r", "v1"))
}

// A split route emits one message per element, in array order, each carrying the element as its body.
func TestSplitRouteEmitsEachElementInOrder(t *testing.T) {
	specs := []config.StepSpec{{Split: &config.SplitStepSpec{
		Expr:       `body.items`,
		OutputExpr: `{"sku": body.sku}`,
	}}}
	outs, err := runRoute(t, specs, map[string]interface{}{"items": []interface{}{
		map[string]interface{}{"sku": "A"}, map[string]interface{}{"sku": "B"}, map[string]interface{}{"sku": "C"},
	}})
	if err != nil {
		t.Fatalf("ProcessMessageAll: %v", err)
	}
	if len(outs) != 3 {
		t.Fatalf("got %d outputs, want 3", len(outs))
	}
	for i, want := range []string{"A", "B", "C"} {
		got, _ := outs[i].Body.(map[string]interface{})["sku"].(string)
		if got != want {
			t.Errorf("output %d sku = %q, want %q: order or output_expr is wrong", i, got, want)
		}
	}
}

// A split of a non-array is an error by default, which sends the message to the route's error path.
func TestSplitOfNonArrayIsAnErrorByDefault(t *testing.T) {
	specs := []config.StepSpec{{Split: &config.SplitStepSpec{Expr: `body.items`}}}
	if _, err := runRoute(t, specs, map[string]interface{}{"items": "not a list"}); err == nil {
		t.Fatal("split of a non-array was accepted")
	}
}

// With on_non_array: skip, a non-array produces no messages and no error.
func TestSplitOfNonArrayCanBeSkipped(t *testing.T) {
	specs := []config.StepSpec{{Split: &config.SplitStepSpec{Expr: `body.items`, OnNonArray: "skip"}}}
	outs, err := runRoute(t, specs, map[string]interface{}{"items": "not a list"})
	if err != nil {
		t.Fatalf("skip still errored: %v", err)
	}
	if len(outs) != 0 {
		t.Errorf("skip produced %d outputs, want 0", len(outs))
	}
}

// A count aggregate with no timeout is refused when the route is built, so no group can wait forever.
func TestCountAggregateWithoutTimeoutIsRefusedAtBuild(t *testing.T) {
	specs := []config.StepSpec{{Aggregate: &config.AggregateStepSpec{
		CorrelationKey: "order_id", CompletionStrategy: "count", Count: 2,
	}}}
	_, _, err := BuildStepsFromSpec(specs, nil, "r", nil)
	if err == nil || !strings.Contains(err.Error(), "timeout_ms") {
		t.Fatalf("err = %v, want a refusal naming timeout_ms", err)
	}
}

// A count aggregate holds messages until the count is reached, then emits one message for the group,
// with its members in the body and in the aggregator facet.
func TestCountAggregateEmitsOneGroupWhenFilled(t *testing.T) {
	specs := []config.StepSpec{{Aggregate: &config.AggregateStepSpec{
		CorrelationKey: "order_id", CompletionStrategy: "count", Count: 2, TimeoutMs: 60000,
	}}}
	steps, names, err := BuildStepsFromSpec(specs, nil, "r", nil)
	if err != nil {
		t.Fatal(err)
	}
	e := engine.NewExecutorWithStepNames("agg", engine.NewChannel("in", 1), engine.NewChannel("out", 1), nil, steps, names)
	ctx := context.Background()

	first, err := e.ProcessMessageAll(ctx, orderMsg("O-1"))
	if err != nil || len(first) != 0 {
		t.Fatalf("first message: outputs=%d err=%v, want held", len(first), err)
	}
	second, err := e.ProcessMessageAll(ctx, orderMsg("O-1"))
	if err != nil {
		t.Fatalf("second message: %v", err)
	}
	if len(second) != 1 {
		t.Fatalf("second message produced %d outputs, want 1 group", len(second))
	}
	body, _ := second[0].Body.(map[string]interface{})
	if body["count"] != 2 || body["correlation_key"] != "O-1" {
		t.Errorf("group body = %v, want count 2 for key O-1", body)
	}
	if msgs, _ := body["messages"].([]interface{}); len(msgs) != 2 {
		t.Errorf("group holds %d messages, want 2", len(msgs))
	}
	f, ok := second[0].Metadata.AggregatorFacet.(*AggregatorFacet)
	if !ok || len(f.MemberIDs) != 2 {
		t.Errorf("aggregator facet = %+v, want 2 members", second[0].Metadata.AggregatorFacet)
	}
}

// An empty array is a valid input: zero outputs, no error. JSONata reports it as no value, so the
// step reads the source path to know it is an empty array rather than a missing field.
func TestSplitOfEmptyArrayGivesZeroOutputs(t *testing.T) {
	cases := map[string]struct {
		expr string
		body map[string]interface{}
	}{
		"plain path":      {`body.items`, map[string]interface{}{"items": []interface{}{}}},
		"nested path":     {`body.order.items`, map[string]interface{}{"order": map[string]interface{}{"items": []interface{}{}}}},
		"wrapped mapping": {`[body.items.{"sku": sku}]`, map[string]interface{}{"items": []interface{}{}}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			outs, err := runRoute(t, []config.StepSpec{{Split: &config.SplitStepSpec{Expr: tc.expr}}}, tc.body)
			if err != nil {
				t.Fatalf("empty array refused: %v", err)
			}
			if len(outs) != 0 {
				t.Errorf("empty array produced %d outputs, want 0", len(outs))
			}
		})
	}
}

// A missing field is not an empty array: it is a non-array, so the default refuses it, and
// on_non_array: skip gives zero outputs. This holds for the wrapped form too, which JSONata would
// otherwise answer with an empty array.
func TestSplitOfMissingFieldIsStillANonArray(t *testing.T) {
	for _, expr := range []string{`body.items`, `[body.items.{"sku": sku}]`} {
		t.Run(expr, func(t *testing.T) {
			specs := []config.StepSpec{{Split: &config.SplitStepSpec{Expr: expr}}}
			if _, err := runRoute(t, specs, map[string]interface{}{"other": 1}); err == nil {
				t.Fatal("missing field accepted by default")
			}
			skip := []config.StepSpec{{Split: &config.SplitStepSpec{Expr: expr, OnNonArray: "skip"}}}
			outs, err := runRoute(t, skip, map[string]interface{}{"other": 1})
			if err != nil || len(outs) != 0 {
				t.Errorf("skip: outputs=%d err=%v, want 0 and no error", len(outs), err)
			}
		})
	}
}
