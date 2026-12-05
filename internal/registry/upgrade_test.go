package registry

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/functions"
	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/naren-chakraview/dim/internal/sandbox"
)

// invoiceSample is valid against invoice.v1. The echo fixture returns its input unchanged, so a test
// whose expected_output is the same document passes, and one with another document fails.
const invoiceSample = `{"source":{"system":"test","id":"inv-1"},"number":"INV-0","status":"open",` +
	`"issue_date":"2026-12-01","due_date":null,"currency":"USD","customer":{"system":"test","id":"cus-1","name":"Acme"},` +
	`"lines":[],"subtotal_minor":0,"tax_minor":0,"total_minor":0,"amount_paid_minor":0,"amount_due_minor":0}`

const invoiceOther = `{"source":{"system":"test","id":"inv-2"},"number":"INV-9","status":"open",` +
	`"issue_date":"2026-12-01","due_date":null,"currency":"USD","customer":{"system":"test","id":"cus-1","name":"Acme"},` +
	`"lines":[],"subtotal_minor":0,"tax_minor":0,"total_minor":0,"amount_paid_minor":0,"amount_due_minor":0}`

// variant returns the echo module with a custom section appended. Behaviour is unchanged, but the
// bytes, and so the module hash, are new: each version is a distinct module.
func variant(t *testing.T, tag string) []byte {
	t.Helper()
	echo, err := os.ReadFile("../sandbox/testdata/echo.wasm")
	if err != nil {
		t.Fatal(err)
	}
	name := []byte("rev")
	payload := []byte(tag)
	body := append(append([]byte{byte(len(name))}, name...), payload...)
	out := append([]byte{}, echo...)
	out = append(out, 0x00) // custom section
	out = append(out, leb128(len(body))...)
	return append(out, body...)
}

func leb128(n int) []byte {
	var out []byte
	for {
		b := byte(n & 0x7f)
		n >>= 7
		if n != 0 {
			out = append(out, b|0x80)
			continue
		}
		return append(out, b)
	}
}

// installWithTests stores a signed version of name whose manifest tests expect expected.
func installWithTests(t *testing.T, st *pgstore.Store, priv ed25519.PrivateKey, trust *functions.Trust, name, version string, module []byte, expected string) {
	t.Helper()
	manifest := fmt.Sprintf(`{"name":%q,"version":%q,"description":"auto-upgrade test","input":"invoice.v1",`+
		`"output":"invoice.v1","side_effects":"pure","risk_class":"low","scope":"shared","origin":{"kind":"author"},`+
		`"tests":[{"input":%s,"expected_output":%s}]}`, name, version, invoiceSample, expected)
	b, err := functions.Sign(priv, []byte(manifest), module, map[string]bool{"invoice.v1": true})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(b)
	if _, err := Install(context.Background(), st, raw, trust); err != nil {
		t.Fatalf("install %s@%s: %v", name, version, err)
	}
}

