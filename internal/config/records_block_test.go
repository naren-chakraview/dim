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

// A window too long to work out would give an expiry in the past, and keep nothing.
func TestRecordsWindowHasALimit(t *testing.T) {
	cfg, name := firstRoute(t)
	route := cfg.Routes[name]
	for days, ok := range map[int]bool{106751: true, 106752: false, 200000: false} {
		route.Records = &RecordsSpec{RetentionDays: days}
		cfg.Routes[name] = route
		if err := validateRouteConfig(cfg); (err == nil) != ok {
			t.Errorf("retention_days %d: err = %v, want accepted %v", days, err, ok)
		}
	}
}

// What a route keeps, and how it checks it, is part of its version. Otherwise a change to that alone would
// be taken for no change, and never applied.
func TestVersionCoversWhatIsKeptAndHowItIsChecked(t *testing.T) {
	base := func() RouteSpec {
		return RouteSpec{From: "in",
			Contracts: []ContractSpec{{ID: "bill.v1", Version: "1.0.0", Schema: map[string]interface{}{"type": "object"}}},
			Steps:     []StepSpec{{Translate: &TranslateSpec{Expr: "body"}}, {Contract: &ContractStepSpec{ID: "bill.v1"}}}}
	}
	version := func(s RouteSpec) string {
		v, err := ComputeRouteVersion(&s)
		if err != nil {
			t.Fatal(err)
		}
		return v.Hash
	}
	seen := map[string]string{version(base()): "the route as it was"}
	for name, change := range map[string]func(*RouteSpec){
		"retention_policy":      func(s *RouteSpec) { s.RetentionPolicy = "pci" },
		"retention_policy_expr": func(s *RouteSpec) { s.RetentionPolicyExpr = "pci" },
		"subject_id_expr":       func(s *RouteSpec) { s.SubjectIDExpr = "pci" },
		"contract strict":       func(s *RouteSpec) { s.Contracts[0].Strict = true },
		"contract version":      func(s *RouteSpec) { s.Contracts[0].Version = "2.0.0" },
		"contract id":           func(s *RouteSpec) { s.Contracts[0].ID = "bill.v2" },
		"contract schema":       func(s *RouteSpec) { s.Contracts[0].Schema = map[string]interface{}{"type": "array"} },
		"contract registry":     func(s *RouteSpec) { s.Contracts[0].Registry = &RegistryRefSpec{Subject: "bill"} },
		"no contracts":          func(s *RouteSpec) { s.Contracts = nil },
		"contract step":         func(s *RouteSpec) { s.Steps[1].Contract.ID = "other" },
		"order of the steps":    func(s *RouteSpec) { s.Steps[0], s.Steps[1] = s.Steps[1], s.Steps[0] },
	} {
		s := base()
		change(&s)
		v := version(s)
		if other, dup := seen[v]; dup {
			t.Errorf("%s: same version as %s", name, other)
		}
		seen[v] = name
	}
	// Building a route resolves its contracts in place. That is not a change to the route.
	s := base()
	before := version(s)
	if err := NewContractStore().LoadContracts("r", s.Contracts); err != nil {
		t.Fatal(err)
	}
	if s.Contracts[0].ContractVersion == "" || version(s) != before {
		t.Error("building the route changed its version")
	}
}
