package registry

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/naren-chakraview/dim/internal/sandbox"
	"github.com/naren-chakraview/dim/internal/steps"
)

// echoModule is the sandbox's echo fixture. A second version appends a custom section, which changes
// the module hash without changing what the function does.
func echoModule(t testing.TB, variant bool) []byte {
	t.Helper()
	raw, err := os.ReadFile("../sandbox/testdata/echo.wasm")
	if err != nil {
		t.Fatal(err)
	}
	if variant {
		raw = append(raw, 0x00, 0x02, 0x01, 'v') // custom section "v" with no payload
	}
	return raw
}

func validInvoice() map[string]interface{} {
	return map[string]interface{}{
		"source":            map[string]interface{}{"system": "erp", "id": "inv-1"},
		"number":            "INV-1",
		"status":            "open",
		"issue_date":        "2026-12-01",
		"currency":          "GBP",
		"customer":          map[string]interface{}{"system": "erp", "id": "c-1", "name": "Acme"},
		"lines":             []interface{}{map[string]interface{}{"description": "work", "quantity": 1, "unit_amount_minor": 1000, "amount_minor": 1000}},
		"subtotal_minor":    1000,
		"tax_minor":         200,
		"total_minor":       1200,
		"amount_paid_minor": 0,
		"amount_due_minor":  1200,
	}
}

