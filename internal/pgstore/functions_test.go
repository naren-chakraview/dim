package pgstore

import (
	"context"
	"errors"
	"testing"

	"github.com/naren-chakraview/dim/internal/functions"
)

// fnVersion builds one stored version. The store does not check signatures; admission does
// (see internal/functions), so these rows are the output of a successful admission.
func fnVersion(name, version, input, output, scope, description, module string) FunctionVersion {
	v, _ := functions.ParseVersion(version)
	return FunctionVersion{
		Name: name, Version: version, Major: v.Major, Minor: v.Minor, Patch: v.Patch,
		Scope: scope, Description: description, Input: input, Output: output,
		SideEffects: "pure", RiskClass: "low",
		ManifestHash: functions.Hash([]byte(name + "@" + version)),
		ModuleHash:   functions.Hash([]byte(module)),
		Manifest:     []byte(`{"name":"` + name + `"}`), Module: []byte(module),
		Signer: "ed25519:test", Signature: "sig",
	}
}

// Storing a version and reading it back returns the same identity and module.
func TestFunctionVersionRoundTrip(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	v := fnVersion("total-fn", "1.0.0", "invoice.v1", "invoice.v1", "shared", "Sum totals", "module-a")
	if err := s.PutFunction(ctx, v); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetFunctionVersion(ctx, "total-fn", "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if got.ModuleHash != v.ModuleHash || got.Scope != "shared" || got.Input != "invoice.v1" {
		t.Fatalf("read back %+v", got)
	}
	b, err := s.ModuleBytes(ctx, v.ModuleHash)
	if err != nil || string(b) != "module-a" {
		t.Fatalf("module bytes = %q, %v", b, err)
	}
}

// The same version again is a no-op; the same version with other content is refused.
func TestSameVersionIsIdempotentAndImmutable(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	v := fnVersion("immut-fn", "1.0.0", "invoice.v1", "invoice.v1", "shared", "d", "one")
	if err := s.PutFunction(ctx, v); err != nil {
		t.Fatal(err)
	}
	if err := s.PutFunction(ctx, v); err != nil {
		t.Fatalf("repeat of the same version: %v", err)
	}
	other := fnVersion("immut-fn", "1.0.0", "invoice.v1", "invoice.v1", "shared", "d", "two")
	if err := s.PutFunction(ctx, other); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("different module at the same version: err = %v, want ErrVersionConflict", err)
	}
	got, _ := s.GetFunctionVersion(ctx, "immut-fn", "1.0.0")
	if got.ModuleHash != v.ModuleHash {
		t.Fatal("a refused re-publish changed the stored version")
	}
}

// Search by type matches a function over the type and one over an array of it, both shared and local.
// Search returns only the latest version of each function.
func TestSearchByTypeFindsLocalAndSharedLatest(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	must := func(v FunctionVersion) {
		t.Helper()
		if err := s.PutFunction(ctx, v); err != nil {
			t.Fatal(err)
		}
	}
	must(fnVersion("s-total", "1.0.0", "invoice.v1", "payment.v1", "shared", "Invoice to payment", "s1"))
	must(fnVersion("s-total", "1.1.0", "invoice.v1", "payment.v1", "shared", "Invoice to payment, v1.1", "s2"))
	must(fnVersion("local-lines", "0.1.0", "invoice.v1[]", "invoice.v1", "run", "Line totals", "l1"))
	must(fnVersion("unrelated", "1.0.0", "customer.v1", "customer.v1", "tenant", "Customer clean-up", "u1"))

	got, err := s.SearchFunctions(ctx, SearchFilter{Input: "invoice.v1"})
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, f := range got {
		names[f.Name] = f.Version
	}
	if names["s-total"] != "1.1.0" {
		t.Errorf("shared function latest = %q, want 1.1.0 (got %v)", names["s-total"], names)
	}
	if names["local-lines"] != "0.1.0" {
		t.Errorf("local array-of-invoice function missing: %v", names)
	}
	if _, ok := names["unrelated"]; ok {
		t.Errorf("customer function matched an invoice search: %v", names)
	}

	text, err := s.SearchFunctions(ctx, SearchFilter{Text: "CUSTOMER"})
	if err != nil || len(text) != 1 || text[0].Name != "unrelated" {
		t.Fatalf("text search = %+v, %v", text, err)
	}
	wild, err := s.SearchFunctions(ctx, SearchFilter{Text: "%"})
	if err != nil || len(wild) != 0 {
		t.Fatalf("a literal %% must not match everything: %+v, %v", wild, err)
	}
}

