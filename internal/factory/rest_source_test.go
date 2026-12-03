package factory

import (
	"context"
	"strings"
	"sync"
	"testing"

	restsrc "github.com/naren-chakraview/dim/internal/adapters/rest"
	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/secrets"
)

// fakeState is an in-memory rest.State for factory tests. Behaviour is covered in the rest and
// pgstore packages.
type fakeState struct {
	mu   sync.Mutex
	cur  string
	have bool
	seen map[string]string
}

func (f *fakeState) Cursor(context.Context) (string, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.cur, f.have, nil
}
func (f *fakeState) SetCursor(_ context.Context, c string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cur, f.have = c, true
	return nil
}
func (f *fakeState) AlreadyEmitted(_ context.Context, id, modified string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	m, ok := f.seen[id]
	return ok && m == modified, nil
}
func (f *fakeState) MarkEmitted(_ context.Context, id, modified string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.seen == nil {
		f.seen = map[string]string{}
	}
	f.seen[id] = modified
	return nil
}

// stateCtx gives the build a state provider, as the daemon does.
func stateCtx(t *testing.T) context.Context {
	t.Helper()
	return WithState(t.Context(), func(string) restsrc.State { return &fakeState{} })
}

func restSpec(t *testing.T, extra map[string]interface{}) config.SourceSpec {
	t.Helper()
	base := map[string]interface{}{
		"records": "data", "id_field": "id", "modified_field": "updated_at",
		"modified_param": "updated_since", "start_from": "2026-01-01T00:00:00Z",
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

	if _, err := buildSourceAdapter(stateCtx(t), "xero", spec, out, "billing", secrets.NewResolver(secrets.NewInMemoryStore())); err == nil {
		t.Fatal("a source with an unregistered secret reference was built")
	}

	store := secrets.NewInMemoryStore()
	if err := store.Register(secrets.SecretEntry{Name: "xero-token", Value: "tok", Domain: "billing"}); err != nil {
		t.Fatal(err)
	}
	src, err := buildSourceAdapter(stateCtx(t), "xero", spec, out, "billing", secrets.NewResolver(store))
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
		"no start_from":   {drop: "start_from", wantS: "start_from is required"},
		"now":             {set: map[string]interface{}{"start_from": "now"}, wantS: "not allowed"},
		"checkpoint file": {set: map[string]interface{}{"checkpoint": "/var/lib/dim/cp.db"}, wantS: "no longer configurable"},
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

// Without the instance database there is no state to give the source, so the build fails and
// names the setting: a pull source never runs with its cursor on local disk.
func TestRESTSourceNeedsTheInstanceDatabase(t *testing.T) {
	spec := restSpec(t, nil)
	out := engine.NewChannel("out", 1)
	store := secrets.NewInMemoryStore()
	if err := store.Register(secrets.SecretEntry{Name: "xero-token", Value: "tok", Domain: "billing"}); err != nil {
		t.Fatal(err)
	}
	_, err := buildSourceAdapter(t.Context(), "xero", spec, out, "billing", secrets.NewResolver(store))
	if err == nil || !strings.Contains(err.Error(), "DIM_DATABASE_URL") {
		t.Fatalf("err = %v, want it to name DIM_DATABASE_URL", err)
	}
}