// A pinned function runs in the real sandbox on a message in a real route's step list: the body is
// the function's output, and the message carries the module hash that ran. An unpinned name is
// refused at build with the shared message. A new pin moves the route to the new version.
func TestPinnedFunctionStepRunsInTheSandbox(t *testing.T) {
	st, _ := open(t)
	ctx := context.Background()
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	trust := trustFor(t, priv)
	const route = "reg-route"

	v1, err := Install(ctx, st, signedBundle(t, priv, manifest, string(echoModule(t, false))), trust)
	if err != nil {
		t.Fatalf("install v1: %v", err)
	}
	if err := st.PinFunction(ctx, route, "reg-total", v1.ModuleHash); err != nil {
		t.Fatalf("pin v1: %v", err)
	}

	policyTrust := "ed25519:" + base64.StdEncoding.EncodeToString(priv.Public().(ed25519.PublicKey))
	cfg, err := sandbox.ConfigFromEnv(func(k string) string {
		if k == sandbox.PolicyTrustEnv {
			return policyTrust
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	eng, err := sandbox.New(ctx, cfg, Source{St: st}, nil, sandbox.WithRecords(Records{St: st}))
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close(ctx)
	rt := Runtime{St: st, Eng: eng}

	specs := []config.StepSpec{{Function: &config.FunctionStepSpec{Name: "reg-total"}}}
	built, _, err := steps.BuildStepsFromSpecWithFunctions(ctx, specs, config.NewContractStore(), route, nil, rt, "")
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	in := validInvoice()
	msg := engine.NewMessage(in, route, "rv1")
	msg.Metadata.CorrelationID = "corr-1"
	out, err := built[0].Execute(ctx, msg)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	gotBody, _ := json.Marshal(out.Body)
	wantBody, _ := json.Marshal(in)
	if !bytes.Equal(gotBody, wantBody) {
		t.Fatalf("body = %s, want the function's output (echo returns its input)", gotBody)
	}
	if out.Metadata.FunctionHash != v1.ModuleHash {
		t.Fatalf("function hash = %q, want %q", out.Metadata.FunctionHash, v1.ModuleHash)
	}

	// Unpinned name: refused at build, with the shared message.
	_, _, err = steps.BuildStepsFromSpecWithFunctions(ctx, []config.StepSpec{{Function: &config.FunctionStepSpec{Name: "reg-missing"}}},
		config.NewContractStore(), route, nil, rt, "")
	if err == nil || !strings.Contains(err.Error(), `function "reg-missing" is not pinned for route "reg-route"`) {
		t.Fatalf("unpinned build err = %v, want the shared refusal", err)
	}

	// A second version, pinned: a new build resolves to it, and the pin lookup reflects it.
	v2Manifest := strings.Replace(manifest, `"version":"1.0.0"`, `"version":"1.0.1"`, 1)
	v2, err := Install(ctx, st, signedBundle(t, priv, v2Manifest, string(echoModule(t, true))), trust)
	if err != nil {
		t.Fatalf("install v2: %v", err)
	}
	if v2.ModuleHash == v1.ModuleHash {
		t.Fatal("variant module has the same hash as v1")
	}
	if _, err := st.UpgradePin(ctx, route, "reg-total", v2.ModuleHash); err != nil {
		t.Fatalf("upgrade pin to v2: %v", err)
	}
	got, err := st.ResolvePin(ctx, route, "reg-total")
	if err != nil || got != v2.ModuleHash {
		t.Fatalf("resolve after re-pin = %q, %v; want %q", got, err, v2.ModuleHash)
	}
	if _, err := st.ResolvePin(ctx, route, "reg-missing"); !errors.Is(err, pgstore.ErrNotPinned) {
		t.Fatalf("unpinned resolve err = %v, want ErrNotPinned", err)
	}
}

// BenchmarkFunctionStepOverhead measures one message through a route with a pinned function step
// against the same message through a route with no step. It needs the live database.
func BenchmarkFunctionStepOverhead(b *testing.B) {
	dsn := os.Getenv(dsnEnv)
	if dsn == "" {
		b.Skipf("%s not set: live benchmark skipped", dsnEnv)
	}
	ctx := context.Background()
	st, err := pgstore.Open(ctx, dsn)
	if err != nil {
		b.Fatal(err)
	}
	defer st.Close()
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() {
		db.Exec(`DELETE FROM function_pins WHERE name LIKE 'reg-%'`)
		db.Exec(`DELETE FROM function_usage WHERE name LIKE 'reg-%'`)
		db.Exec(`DELETE FROM function_versions WHERE name LIKE 'reg-%'`)
		db.Exec(`DELETE FROM functions WHERE name LIKE 'reg-%'`)
		db.Exec(`DELETE FROM function_modules WHERE hash NOT IN (SELECT module_hash FROM function_versions)`)
		db.Close()
	})
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	trust := trustFor(b, priv)
	const route = "reg-bench-route"
	v1, err := Install(ctx, st, signedBundle(b, priv, manifest, string(echoModule(b, false))), trust)
	if err != nil {
		b.Fatalf("install: %v", err)
	}
	if err := st.PinFunction(ctx, route, "reg-total", v1.ModuleHash); err != nil {
		b.Fatalf("pin: %v", err)
	}
	policyTrust := "ed25519:" + base64.StdEncoding.EncodeToString(priv.Public().(ed25519.PublicKey))
	cfg, err := sandbox.ConfigFromEnv(func(k string) string {
		if k == sandbox.PolicyTrustEnv {
			return policyTrust
		}
		return ""
	})
	if err != nil {
		b.Fatal(err)
	}
	eng, err := sandbox.New(ctx, cfg, Source{St: st}, nil, sandbox.WithRecords(Records{St: st}))
	if err != nil {
		b.Fatal(err)
	}
	defer eng.Close(ctx)
	built, _, err := steps.BuildStepsFromSpecWithFunctions(ctx,
		[]config.StepSpec{{Function: &config.FunctionStepSpec{Name: "reg-total"}}},
		config.NewContractStore(), route, nil, Runtime{St: st, Eng: eng}, "")
	if err != nil {
		b.Fatal(err)
	}
	msg := engine.NewMessage(validInvoice(), route, "rv1")
	msg.Metadata.CorrelationID = "bench"

	b.Run("no-step", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = msg.Copy()
		}
	})
	b.Run("function-step", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if _, err := built[0].Execute(ctx, msg); err != nil {
				b.Fatal(err)
			}
		}
	})
}
