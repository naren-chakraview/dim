package main

import (
	"strings"
	"testing"
)

// Switching off the Postgres-configured rule would let the gate run with no database, and the live
// Postgres tests would skip.
func TestPostgresMustBeConfigured(t *testing.T) {
	if p := checkPostgres(""); !strings.Contains(p, "DIM_TEST_DATABASE_URL is not set") {
		t.Fatalf("missing DSN not reported: %q", p)
	}
}

// Switching off the reachability rule would let a database that is not running pass.
func TestPostgresMustAnswer(t *testing.T) {
	dsn := "postgres://dim_test:x@127.0.0.1:1/dim_test?sslmode=disable&connect_timeout=1"
	if p := checkPostgres(dsn); !strings.Contains(p, "not reachable") {
		t.Fatalf("unreachable Postgres not reported: %q", p)
	}
}

func TestBadMilestoneIsAUsageError(t *testing.T) {
	var out, errOut strings.Builder
	if code := run("eleven", &out, &errOut); code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
}

func TestTailKeepsTheLastLines(t *testing.T) {
	if got := tail("a\nb\nc\nd\n", 2); got != "c\nd" {
		t.Fatalf("tail = %q, want c and d", got)
	}
}

func TestVerdictIsNotReadyWithAProblem(t *testing.T) {
	var out strings.Builder
	g := &gate{out: &out}
	g.failed("go vet ./...", "exit error")
	if code := g.verdict(); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(out.String(), "NOT READY") {
		t.Fatalf("output lacks NOT READY: %s", out.String())
	}
}

func TestVerdictIsReadyWithNoProblem(t *testing.T) {
	var out strings.Builder
	g := &gate{out: &out}
	g.ok("go build ./...")
	if code := g.verdict(); code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if !strings.Contains(out.String(), "\nREADY\n") {
		t.Fatalf("output lacks READY: %s", out.String())
	}
}
