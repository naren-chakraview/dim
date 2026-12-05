package daemon

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"os"
	"strings"
	"testing"

	_ "github.com/lib/pq"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/functions"
	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/naren-chakraview/dim/internal/registry"
	"github.com/naren-chakraview/dim/schemas"
)

const pinTestManifest = `{"name":"pin-total","version":"1.0.0","description":"Pin test function",` +
	`"input":"invoice.v1","output":"invoice.v1","side_effects":"pure","risk_class":"low","scope":"shared",` +
	`"origin":{"kind":"author"}}`

// A pin move changes a route's pin signature, which is what makes the poll rebuild the route (R6).
// A route with no function steps has the empty signature, and nil store has no pins at all.
func TestPinSignatureChangesWhenThePinMoves(t *testing.T) {
	dsn := os.Getenv("DIM_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("DIM_TEST_DATABASE_URL not set: live pin test skipped")
	}
	ctx := context.Background()
	st, err := pgstore.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DELETE FROM function_pins WHERE name LIKE 'pin-%'`)
		db.Exec(`DELETE FROM function_versions WHERE name LIKE 'pin-%'`)
		db.Exec(`DELETE FROM functions WHERE name LIKE 'pin-%'`)
		db.Exec(`DELETE FROM function_modules WHERE hash NOT IN (SELECT module_hash FROM function_versions)`)
		db.Close()
	})

	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	pub := priv.Public().(ed25519.PublicKey)
	trust, err := functions.ParseTrust("ed25519:" + base64.StdEncoding.EncodeToString(pub))
	if err != nil {
		t.Fatal(err)
	}
	install := func(manifest, module string) string {
		t.Helper()
		b, err := functions.Sign(priv, []byte(manifest), []byte(module), schemas.CanonicalIDs())
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(b)
		a, err := registry.Install(ctx, st, raw, trust)
		if err != nil {
			t.Fatalf("install: %v", err)
		}
		return a.ModuleHash
	}
	v1 := install(pinTestManifest, "pin-module-v1")
	v2 := install(strings.Replace(pinTestManifest, `"1.0.0"`, `"1.0.1"`, 1), "pin-module-v2")

	const route = "pin-route"
	if err := st.PinFunction(ctx, route, "pin-total", v1); err != nil {
		t.Fatalf("pin v1: %v", err)
	}
	spec := config.RouteSpec{Steps: []config.StepSpec{{Function: &config.FunctionStepSpec{Name: "pin-total"}}}}

	before, err := pinSignature(ctx, st, route, spec)
	if err != nil || !strings.Contains(before, "pin-total="+v1) {
		t.Fatalf("signature before = %q, %v; want it to name v1", before, err)
	}
	if plain, _ := pinSignature(ctx, st, route, config.RouteSpec{}); plain != "" {
		t.Fatalf("a route with no function steps has signature %q, want empty", plain)
	}
	if none, _ := pinSignature(ctx, nil, route, spec); none != "" {
		t.Fatalf("with no database the signature is %q, want empty", none)
	}

	if _, err := st.UpgradePin(ctx, route, "pin-total", v2); err != nil {
		t.Fatalf("upgrade pin: %v", err)
	}
	after, err := pinSignature(ctx, st, route, spec)
	if err != nil || after == before || !strings.Contains(after, "pin-total="+v2) {
		t.Fatalf("signature after = %q (before %q), %v; want a change to v2", after, before, err)
	}

	// A name the route does not pin reads as unpinned, not as an error.
	gone, err := pinSignature(ctx, st, route, config.RouteSpec{Steps: []config.StepSpec{{Function: &config.FunctionStepSpec{Name: "pin-gone"}}}})
	if err != nil || gone != "pin-gone=unpinned" {
		t.Fatalf("unpinned signature = %q, %v", gone, err)
	}
}
