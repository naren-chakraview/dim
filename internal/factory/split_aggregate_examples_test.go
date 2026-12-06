package factory

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/steps"
)

// exampleSteps loads a shipped example, checks it the way the daemon does, and builds one route's steps.
func exampleSteps(t *testing.T, file, route string) []engine.Step {
	t.Helper()
	cfg, err := config.LoadRouteConfig(filepath.Join("..", "..", "examples", file))
	if err != nil {
		t.Fatalf("load %s: %v", file, err)
	}
	if err := ValidateRouteConfig(cfg); err != nil {
		t.Fatalf("validate %s: %v", file, err)
	}
	spec, ok := cfg.Routes[route]
	if !ok {
		t.Fatalf("%s has no route %q", file, route)
	}
	built, _, err := steps.BuildStepsFromSpec(spec.Steps, nil, route, nil)
	if err != nil {
		t.Fatalf("build %s/%s: %v", file, route, err)
	}
	return built
}

// The shipped split example turns one order into one message per line item, in order, each keeping its
// order's id and computing its line total.
func TestSplitExampleEmitsEachLineItemWithItsOrder(t *testing.T) {
	built := exampleSteps(t, "splitter-example.yaml", "split-orders")
	e := engine.NewExecutor("split-example", engine.NewChannel("in", 1), engine.NewChannel("out", 1), built)

	order := engine.NewMessage(map[string]interface{}{
		"order_id": "ORD-001",
		"customer": "Alice",
		"line_items": []interface{}{
			map[string]interface{}{"sku": "PROD-A", "qty": 2, "price": 100},
			map[string]interface{}{"sku": "PROD-B", "qty": 1, "price": 50},
			map[string]interface{}{"sku": "PROD-C", "qty": 3, "price": 75},
		},
	}, "split-orders", "v1")

	outs, err := e.ProcessMessageAll(context.Background(), order)
	if err != nil {
		t.Fatalf("ProcessMessageAll: %v", err)
	}
	if len(outs) != 3 {
		t.Fatalf("got %d messages, want 3 (one per line item)", len(outs))
	}
	wantSKU := []string{"PROD-A", "PROD-B", "PROD-C"}
	wantTotal := []float64{200, 50, 225}
	for i, o := range outs {
		b, _ := o.Body.(map[string]interface{})
		if b["order_id"] != "ORD-001" || b["customer"] != "Alice" {
			t.Errorf("line %d lost its order: %v", i, b)
		}
		if b["sku"] != wantSKU[i] {
			t.Errorf("line %d sku = %v, want %s: order changed", i, b["sku"], wantSKU[i])
		}
		if total, _ := b["line_total"].(float64); total != wantTotal[i] {
			t.Errorf("line %d line_total = %v, want %v", i, b["line_total"], wantTotal[i])
		}
	}
}

// The shipped aggregate example emits one order after ten line items share an order_id, with all ten
// members and their total quantity.
func TestAggregateExampleEmitsOneOrderAfterTenLineItems(t *testing.T) {
	built := exampleSteps(t, "aggregator-example.yaml", "aggregate-by-count")
	e := engine.NewExecutor("aggregate-example", engine.NewChannel("in", 1), engine.NewChannel("out", 1), built)
	ctx := context.Background()

	for i := 1; i <= 9; i++ {
		msg := engine.NewMessage(map[string]interface{}{"order_id": "ORD-001", "sku": "SKU", "qty": i}, "aggregate-by-count", "v1")
		outs, err := e.ProcessMessageAll(ctx, msg)
		if err != nil || len(outs) != 0 {
			t.Fatalf("line %d: outputs=%d err=%v, want held", i, len(outs), err)
		}
	}
	last := engine.NewMessage(map[string]interface{}{"order_id": "ORD-001", "sku": "SKU", "qty": 10}, "aggregate-by-count", "v1")
	outs, err := e.ProcessMessageAll(ctx, last)
	if err != nil {
		t.Fatalf("tenth line: %v", err)
	}
	if len(outs) != 1 {
		t.Fatalf("tenth line produced %d messages, want 1 order", len(outs))
	}
	b, _ := outs[0].Body.(map[string]interface{})
	if b["order_id"] != "ORD-001" {
		t.Errorf("order_id = %v, want ORD-001", b["order_id"])
	}
	if lines, _ := b["line_items"].([]interface{}); len(lines) != 10 {
		t.Errorf("line_items holds %d, want 10", len(lines))
	}
	if q, _ := b["total_qty"].(float64); q != 55 {
		t.Errorf("total_qty = %v, want 55 (1+...+10)", b["total_qty"])
	}
	if b["completion"] != "count_reached" {
		t.Errorf("completion = %v, want count_reached", b["completion"])
	}
}
