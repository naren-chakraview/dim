package main

import (
	"errors"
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

// Switching off the wiring of a check would drop it from the gate without a failure. The list is the
// order the gate runs, so these pin it.
func TestGateWiringRunsEveryCheck(t *testing.T) {
	names := func(cs []check) map[string]bool {
		m := map[string]bool{}
		for _, c := range cs {
			m[c.name] = true
		}
		return m
	}
	plain := names(gateChecks("example.com/dim", ""))
	for _, want := range []string{"postgres", "go build ./...", "go vet ./...", SkipFile, "go test"} {
		if !plain[want] {
			t.Errorf("check %q is not wired", want)
		}
	}
	for _, s := range routeScripts {
		if !plain[s] {
			t.Errorf("route check %s is not wired", s)
		}
	}
	if plain["review"] {
		t.Errorf("the review runs without -milestone")
	}
	withMilestone := names(gateChecks("example.com/dim", "M11.0"))
	if !withMilestone["review"] {
		t.Errorf("-milestone does not wire the review")
	}
}

// Switching off the report would let a failing command pass.
func TestCheckOutcome(t *testing.T) {
	if p := checkOutcome("x", nil, "anything"); p != "" {
		t.Errorf("a passing command has a problem: %q", p)
	}
	p := checkOutcome("x", errors.New("exit status 1"), "line one\nline two")
	if !strings.Contains(p, "exit error") || !strings.Contains(p, "line two") {
		t.Errorf("a failing command reports no problem: %q", p)
	}
}

// Switching off the fail-closed rule would let go test fail with nothing reported.
func TestTestProblemsFailClosed(t *testing.T) {
	if p := testProblems(testResult{}, nil, ""); len(p) != 0 {
		t.Errorf("a clean run has problems: %v", p)
	}
	p := testProblems(testResult{}, errors.New("exit status 1"), "build failed")
	if len(p) != 1 || !strings.Contains(p[0], "go test exited with an error") {
		t.Errorf("an error with no JSON problem is not reported: %v", p)
	}
	res := testResult{Problems: []string{"FAILED x TestA"}}
	if p := testProblems(res, errors.New("exit status 1"), ""); len(p) != 1 || p[0] != "FAILED x TestA" {
		t.Errorf("the JSON problems are not kept: %v", p)
	}
}

// Switching off the skip-list report would let a bad may-skip.txt pass.
func TestSkipListProblemsBlock(t *testing.T) {
	var out strings.Builder
	g := &gate{out: &out}
	g.reportSkipList(SkipList{}, []string{"may-skip.txt:3: bad line"})
	if g.verdict() != 1 {
		t.Errorf("a bad skip list is READY")
	}
}

// Switching off the exit status would let a failing build, vet or route check pass.
func TestRunCheckReportsTheExitStatus(t *testing.T) {
	var out strings.Builder
	g := &gate{out: &out}
	g.runCheck("passing", "true")
	g.runCheck("failing", "false")
	if len(g.problems) != 1 || !strings.HasPrefix(g.problems[0], "failing:") {
		t.Fatalf("problems = %v, want one for the failing command", g.problems)
	}
}
