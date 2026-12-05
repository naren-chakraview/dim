package pgstore

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/functions"
)

// A harness report counts only against a successful call of that module for that correlation ID.
func TestReportNeedsASuccessfulCall(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	v := fnVersion("mc-needs-success", "1.0.0", "invoice.v1", "invoice.v1", "shared", "d", "mc-needs-success-body")
	if err := s.PutFunction(ctx, v); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReportAvoided(ctx, v.ModuleHash, "corr-1", 2); !errors.Is(err, ErrNoSuccessfulCall) {
		t.Fatalf("report with no successful call: err = %v, want ErrNoSuccessfulCall", err)
	}
	if err := s.RecordSuccess(ctx, v.ModuleHash, "corr-1"); err != nil {
		t.Fatal(err)
	}
	if status, err := s.ReportAvoided(ctx, v.ModuleHash, "corr-1", 2); err != nil || status != "recorded" {
		t.Fatalf("report after success = %q, %v; want recorded", status, err)
	}
	u, _ := s.UsageOf(ctx, v.ModuleHash)
	if u.ModelCallsAvoided != 2 {
		t.Fatalf("total = %d, want 2", u.ModelCallsAvoided)
	}
}

// A repeat of the same report changes nothing. A repeat with a different count is refused, and the
// first report stands.
func TestReportIsIdempotentAndRefusesADifferentCount(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	v := fnVersion("mc-idempotent", "1.0.0", "invoice.v1", "invoice.v1", "shared", "d", "mc-idempotent-body")
	if err := s.PutFunction(ctx, v); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordSuccess(ctx, v.ModuleHash, "corr-2"); err != nil {
		t.Fatal(err)
	}
	if status, err := s.ReportAvoided(ctx, v.ModuleHash, "corr-2", 3); err != nil || status != "recorded" {
		t.Fatalf("first report = %q, %v", status, err)
	}
	if status, err := s.ReportAvoided(ctx, v.ModuleHash, "corr-2", 3); err != nil || status != "already_recorded" {
		t.Fatalf("repeat = %q, %v; want already_recorded", status, err)
	}
	if _, err := s.ReportAvoided(ctx, v.ModuleHash, "corr-2", 5); !errors.Is(err, ErrReportConflict) {
		t.Fatalf("different count: err = %v, want ErrReportConflict", err)
	}
	u, _ := s.UsageOf(ctx, v.ModuleHash)
	if u.ModelCallsAvoided != 3 {
		t.Fatalf("total = %d, want 3 (the first report only)", u.ModelCallsAvoided)
	}
}

// A module that is not stored has no successful call, so it cannot be reported on.
func TestReportRefusedForAModuleThatIsNotStored(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	_, err := s.ReportAvoided(ctx, functions.Hash([]byte("mc-never-stored")), "corr-3", 1)
	if !errors.Is(err, ErrNoSuccessfulCall) {
		t.Fatalf("unstored module: err = %v, want ErrNoSuccessfulCall", err)
	}
}

// Success rows past their window are purged; recent ones stay so a report can still be made.
func TestPurgeRemovesOldSuccessesOnly(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	v := fnVersion("mc-purge", "1.0.0", "invoice.v1", "invoice.v1", "shared", "d", "mc-purge-body")
	if err := s.PutFunction(ctx, v); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordSuccess(ctx, v.ModuleHash, "old"); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordSuccess(ctx, v.ModuleHash, "new"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx,
		`UPDATE function_successes SET succeeded_at = now() - interval '10 days' WHERE correlation_id = 'old'`); err != nil {
		t.Fatal(err)
	}
	n, err := s.PurgeSuccesses(ctx, time.Now().Add(-7*24*time.Hour))
	if err != nil || n != 1 {
		t.Fatalf("purge = %d, %v; want 1", n, err)
	}
	if _, err := s.ReportAvoided(ctx, v.ModuleHash, "old", 1); !errors.Is(err, ErrNoSuccessfulCall) {
		t.Fatalf("report on a purged success: err = %v, want ErrNoSuccessfulCall", err)
	}
	if status, err := s.ReportAvoided(ctx, v.ModuleHash, "new", 1); err != nil || status != "recorded" {
		t.Fatalf("report on a recent success = %q, %v", status, err)
	}
}
