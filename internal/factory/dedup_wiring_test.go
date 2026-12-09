package factory

import (
	"context"
	"sync"
	"testing"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
)

// countingDedup is a cluster dedup store that records each key it is asked about.
type countingDedup struct {
	mu   sync.Mutex
	seen map[string]bool
	keys []string
}

func (d *countingDedup) Check(_ context.Context, key string) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.keys = append(d.keys, key)
	if d.seen[key] {
		return true, nil
	}
	d.seen[key] = true
	return false, nil
}

func (d *countingDedup) Delete(context.Context, string) error { return nil }
func (d *countingDedup) Stop(context.Context) error           { return nil }

// A route's idempotent step uses the cluster dedup store the build was given. Without it, a
// duplicate across instances is processed twice (#209).
func TestRouteStepsUseTheDedupStoreFromContext(t *testing.T) {
	store := &countingDedup{seen: map[string]bool{}}
	ctx := WithDedupStore(context.Background(), store)
	spec := config.RouteSpec{Steps: []config.StepSpec{{Idempotent: &config.IdempotentSpec{KeyExpr: "body.order_id"}}}}

	built, _, err := buildRouteSteps(ctx, "orders", spec, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(built) != 1 {
		t.Fatalf("steps = %d, want 1", len(built))
	}
	first, err := built[0].Execute(ctx, engine.NewMessage(map[string]interface{}{"order_id": "x1"}, "", ""))
	if err != nil || first == nil {
		t.Fatalf("first delivery: msg=%v err=%v, want it kept", first, err)
	}
	second, err := built[0].Execute(ctx, engine.NewMessage(map[string]interface{}{"order_id": "x1"}, "", ""))
	if err != nil {
		t.Fatal(err)
	}
	if second != nil {
		t.Fatal("duplicate was processed: the step did not consult the cluster dedup store")
	}
	if len(store.keys) != 2 {
		t.Fatalf("store consulted %d times, want 2", len(store.keys))
	}
}
