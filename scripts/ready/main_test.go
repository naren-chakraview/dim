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

func TestCheckOutcome(t *testing.T) {
	if p := checkOutcome("x", nil, "anything"); p != "" {
		t.Errorf("a passing command has a problem: %q", p)
	}
	p := checkOutcome("x", errors.New("exit status 1"), "line one\nline two")
	if !strings.Contains(p, "exit error") || !strings.Contains(p, "line two") {
		t.Errorf("a failing command reports no problem: %q", p)
	}
}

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

// fakeEnv is a gate environment whose results a test sets. It records which checks ran.
type fakeEnv struct {
	module     string
	moduleErr  error
	pgProblem  string
	runErrs    map[string]error // by "prog arg..." -- a missing key passes
	packages   []string
	pkgErr     error
	goTestOut  string
	goTestErr  error
	skipList   SkipList
	skipProbs  []string
	review     []string
	ran        []string
	milestones []string
}

func (f *fakeEnv) Module() (string, error) {
	if f.module == "" {
		f.module = "example.com/dim"
	}
	return f.module, f.moduleErr
}

func (f *fakeEnv) Postgres(string) string { return f.pgProblem }

func (f *fakeEnv) Run(prog string, args ...string) (string, error) {
	key := strings.Join(append([]string{prog}, args...), " ")
	f.ran = append(f.ran, key)
	return "output of " + key, f.runErrs[key]
}

func (f *fakeEnv) TestPackages(string) ([]string, error) { return f.packages, f.pkgErr }

func (f *fakeEnv) GoTest() (string, string, error) {
	f.ran = append(f.ran, "go test")
	return f.goTestOut, "stderr", f.goTestErr
}

func (f *fakeEnv) SkipList() (SkipList, []string) { return f.skipList, f.skipProbs }

func (f *fakeEnv) Review(milestone string) []string {
	f.milestones = append(f.milestones, milestone)
	return f.review
}

// passingEnv is an environment where every check passes.
func passingEnv() *fakeEnv {
	return &fakeEnv{packages: []string{"internal/x"}, goTestOut: passJSON()}
}

// passJSON is a go test -json stream in which one package passes.
func passJSON() string {
	return `{"Action":"pass","Package":"example.com/dim/internal/x","Test":"TestA"}` + "\n" +
		`{"Action":"pass","Package":"example.com/dim/internal/x"}` + "\n"
}

func runFake(e *fakeEnv, milestone string) (int, string) {
	var out, errOut strings.Builder
	code := runGate(e, "postgres://ok", milestone, &out, &errOut)
	return code, out.String()
}

// The clean run is READY, and it ran each check the gate names, in order.
func TestGateRunsEveryCheckAndIsReady(t *testing.T) {
	e := passingEnv()
	code, out := runFake(e, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0:\n%s", code, out)
	}
	want := []string{"go build ./...", "go vet ./...", "go test"}
	want = append(want, literalRouteScripts()...)
	for _, w := range want {
		found := false
		for _, r := range e.ran {
			if r == w || r == "bash "+w || r == "go "+strings.TrimPrefix(w, "go ") {
				found = true
			}
		}
		if !found {
			t.Errorf("check %q never ran; ran = %v", w, e.ran)
		}
	}
	if len(e.milestones) != 0 {
		t.Errorf("the review ran without -milestone")
	}
}

// With -milestone, the review runs and its problems block.
func TestGateRunsTheReviewWithMilestone(t *testing.T) {
	e := passingEnv()
	code, _ := runFake(e, "M11.0")
	if code != 0 || len(e.milestones) != 1 || e.milestones[0] != "M11.0" {
		t.Fatalf("exit = %d, milestones = %v", code, e.milestones)
	}
	e = passingEnv()
	e.review = []string{"no review file for M11.0"}
	if code, out := runFake(e, "M11.0"); code != 1 || !strings.Contains(out, "no review file") {
		t.Fatalf("review problem did not block: exit %d\n%s", code, out)
	}
}

