// Command ready is dim's ready gate. It gives one verdict: READY, or NOT READY with every problem
// it found. Run it from the repository root:
//
//	go run ./scripts/ready                  # every check
//	go run ./scripts/ready -milestone M11.0 # also the milestone's review
//
// READY needs every expected check to run and pass. A test that was skipped, or a package whose
// tests never ran, does not fail, so the gate reads the results itself (see testjson.go). Skips are
// allowed only from scripts/ready/may-skip.txt, and Postgres must be reachable through
// DIM_TEST_DATABASE_URL.
package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

// routeScripts are the route and manifest checks CI runs after its build gates.
var routeScripts = []string{
	"scripts/validate-routes.sh",
	"scripts/test-routes.sh",
	"scripts/check-mandatory-fragments.sh",
	"scripts/verify-manifest.sh",
}

func main() {
	milestone := flag.String("milestone", "", "also require the newest design/reviews/*-M11.N.md to say Ready and to still match HEAD")
	flag.Parse()
	os.Exit(run(*milestone, os.Stdout, os.Stderr))
}

// env is everything the gate reads from outside: commands, the database, the test run, the review
// files. The real one (realEnv) does the work; tests supply a fake, so the gate's own composition
// is tested without running go test.
type env interface {
	Module() (string, error)
	// Postgres returns the problem with the database at dsn, or "" when it answers.
	Postgres(dsn string) string
	// Run runs a command and returns its combined output and exit error.
	Run(prog string, args ...string) (string, error)
	// TestPackages lists the packages that must report test results.
	TestPackages(module string) ([]string, error)
	// GoTest runs go test -race -json ./... and returns its stdout and stderr and exit error.
	GoTest() (stdout, stderr string, err error)
	SkipList() (SkipList, []string)
	// Review returns the problems with the milestone's review, or nil when it is Ready.
	Review(milestone string) []string
}

// gate collects the results of each check, in order.
type gate struct {
	out      io.Writer
	problems []string
	warnings []string
}

func (g *gate) ok(name string) {
	fmt.Fprintf(g.out, "ok      %s\n", name)
}

func (g *gate) failed(name string, details ...string) {
	fmt.Fprintf(g.out, "FAILED  %s\n", name)
	for _, d := range details {
		g.problems = append(g.problems, name+": "+d)
	}
}

func run(milestone string, out, errOut io.Writer) int {
	return runGate(realEnv{}, os.Getenv("DIM_TEST_DATABASE_URL"), milestone, out, errOut)
}

// runGate runs every check in order and returns the exit code: 0 for READY, 1 for NOT READY, 2 for a
// usage error.
func runGate(e env, dsn, milestone string, out, errOut io.Writer) int {
	if milestone != "" && !ValidMilestone(milestone) {
		fmt.Fprintf(errOut, "ready: -milestone %q is not a milestone id such as M11.0\n", milestone)
		return 2
	}
	g := &gate{out: out}
	module, err := e.Module()
	if err != nil {
		g.failed("go list -m", err.Error())
		return g.verdict()
	}
	for _, c := range gateChecks(e, dsn, module, milestone) {
		c.run(g)
	}
	return g.verdict()
}

// check is one step of the gate, run in list order.
type check struct {
	name string
	run  func(g *gate)
}

// gateChecks is the gate's wiring: every check, in the order it runs.
func gateChecks(e env, dsn, module, milestone string) []check {
	var list SkipList // filled by the may-skip.txt check, read by the test check
	checks := []check{
		{"postgres", func(g *gate) {
			if p := e.Postgres(dsn); p != "" {
				g.failed("postgres", p)
			} else {
				g.ok("postgres reachable (DIM_TEST_DATABASE_URL)")
			}
		}},
		{"go build ./...", func(g *gate) { g.runCheck(e, "go build ./...", "go", "build", "./...") }},
		{"go vet ./...", func(g *gate) { g.runCheck(e, "go vet ./...", "go", "vet", "./...") }},
		{SkipFile, func(g *gate) {
			var problems []string
			list, problems = e.SkipList()
			g.reportSkipList(list, problems)
		}},
		{"go test", func(g *gate) {
			expected, err := e.TestPackages(module)
			if err != nil {
				g.failed("go list (test packages)", err.Error())
				return
			}
			stdout, stderr, runErr := e.GoTest()
			g.reportTests(module, expected, list, stdout, stderr, runErr)
		}},
	}
	for _, s := range routeScripts {
		checks = append(checks, check{s, func(g *gate) { g.runCheck(e, s, "bash", s) }})
	}
	if milestone != "" {
		checks = append(checks, check{"review for " + milestone, func(g *gate) {
			name := "review for " + milestone
			if problems := e.Review(milestone); len(problems) > 0 {
				g.failed(name, problems...)
				return
			}
			g.ok(name)
		}})
	}
	return checks
}

