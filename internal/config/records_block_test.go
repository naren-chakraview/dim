package config

import (
	"strings"
	"testing"
)

// firstRoute loads a real fixture and returns its config and one route's name.
func firstRoute(t *testing.T) (*RouteConfig, string) {
	t.Helper()
	cfg, err := LoadRouteConfig("../../examples/footprint/five-routes.yaml")
	if err != nil {
		t.Fatalf("load fixture: %v", err)
	}
	for name := range cfg.Routes {
		return cfg, name
	}
	t.Fatal("fixture has no routes")
	return nil, ""
}

// A records block without a retention window is refused: the window has no default, because the
// route owner decides how long payloads are kept.
func TestRecordsBlockRequiresRetentionDays(t *testing.T) {
	cfg, name := firstRoute(t)
	route := cfg.Routes[name]
	route.Records = &RecordsSpec{RetentionDays: 0}
	cfg.Routes[name] = route

	err := validateRouteConfig(cfg)
	if err == nil || !strings.Contains(err.Error(), "retention_days") {
		t.Fatalf("validate with retention_days 0: err = %v, want a retention_days error", err)
	}
}

// A positive retention window is accepted.
func TestRecordsBlockAcceptsAWindow(t *testing.T) {
	cfg, name := firstRoute(t)
	route := cfg.Routes[name]
	route.Records = &RecordsSpec{RetentionDays: 30}
	cfg.Routes[name] = route

	if err := validateRouteConfig(cfg); err != nil {
		t.Fatalf("validate with retention_days 30: %v", err)
	}
}

// Changing the retention window changes the route version: a changed window is a changed
// definition, and it must be recorded as one.
func TestRecordsRetentionChangesTheRouteVersion(t *testing.T) {
	cfg, name := firstRoute(t)
	route := cfg.Routes[name]
	route.Records = &RecordsSpec{RetentionDays: 30}
	v30, err := ComputeRouteVersion(&route)
	if err != nil {
		t.Fatal(err)
	}
	route.Records = &RecordsSpec{RetentionDays: 90}
	v90, err := ComputeRouteVersion(&route)
	if err != nil {
		t.Fatal(err)
	}
	if v30.String() == v90.String() {
		t.Fatal("route version did not change when retention_days changed")
	}
}
