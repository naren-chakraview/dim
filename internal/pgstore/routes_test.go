package pgstore

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/config"
	"gopkg.in/yaml.v3"
)

func loadRoutes(t *testing.T, file string) map[string]config.RouteSpec {
	t.Helper()
	cfg, err := config.LoadRouteConfig(filepath.Join("..", "..", "domains", file))
	if err != nil {
		t.Fatalf("load %s: %v", file, err)
	}
	return cfg.Routes
}

func versionOf(t *testing.T, s *Store, name string) (int, string) {
	t.Helper()
	var v int
	var h string
	if err := s.db.QueryRow(`SELECT version, version_hash FROM routes WHERE name = $1
		ORDER BY version DESC LIMIT 1`, name).Scan(&v, &h); err != nil {
		t.Fatalf("version of %s: %v", name, err)
	}
	return v, h
}

func stateOf(t *testing.T, s *Store, name string) (string, int) {
	t.Helper()
	var state string
	var cur int
	if err := s.db.QueryRow(`SELECT state, current_version FROM route_status WHERE route_name = $1`,
		name).Scan(&state, &cur); err != nil {
		t.Fatalf("status of %s: %v", name, err)
	}
	return state, cur
}

func openStore(t *testing.T) *Store {
	t.Helper()
	db := liveDB(t)
	if err := Migrate(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	return &Store{db: db}
}

// The first recording creates version 1 and marks the route active. Recording the same
// definition again creates nothing. A changed definition creates version 2.
func TestRecordRoutesVersionsOnlyChanges(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	routes := loadRoutes(t, "payments/order-payment.yaml")

	if err := s.RecordRoutes(ctx, routes); err != nil {
		t.Fatalf("record: %v", err)
	}
	v1, h1 := versionOf(t, s, "order-payment")
	if v1 != 1 {
		t.Fatalf("first version = %d, want 1", v1)
	}
	if state, cur := stateOf(t, s, "order-payment"); state != "active" || cur != 1 {
		t.Fatalf("status = %s v%d, want active v1", state, cur)
	}

	if err := s.RecordRoutes(ctx, routes); err != nil {
		t.Fatalf("record again: %v", err)
	}
	if v, h := versionOf(t, s, "order-payment"); v != 1 || h != h1 {
		t.Fatalf("unchanged route: version %d hash %s, want version 1 hash %s", v, h, h1)
	}

	changed := loadRoutes(t, "payments/order-payment.yaml")
	r := changed["order-payment"]
	r.Retry = &config.RetryPolicy{MaxAttempts: 7}
	changed["order-payment"] = r
	if err := s.RecordRoutes(ctx, changed); err != nil {
		t.Fatalf("record changed: %v", err)
	}
	v2, h2 := versionOf(t, s, "order-payment")
	if v2 != 2 || h2 == h1 {
		t.Fatalf("changed route: version %d hash same=%v, want version 2 with a new hash", v2, h2 == h1)
	}
	if state, cur := stateOf(t, s, "order-payment"); state != "active" || cur != 2 {
		t.Fatalf("status = %s v%d, want active v2", state, cur)
	}
}

// A route that changes and then changes back gets a new version, not a reused one.
func TestRevertedRouteGetsNewVersion(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	original := loadRoutes(t, "payments/order-payment.yaml")

	variant := loadRoutes(t, "payments/order-payment.yaml")
	r := variant["order-payment"]
	r.Retry = &config.RetryPolicy{MaxAttempts: 7}
	variant["order-payment"] = r

	for _, step := range []map[string]config.RouteSpec{original, variant, original} {
		if err := s.RecordRoutes(ctx, step); err != nil {
			t.Fatalf("record: %v", err)
		}
	}
	if v, _ := versionOf(t, s, "order-payment"); v != 3 {
		t.Fatalf("after A→B→A the version is %d, want 3", v)
	}
}

// A route dropped from the file is marked stopped; its history stays.
func TestRouteRemovedFromFileIsStopped(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	both := loadRoutes(t, "payments/order-payment.yaml")
	extra := loadRoutes(t, "inventory/stock-update.yaml")
	for k, v := range extra {
		both[k] = v
	}
	if err := s.RecordRoutes(ctx, both); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordRoutes(ctx, loadRoutes(t, "payments/order-payment.yaml")); err != nil {
		t.Fatal(err)
	}
	if state, _ := stateOf(t, s, "stock-update"); state != "stopped" {
		t.Fatalf("dropped route state = %s, want stopped", state)
	}
	if v, _ := versionOf(t, s, "stock-update"); v != 1 {
		t.Fatalf("dropped route lost its history: version %d", v)
	}
	if state, _ := stateOf(t, s, "order-payment"); state != "active" {
		t.Fatalf("kept route state = %s, want active", state)
	}
}

// The export is an audit copy. Loaded back, it must produce the same version hash the database
// recorded, for every route the repo ships. This is the proof that the YAML export is faithful.
func TestExportReloadsToRecordedVersionHash(t *testing.T) {
	files := []string{
		"payments/order-payment.yaml",
		"fraud/transaction-screening.yaml",
		"inventory/stock-update.yaml",
		"notifications/email-notification.yaml",
		"test-scaffold-contract/test-scaffold-contract-route.yaml",
		"test-scaffold-passthrough/test-scaffold-passthrough-route.yaml",
		"test-scaffold-transform/test-scaffold-transform-route.yaml",
	}
	s := openStore(t)
	ctx := context.Background()
	for _, f := range files {
		routes := loadRoutes(t, f)
		if err := s.RecordRoutes(ctx, routes); err != nil {
			t.Fatalf("%s: record: %v", f, err)
		}
		for name := range routes {
			out, err := s.ExportRoute(ctx, name)
			if err != nil {
				t.Fatalf("%s: export %s: %v", f, name, err)
			}
			var back map[string]config.RouteSpec
			if err := yaml.Unmarshal(out, &back); err != nil {
				t.Fatalf("%s: export of %s is not YAML: %v", f, name, err)
			}
			rv, err := config.ComputeRouteVersion(ptr(back[name]))
			if err != nil {
				t.Fatal(err)
			}
			_, recorded := versionOf(t, s, name)
			if rv.Hash != recorded {
				t.Errorf("%s: export of %s reloads to hash %s, recorded %s\n%s", f, name, rv.Hash, recorded, out)
			}
			if !strings.Contains(string(out), "audit copy") {
				t.Errorf("%s: export of %s carries no audit header", f, name)
			}
		}
	}
}

func ptr(r config.RouteSpec) *config.RouteSpec { return &r }

func TestExportUnknownRouteIsAnError(t *testing.T) {
	s := openStore(t)
	if _, err := s.ExportRoute(context.Background(), "no-such-route"); err == nil {
		t.Fatal("export of an unrecorded route succeeded")
	}
}

// A reload applies one route. Recording it must not stop the others.
func TestRecordRouteLeavesOtherRoutesActive(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	both := loadRoutes(t, "payments/order-payment.yaml")
	for k, v := range loadRoutes(t, "inventory/stock-update.yaml") {
		both[k] = v
	}
	if err := s.RecordRoutes(ctx, both); err != nil {
		t.Fatal(err)
	}
	spec := both["order-payment"]
	spec.Retry = &config.RetryPolicy{MaxAttempts: 9}
	if err := s.RecordRoute(ctx, "order-payment", spec); err != nil {
		t.Fatalf("record route: %v", err)
	}
	if v, _ := versionOf(t, s, "order-payment"); v != 2 {
		t.Fatalf("reloaded route version = %d, want 2", v)
	}
	if state, _ := stateOf(t, s, "stock-update"); state != "active" {
		t.Fatalf("untouched route state = %s, want active", state)
	}
}
