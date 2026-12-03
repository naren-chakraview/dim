package factory

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/secrets"
)

func restSpec(t *testing.T, extra map[string]interface{}) config.SourceSpec {
	t.Helper()
	base := map[string]interface{}{
		"records": "data", "id_field": "id", "modified_field": "updated_at",
		"modified_param": "updated_since", "start_from": "2026-01-01T00:00:00Z",
		"checkpoint": filepath.Join(t.TempDir(), "cp.db"),
	}
	for k, v := range extra {
		base[k] = v
	}
	return config.SourceSpec{Type: "rest", URL: "https://api.example.invalid/invoices", Extra: base,
		Auth: map[string]interface{}{"bearer": "${SECRET:xero-token}"}}
}

// The bearer token is a secret reference in the route's domain. A missing secret fails the
// build (fail closed), and a registered one builds.
func TestRESTSourceBearerIsASecretReference(t *testing.T) {
	spec := restSpec(t, nil)
	out := engine.NewChannel("out", 1)

	if _, err := buildSourceAdapter(t.Context(), "xero", spec, out, "billing", secrets.NewResolver(secrets.NewInMemoryStore())); err == nil {
		t.Fatal("a source with an unregistered secret reference was built")
	}

	store := secrets.NewInMemoryStore()
	if err := store.Register(secrets.SecretEntry{Name: "xero-token", Value: "tok", Domain: "billing"}); err != nil {
		t.Fatal(err)
	}
	src, err := buildSourceAdapter(t.Context(), "xero", spec, out, "billing", secrets.NewResolver(store))
	if err != nil {
		t.Fatalf("build with registered secret: %v", err)
	}
	_ = src.Stop()
}

// A REST source with no start_from, or with "now", is refused at load: dimd validate
// reports it, and the daemon never starts it.
func TestValidateSourceTypesRejectsUnsafeRESTSource(t *testing.T) {
	cases := map[string]struct {
		drop  string
		set   map[string]interface{}
		wantS string
	}{
		"no start_from": {drop: "start_from", wantS: "start_from is required"},
		"now":           {set: map[string]interface{}{"start_from": "now"}, wantS: "not allowed"},
		"no checkpoint": {drop: "checkpoint", wantS: "checkpoint is required"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			extra := map[string]interface{}{}
			spec := restSpec(t, extra)
			if tc.drop != "" {
				delete(spec.Extra, tc.drop)
			}
			for k, v := range tc.set {
				spec.Extra[k] = v
			}
			cfg := &config.RouteConfig{Sources: map[string]config.SourceSpec{"xero": spec}}
			err := ValidateSourceTypes(cfg)
			if err == nil || !strings.Contains(err.Error(), tc.wantS) {
				t.Fatalf("err = %v, want it to contain %q", err, tc.wantS)
			}
		})
	}
	ok := &config.RouteConfig{Sources: map[string]config.SourceSpec{"xero": restSpec(t, map[string]interface{}{
		"pagination": map[string]interface{}{"mode": "cursor", "next_field": "meta.next_cursor"},
	})}}
	if err := ValidateSourceTypes(ok); err != nil {
		t.Errorf("a valid REST source was rejected: %v", err)
	}
}
