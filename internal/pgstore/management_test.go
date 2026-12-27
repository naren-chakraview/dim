package pgstore

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/naren-chakraview/dim/internal/config"
)

func TestConnectionPutGetDisable(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	if err := s.PutConnection(ctx, "xero-prod", "rest", json.RawMessage(`{"url":"https://api.xero.com"}`)); err != nil {
		t.Fatal(err)
	}
	c, err := s.GetConnection(ctx, "xero-prod")
	if err != nil || c.Kind != "rest" || c.Disabled {
		t.Fatalf("get = %+v err=%v, want an enabled rest connection", c, err)
	}
	if err := s.DisableConnection(ctx, "xero-prod"); err != nil {
		t.Fatal(err)
	}
	if c, _ := s.GetConnection(ctx, "xero-prod"); !c.Disabled {
		t.Fatal("disabled connection reads as enabled")
	}
	if err := s.PutConnection(ctx, "xero-prod", "rest", json.RawMessage(`{}`)); err != nil {
		t.Fatal(err)
	}
	if c, _ := s.GetConnection(ctx, "xero-prod"); c.Disabled {
		t.Fatal("a put does not re-enable the connection")
	}
	if _, err := s.GetConnection(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing connection err = %v, want ErrNotFound", err)
	}
	if err := s.DisableConnection(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("disable missing err = %v, want ErrNotFound", err)
	}
}

func TestPutRouteVersionsAndReenables(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	spec := loadRoutes(t, "payments/order-payment.yaml")["order-payment"]

	r1, err := s.PutRoute(ctx, "order-payment", spec)
	if err != nil || r1.Version != 1 || r1.State != "active" {
		t.Fatalf("first put = %+v err=%v, want v1 active", r1, err)
	}
	if err := s.DisableRoute(ctx, "order-payment"); err != nil {
		t.Fatal(err)
	}
	if r, _ := s.GetRoute(ctx, "order-payment"); r.State != "disabled" {
		t.Fatalf("state after disable = %s", r.State)
	}
	r2, err := s.PutRoute(ctx, "order-payment", spec)
	if err != nil || r2.State != "active" || r2.Version != 1 {
		t.Fatalf("re-put = %+v err=%v, want v1 active with no new version", r2, err)
	}
	changed := spec
	changed.Retry = &config.RetryPolicy{MaxAttempts: 2}
	r3, err := s.PutRoute(ctx, "order-payment", changed)
	if err != nil || r3.Version != 2 || r3.State != "active" {
		t.Fatalf("changed put = %+v err=%v, want v2 active", r3, err)
	}
}

// Disabling is an operator's decision. A file load that still contains the route must not
// re-enable it.
func TestFileLoadDoesNotReenableDisabledRoute(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	routes := loadRoutes(t, "payments/order-payment.yaml")
	if err := s.RecordRoutes(ctx, routes); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableRoute(ctx, "order-payment"); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordRoutes(ctx, routes); err != nil {
		t.Fatal(err)
	}
	if state, _ := stateOf(t, s, "order-payment"); state != "disabled" {
		t.Fatalf("state after file load = %s, want disabled", state)
	}
}

func TestDisableMissingRouteIsNotFound(t *testing.T) {
	s := openStore(t)
	if err := s.DisableRoute(context.Background(), "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	if _, err := s.GetRoute(context.Background(), "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("get err = %v, want ErrNotFound", err)
	}
}

// Issue #244. A route stored by a dim whose hash left settings out: a write that takes such a setting away
// gives the definition whose old hash is the stored one. It must still be stored.
func TestARouteStoredUnderAnOldHashTakesAnyWrite(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	without := config.RouteSpec{From: "in", ErrorPath: &config.ErrorPathSpec{Target: "errors"},
		Steps: []config.StepSpec{{Filter: &config.FilterSpec{Expr: "true"}}}}
	const oldHash = "c6072d7b57b61b268af25a6a745a359999cf1c75f4195063c871dbb401c47dc5" // of both, before #244
	with := without
	with.Domain = "acme"
	if _, err := s.PutRoute(ctx, "old", with); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE routes SET version_hash = $1 WHERE name = 'old'`, oldHash); err != nil {
		t.Fatal(err)
	}
	if r, err := s.PutRoute(ctx, "old", without); err != nil || r.Version != 2 || r.Definition.Domain != "" {
		t.Fatalf("version %d, domain %q, err %v: the write was dropped", r.Version, r.Definition.Domain, err)
	}
	// One new version, not one per write.
	if r, err := s.PutRoute(ctx, "old", without); err != nil || r.Version != 2 {
		t.Fatalf("the same write again: version %d, err %v", r.Version, err)
	}
}