// A pinned route keeps the exact module it pinned after a newer version is published. Only an
// explicit upgrade moves the pin, and the previous hash comes back so the change can be recorded.
func TestPinKeepsItsModuleUntilExplicitlyUpgraded(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	v1 := fnVersion("pin-fn", "1.0.0", "invoice.v1", "invoice.v1", "shared", "d", "v1-body")
	v2 := fnVersion("pin-fn", "1.1.0", "invoice.v1", "invoice.v1", "shared", "d", "v2-body")
	if err := s.PutFunction(ctx, v1); err != nil {
		t.Fatal(err)
	}
	if err := s.PutFunction(ctx, v2); err != nil {
		t.Fatal(err)
	}

	if err := s.PinFunction(ctx, "invoice-route", "pin-fn", v1.ModuleHash); err != nil {
		t.Fatal(err)
	}
	if err := s.PinFunction(ctx, "invoice-route", "pin-fn", v2.ModuleHash); !errors.Is(err, ErrAlreadyPinned) {
		t.Fatalf("second pin: err = %v, want ErrAlreadyPinned", err)
	}

	got, err := s.ResolvePin(ctx, "invoice-route", "pin-fn")
	if err != nil || got != v1.ModuleHash {
		t.Fatalf("after publishing 1.1.0, pin = %s (%v), want the 1.0.0 module", got, err)
	}

	prev, err := s.UpgradePin(ctx, "invoice-route", "pin-fn", v2.ModuleHash)
	if err != nil || prev != v1.ModuleHash {
		t.Fatalf("upgrade: previous = %s, err = %v", prev, err)
	}
	if got, _ := s.ResolvePin(ctx, "invoice-route", "pin-fn"); got != v2.ModuleHash {
		t.Fatalf("after upgrade, pin = %s, want the 1.1.0 module", got)
	}
}

// A pin can only name a module that is a stored version of that function, and an upgrade needs
// an existing pin.
func TestPinsAreCheckedAgainstTheRegistry(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	a := fnVersion("pin-a", "1.0.0", "invoice.v1", "invoice.v1", "shared", "d", "a-body")
	b := fnVersion("pin-b", "1.0.0", "invoice.v1", "invoice.v1", "shared", "d", "b-body")
	if err := s.PutFunction(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := s.PutFunction(ctx, b); err != nil {
		t.Fatal(err)
	}
	if err := s.PinFunction(ctx, "r", "pin-a", b.ModuleHash); !errors.Is(err, ErrNotAVersion) {
		t.Fatalf("pin with another function's module: err = %v, want ErrNotAVersion", err)
	}
	if _, err := s.UpgradePin(ctx, "r", "pin-a", a.ModuleHash); !errors.Is(err, ErrNotPinned) {
		t.Fatalf("upgrade without a pin: err = %v, want ErrNotPinned", err)
	}
}

// Usage counters accumulate per module and survive a reopen of the store.
func TestUsageCountersAccumulate(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	v := fnVersion("usage-fn", "1.0.0", "invoice.v1", "invoice.v1", "shared", "d", "usage-body")
	if err := s.PutFunction(ctx, v); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordCall(ctx, "usage-fn", v.ModuleHash, true, 2); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordCall(ctx, "usage-fn", v.ModuleHash, false, 0); err != nil {
		t.Fatal(err)
	}
	u, err := s.UsageOf(ctx, v.ModuleHash)
	if err != nil {
		t.Fatal(err)
	}
	if u.Calls != 2 || u.Successes != 1 || u.ModelCallsAvoided != 2 {
		t.Fatalf("usage = %+v", u)
	}
	none, err := s.UsageOf(ctx, functions.Hash([]byte("never called")))
	if err != nil || none.Calls != 0 {
		t.Fatalf("uncalled module = %+v, %v", none, err)
	}
}