// reportSkipList records a may-skip.txt that does not parse as a problem, and says how many skips it allows.
func (g *gate) reportSkipList(list SkipList, problems []string) {
	if len(problems) > 0 {
		g.failed(SkipFile, problems...)
		return
	}
	g.ok(fmt.Sprintf("%s (%d allowed skips)", SkipFile, len(list.Keys())))
}

func (g *gate) verdict() int {
	if len(g.warnings) > 0 {
		fmt.Fprintln(g.out)
		for _, w := range g.warnings {
			fmt.Fprintf(g.out, "warning: %s\n", w)
		}
	}
	if len(g.problems) == 0 {
		fmt.Fprintln(g.out, "\nREADY")
		return 0
	}
	fmt.Fprintln(g.out, "\nNOT READY")
	for _, p := range g.problems {
		fmt.Fprintf(g.out, "  - %s\n", p)
	}
	return 1
}

// runCheck runs one command and records its outcome.
func (g *gate) runCheck(e env, name, prog string, args ...string) {
	output, err := e.Run(prog, args...)
	if problem := checkOutcome(name, err, output); problem != "" {
		g.failed(name, problem)
		return
	}
	g.ok(name)
}

// checkOutcome is the problem a command's run leaves, or "" when it passed. A non-zero exit is a
// problem, and its last lines go with it.
func checkOutcome(name string, runErr error, output string) string {
	if runErr == nil {
		return ""
	}
	return fmt.Sprintf("exit error: %v\n%s", runErr, tail(output, 25))
}

// reportTests records the go test run: the JSON results, judged by the gate's rules.
func (g *gate) reportTests(module string, expected []string, list SkipList, stdout, stderr string, runErr error) {
	events, err := parseTestJSON(strings.NewReader(stdout), module)
	if err != nil {
		g.failed("go test -race -json ./...", "cannot read results: "+err.Error())
		return
	}
	res := evaluateTests(events, expected, list)
	g.warnings = append(g.warnings, res.Warnings...)

	name := fmt.Sprintf("go test -race ./... (%d passed, %d allowed skips, %d packages expected)",
		res.Passed, res.Skipped, len(expected))
	if problems := testProblems(res, runErr, stderr); len(problems) > 0 {
		g.failed(name, problems...)
		return
	}
	g.ok(name)
}

// testProblems is what the test run leaves for the verdict. When go test failed and the JSON shows no
// problem, the gate fails closed: go test failed in a way the JSON does not show.
func testProblems(res testResult, runErr error, stderr string) []string {
	problems := res.Problems
	if runErr != nil && len(problems) == 0 {
		problems = append(problems, fmt.Sprintf("go test exited with an error (%v)\n%s", runErr, tail(stderr, 25)))
	}
	return problems
}

// realEnv is the gate's environment on a real checkout.
type realEnv struct{}

func (realEnv) Module() (string, error) { return goModule() }

func (realEnv) Postgres(dsn string) string { return checkPostgres(dsn) }

func (realEnv) Run(prog string, args ...string) (string, error) {
	var buf bytes.Buffer
	cmd := exec.Command(prog, args...)
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	return buf.String(), err
}

func (realEnv) TestPackages(module string) ([]string, error) { return testPackages(module) }

func (realEnv) GoTest() (string, string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command("go", "test", "-race", "-json", "./...")
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

func (realEnv) SkipList() (SkipList, []string) { return loadSkipList() }

func (realEnv) Review(milestone string) []string {
	entries, err := os.ReadDir(ReviewDir)
	if err != nil {
		return []string{fmt.Sprintf("cannot read %s: %v", ReviewDir, err)}
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	read := func(n string) (string, error) {
		b, err := os.ReadFile(ReviewDir + "/" + n)
		return string(b), err
	}
	return CheckReview(milestone, names, read, gitRepo{})
}

// loadSkipList reads and validates may-skip.txt.
func loadSkipList() (SkipList, []string) {
	f, err := os.Open(SkipFile)
	if err != nil {
		return SkipList{}, []string{fmt.Sprintf("cannot open %s: %v", SkipFile, err)}
	}
	defer f.Close()
	return ParseSkipList(f)
}

// checkPostgres returns a problem when Postgres cannot be reached, or "" when it can. A skip because
// Postgres is missing is never allowed, so the gate needs it before it runs the tests.
func checkPostgres(dsn string) string {
	if dsn == "" {
		return "DIM_TEST_DATABASE_URL is not set: the live Postgres tests would skip"
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return "DIM_TEST_DATABASE_URL does not parse: " + err.Error()
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return "Postgres is not reachable at DIM_TEST_DATABASE_URL: " + err.Error()
	}
	return ""
}

// goModule returns the module path from go.mod.
func goModule() (string, error) {
	out, err := exec.Command("go", "list", "-m").Output()
	if err != nil {
		return "", err
	}
	mod := strings.TrimSpace(string(out))
	if mod == "" {
		return "", errors.New("go list -m returned no module path")
	}
	return mod, nil
}

func tail(s string, lines int) string {
	parts := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(parts) > lines {
		parts = parts[len(parts)-lines:]
	}
	return strings.Join(parts, "\n")
}