func newUpgradeStore(t *testing.T) (*pgstore.Store, *sandbox.Engine, *sql.DB) {
	t.Helper()
	dsn := os.Getenv(dsnEnv)
	if dsn == "" {
		t.Skipf("%s not set: live upgrade tests skipped", dsnEnv)
	}
	st, err := pgstore.Open(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DELETE FROM function_upgrade_attempts WHERE route LIKE 'auto-%'`)
		db.Exec(`DELETE FROM records WHERE route LIKE 'auto-%'`)
		db.Exec(`DELETE FROM function_pins WHERE route LIKE 'auto-%'`)
		db.Exec(`DELETE FROM function_usage WHERE name LIKE 'auto-%'`)
		db.Exec(`DELETE FROM function_versions WHERE name LIKE 'auto-%'`)
		db.Exec(`DELETE FROM functions WHERE name LIKE 'auto-%'`)
		db.Exec(`DELETE FROM function_modules WHERE hash NOT IN (SELECT module_hash FROM function_versions)`)
		db.Close()
		st.Close()
	})
	cfg, err := sandbox.ConfigFromEnv(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	eng, err := sandbox.New(context.Background(), cfg, Source{St: st}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { eng.Close(context.Background()) })
	return st, eng, db
}

// The Q7 rules, end to end against the live registry and the real sandbox:
//   - a newer minor version is never considered;
//   - a newer patch whose tests pass moves the pin, and the move is recorded;
//   - a newer patch whose test fails leaves the pin where it was, and the failing test is recorded.
func TestAutoUpgradeFollowsTheQ7Rules(t *testing.T) {
	st, eng, _ := newUpgradeStore(t)
	ctx := context.Background()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	trust, _ := functions.ParseTrust("ed25519:" + base64.StdEncoding.EncodeToString(pub))
	const name, route = "auto-total", "auto-route"

	installWithTests(t, st, priv, trust, name, "1.0.0", variant(t, "v100"), invoiceSample)
	v100, err := st.GetFunctionVersion(ctx, name, "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.PinFunction(ctx, route, name, v100.ModuleHash); err != nil {
		t.Fatal(err)
	}

	// A minor version with passing tests: not a candidate.
	installWithTests(t, st, priv, trust, name, "1.1.0", variant(t, "v110"), invoiceSample)
	out, err := AutoUpgradeAll(ctx, st, eng, name)
	if err != nil || len(out) != 1 || out[0].Upgraded || out[0].Reason != "no newer patch version" {
		t.Fatalf("minor version considered: %+v, %v", out, err)
	}

	// A newer patch whose test passes: the pin moves.
	installWithTests(t, st, priv, trust, name, "1.0.1", variant(t, "v101"), invoiceSample)
	out, err = AutoUpgradeAll(ctx, st, eng, name)
	if err != nil || len(out) != 1 || !out[0].Upgraded {
		t.Fatalf("passing patch did not upgrade: %+v, %v", out, err)
	}
	v101, _ := st.GetFunctionVersion(ctx, name, "1.0.1")
	if got, _ := st.ResolvePin(ctx, route, name); got != v101.ModuleHash {
		t.Fatalf("pin = %s after upgrade, want the 1.0.1 module", got)
	}

	// A newer patch whose test fails: the pin stays, and the failing test is recorded.
	installWithTests(t, st, priv, trust, name, "1.0.2", variant(t, "v102"), invoiceOther)
	out, err = AutoUpgradeAll(ctx, st, eng, name)
	if err != nil || len(out) != 1 || out[0].Upgraded {
		t.Fatalf("failing patch upgraded: %+v, %v", out, err)
	}
	if got, _ := st.ResolvePin(ctx, route, name); got != v101.ModuleHash {
		t.Fatalf("pin moved to a failing patch: %s", got)
	}

	attempts, err := st.UpgradeAttempts(ctx, route, name)
	if err != nil {
		t.Fatal(err)
	}
	if len(attempts) != 2 {
		t.Fatalf("attempts = %+v, want one upgraded and one blocked", attempts)
	}
	if attempts[0].Outcome != "upgraded" {
		t.Errorf("first attempt = %s, want upgraded", attempts[0].Outcome)
	}
	if attempts[1].Outcome != "blocked" || !strings.Contains(attempts[1].Detail, "test 0") {
		t.Errorf("second attempt = %+v, want blocked naming test 0", attempts[1])
	}
}

// A patch whose test cannot run (its input fails the schema, so the sandbox refuses it before any
// module runs) is blocked, and the reason says the test failed to run. It is not treated as a pass.
func TestAutoUpgradeBlockedWhenATestCannotRun(t *testing.T) {
	st, eng, _ := newUpgradeStore(t)
	ctx := context.Background()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	trust, _ := functions.ParseTrust("ed25519:" + base64.StdEncoding.EncodeToString(pub))
	const name, route = "auto-denied", "auto-denied-route"

	installWithTests(t, st, priv, trust, name, "2.0.0", variant(t, "d200"), invoiceSample)
	v, _ := st.GetFunctionVersion(ctx, name, "2.0.0")
	if err := st.PinFunction(ctx, route, name, v.ModuleHash); err != nil {
		t.Fatal(err)
	}
	bad := fmt.Sprintf(`{"name":%q,"version":"2.0.1","description":"bad input","input":"invoice.v1",`+
		`"output":"invoice.v1","side_effects":"pure","risk_class":"low","scope":"shared","origin":{"kind":"author"},`+
		`"tests":[{"input":{"not":"an invoice"},"expected_output":%s}]}`, name, invoiceSample)
	b, err := functions.Sign(priv, []byte(bad), variant(t, "d201"), map[string]bool{"invoice.v1": true})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(b)
	if _, err := Install(ctx, st, raw, trust); err != nil {
		t.Fatal(err)
	}
	out, err := AutoUpgradeAll(ctx, st, eng, name)
	if err != nil || len(out) != 1 || out[0].Upgraded || !strings.Contains(out[0].Reason, "test 0 failed to run") {
		t.Fatalf("outcome = %+v, %v; want a blocked run", out, err)
	}
}
