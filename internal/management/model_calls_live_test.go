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
	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/naren-chakraview/dim/internal/registry"
	"github.com/naren-chakraview/dim/schemas"
)

// A harness report of model calls it skipped: it needs usage:report, it counts only against a
// successful call of that module for that correlation ID, and a repeat is idempotent.
func TestReportAvoidedModelCallsNeedsRoleAndASuccess(t *testing.T) {
	svc, st := liveService(t)
	ctx := context.Background()
	const name = "mg-report-total"
	db := cleanupDB(t)
	t.Cleanup(func() {
		db.Exec(`DELETE FROM model_call_reports WHERE module_hash IN (SELECT module_hash FROM function_versions WHERE name = $1)`, name)
		db.Exec(`DELETE FROM function_successes WHERE module_hash IN (SELECT module_hash FROM function_versions WHERE name = $1)`, name)
		db.Exec(`DELETE FROM function_usage WHERE name = $1`, name)
		db.Exec(`DELETE FROM function_pins WHERE name = $1`, name)
		db.Exec(`DELETE FROM function_versions WHERE name = $1`, name)
		db.Exec(`DELETE FROM functions WHERE name = $1`, name)
		db.Exec(`DELETE FROM function_modules WHERE hash NOT IN (SELECT module_hash FROM function_versions)`)
	})

	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	trust, _ := functions.ParseTrust("ed25519:" + base64.StdEncoding.EncodeToString(pub))
	manifest := `{"name":"mg-report-total","version":"1.0.0","description":"Report fixture",` +
		`"input":"invoice.v1","output":"invoice.v1","side_effects":"pure","risk_class":"low","scope":"shared",` +
		`"origin":{"kind":"author"}}`
	b, err := functions.Sign(priv, []byte(manifest), []byte("report-module"), schemas.CanonicalIDs())
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(b)
	admitted, err := registry.Install(ctx, st, raw, trust)
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	hash := admitted.ModuleHash

	granted := svc.WithRoles([]string{ReportRole})
	// No successful call yet: refused, even with the role.
	if _, err := granted.ReportAvoidedModelCalls(ctx, name, hash, "corr-r1", 2); !errors.As(err, new(*ValidationError)) ||
		err.Error() != pgstore.ErrNoSuccessfulCall.Error() {
		t.Fatalf("report before any success: err = %v, want the no-successful-call refusal", err)
	}
	if err := st.RecordSuccess(ctx, hash, "corr-r1"); err != nil {
		t.Fatal(err)
	}

	// Without the role: refused before the store is read.
	if _, err := svc.ReportAvoidedModelCalls(ctx, name, hash, "corr-r1", 2); !errors.As(err, new(*DeniedError)) {
		t.Fatalf("ungranted report: err = %v, want a DeniedError", err)
	}

	if status, err := granted.ReportAvoidedModelCalls(ctx, name, hash, "corr-r1", 2); err != nil || status != "recorded" {
		t.Fatalf("report = %q, %v; want recorded", status, err)
	}
	if status, err := granted.ReportAvoidedModelCalls(ctx, name, hash, "corr-r1", 2); err != nil || status != "already_recorded" {
		t.Fatalf("repeat = %q, %v; want already_recorded", status, err)
	}
	if _, err := granted.ReportAvoidedModelCalls(ctx, name, hash, "corr-r1", 9); err == nil {
		t.Fatal("a different count for the same correlation ID was accepted")
	}
	reader := svc.WithRoles([]string{FunctionsReadRole})
	rows, err := reader.FunctionUsage(ctx, name)
	if err != nil || len(rows) != 1 || rows[0].ModelCallsAvoided != 2 {
		t.Fatalf("usage after report = %+v, %v; want 2 avoided", rows, err)
	}
}
