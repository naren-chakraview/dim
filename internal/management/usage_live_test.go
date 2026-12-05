package management

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"testing"

	"github.com/naren-chakraview/dim/internal/functions"
	"github.com/naren-chakraview/dim/internal/registry"
	"github.com/naren-chakraview/dim/schemas"
)

// The usage counters a harness collects: per module version, counts only, and readable only by a
// credential holding functions:read.
func TestFunctionUsageIsReadableOnlyWithTheRoleAndCountsCalls(t *testing.T) {
	svc, st := liveService(t)
	ctx := context.Background()
	const name = "mg-usage-total"
	db := cleanupDB(t)
	t.Cleanup(func() {
		db.Exec(`DELETE FROM function_usage WHERE name = $1`, name)
		db.Exec(`DELETE FROM function_pins WHERE name = $1`, name)
		db.Exec(`DELETE FROM function_versions WHERE name = $1`, name)
		db.Exec(`DELETE FROM functions WHERE name = $1`, name)
		db.Exec(`DELETE FROM function_modules WHERE hash NOT IN (SELECT module_hash FROM function_versions)`)
	})

	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	trust, err := functions.ParseTrust("ed25519:" + base64.StdEncoding.EncodeToString(pub))
	if err != nil {
		t.Fatal(err)
	}
	manifest := `{"name":"mg-usage-total","version":"1.0.0","description":"Usage fixture",` +
		`"input":"invoice.v1","output":"invoice.v1","side_effects":"pure","risk_class":"low","scope":"shared",` +
		`"origin":{"kind":"author"}}`
	b, err := functions.Sign(priv, []byte(manifest), []byte("usage-module"), schemas.CanonicalIDs())
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(b)
	admitted, err := registry.Install(ctx, st, raw, trust)
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	for _, ok := range []bool{true, true, false} {
		if err := st.RecordCall(ctx, name, admitted.ModuleHash, ok, 0); err != nil {
			t.Fatal(err)
		}
	}

	// Without the role: refused, and nothing is read.
	if _, err := svc.FunctionUsage(ctx, name); !errors.As(err, new(*DeniedError)) {
		t.Fatalf("ungranted read: err = %v, want a DeniedError", err)
	}

	granted := svc.WithRoles([]string{FunctionsReadRole})
	rows, err := granted.FunctionUsage(ctx, name)
	if err != nil {
		t.Fatalf("granted read: %v", err)
	}
	if len(rows) != 1 || rows[0].ModuleHash != admitted.ModuleHash || rows[0].Calls != 3 || rows[0].Successes != 2 {
		t.Fatalf("usage = %+v, want one version with 3 calls and 2 successes", rows)
	}

	// The tool is listed with the same name and gated the same way.
	found := false
	for _, tl := range tools {
		if tl.Name == "function_usage" {
			found = true
		}
	}
	if !found {
		t.Fatal("function_usage is not a served tool")
	}
}