// Each failing input must make the verdict NOT READY and name the check. Switching off any one of
// these in the gate leaves the verdict READY and fails this test.
func TestEachFailureBlocks(t *testing.T) {
	cases := map[string]func(e *fakeEnv){
		"module":    func(e *fakeEnv) { e.moduleErr = errors.New("no go.mod") },
		"postgres":  func(e *fakeEnv) { e.pgProblem = "Postgres is not reachable" },
		"build":     func(e *fakeEnv) { e.runErrs["go build ./..."] = errors.New("exit status 2") },
		"vet":       func(e *fakeEnv) { e.runErrs["go vet ./..."] = errors.New("exit status 1") },
		"skip list": func(e *fakeEnv) { e.skipProbs = []string{"may-skip.txt:3: bare name"} },
		"test list": func(e *fakeEnv) { e.pkgErr = errors.New("go list failed") },
		"failing test": func(e *fakeEnv) {
			e.goTestOut = `{"Action":"fail","Package":"example.com/dim/internal/x","Test":"TestA"}` + "\n"
		},
		"go test exit": func(e *fakeEnv) { e.goTestErr = errors.New("exit status 1") },
		"route script": func(e *fakeEnv) { e.runErrs["bash "+routeScripts[2]] = errors.New("exit status 1") },
		"review":       func(e *fakeEnv) { e.review = []string{"not Ready"} },
	}
	for name, set := range cases {
		e := passingEnv()
		e.runErrs = map[string]error{}
		set(e)
		milestone := ""
		if name == "review" {
			milestone = "M11.0"
		}
		code, out := runFake(e, milestone)
		if code != 1 || !strings.Contains(out, "NOT READY") {
			t.Errorf("%s: exit %d, want NOT READY:\n%s", name, code, out)
		}
	}
}

// A bad -milestone is a usage error, not a verdict.
func TestBadMilestoneIsAUsageError(t *testing.T) {
	var out, errOut strings.Builder
	if code := runGate(passingEnv(), "x", "eleven", &out, &errOut); code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
}

// The gate's own list of checks: dropping a route script or a check from the wiring fails here.
func TestGateChecksNames(t *testing.T) {
	names := map[string]bool{}
	for _, c := range gateChecks(passingEnv(), "", "example.com/dim", "") {
		names[c.name] = true
	}
	for _, want := range append([]string{"postgres", "go build ./...", "go vet ./...", SkipFile, "go test"}, literalRouteScripts()...) {
		if !names[want] {
			t.Errorf("check %q is not wired", want)
		}
	}
	if names["review for M11.0"] {
		t.Errorf("review wired without -milestone")
	}
}

// literalRouteScripts is the list the gate must run, written out here. The gate's own routeScripts
// is not used as the reference, so dropping one from it fails these tests.
func literalRouteScripts() []string {
	return []string{
		"scripts/validate-routes.sh",
		"scripts/test-routes.sh",
		"scripts/check-mandatory-fragments.sh",
		"scripts/verify-manifest.sh",
	}
}

// Dropping a route script from the gate must fail the wiring test.
func TestRouteScriptsAreExactlyTheFour(t *testing.T) {
	got := strings.Join(routeScripts, " ")
	want := strings.Join(literalRouteScripts(), " ")
	if got != want {
		t.Fatalf("routeScripts = %s, want %s", got, want)
	}
}

// Expected packages must reach the verdict: a package with no result is NEVER RAN.
func TestExpectedPackageWithNoResultBlocks(t *testing.T) {
	e := passingEnv()
	e.packages = []string{"internal/missing"}
	code, out := runFake(e, "")
	if code != 1 || !strings.Contains(out, "NEVER RAN internal/missing") {
		t.Fatalf("expected package not judged: exit %d\n%s", code, out)
	}
}

// A go test stream the reader cannot parse (a line over the scanner's limit) is a problem.
func TestUnreadableTestStreamBlocks(t *testing.T) {
	e := passingEnv()
	e.goTestOut = strings.Repeat("{", 65<<20)
	code, out := runFake(e, "")
	if code != 1 || !strings.Contains(out, "cannot read results") {
		t.Fatalf("unreadable stream not reported: exit %d\n%s", code, out)
	}
}
