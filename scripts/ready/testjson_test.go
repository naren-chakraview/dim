package main

import (
	"strings"
	"testing"
)

const testModule = "example.com/dim"

// emptyList is a skip list with no entries.
func emptyList(t *testing.T) SkipList {
	t.Helper()
	list, problems := ParseSkipList(strings.NewReader(""))
	if len(problems) > 0 {
		t.Fatalf("empty list has problems: %v", problems)
	}
	return list
}

func listOf(t *testing.T, text string) SkipList {
	t.Helper()
	list, problems := ParseSkipList(strings.NewReader(text))
	if len(problems) > 0 {
		t.Fatalf("list has problems: %v", problems)
	}
	return list
}

func parse(t *testing.T, jsonLines string) []testEvent {
	t.Helper()
	events, err := parseTestJSON(strings.NewReader(jsonLines), testModule)
	if err != nil {
		t.Fatalf("parseTestJSON: %v", err)
	}
	return events
}

func hasProblem(problems []string, substr string) bool {
	for _, p := range problems {
		if strings.Contains(p, substr) {
			return true
		}
	}
	return false
}

func TestParseTestJSONIgnoresNonJSONAndMakesPackagesRelative(t *testing.T) {
	events := parse(t, `go: downloading something
{"Action":"run","Package":"example.com/dim/internal/x","Test":"TestA"}
{"Action":"pass","Package":"example.com/dim/internal/x","Test":"TestA"}
{"Action":"pass","Package":"example.com/dim/internal/x"}
`)
	if len(events) != 3 {
		t.Fatalf("want 3 JSON events, got %d", len(events))
	}
	if events[1].Package != "internal/x" {
		t.Errorf("package = %q, want internal/x", events[1].Package)
	}
}

func TestCleanRunIsReady(t *testing.T) {
	events := parse(t, `
{"Action":"run","Package":"example.com/dim/internal/x","Test":"TestA"}
{"Action":"pass","Package":"example.com/dim/internal/x","Test":"TestA"}
{"Action":"pass","Package":"example.com/dim/internal/x"}
`)
	res := evaluateTests(events, []string{"internal/x"}, emptyList(t))
	if len(res.Problems) != 0 {
		t.Fatalf("clean run has problems: %v", res.Problems)
	}
	if res.Passed != 1 {
		t.Errorf("Passed = %d, want 1", res.Passed)
	}
}

// Switching off the failed-test rule would let this pass.
func TestFailedTestIsAProblem(t *testing.T) {
	events := parse(t, `
{"Action":"fail","Package":"example.com/dim/internal/x","Test":"TestA"}
{"Action":"fail","Package":"example.com/dim/internal/x"}
`)
	res := evaluateTests(events, []string{"internal/x"}, emptyList(t))
	if !hasProblem(res.Problems, "FAILED  internal/x TestA") {
		t.Fatalf("failed test not reported: %v", res.Problems)
	}
}

// Switching off the failed-package rule would let a build failure with no failed test pass.
func TestPackageFailureWithNoFailedTestIsAProblem(t *testing.T) {
	events := parse(t, `
{"Action":"output","Package":"example.com/dim/internal/x","Output":"undefined: foo\n"}
{"Action":"fail","Package":"example.com/dim/internal/x"}
`)
	res := evaluateTests(events, []string{"internal/x"}, emptyList(t))
	if !hasProblem(res.Problems, "internal/x: package did not pass") {
		t.Fatalf("package failure not reported: %v", res.Problems)
	}
}

// Switching off the skip rule would let an unlisted skip pass.
func TestUnlistedSkipIsAProblem(t *testing.T) {
	events := parse(t, `
{"Action":"skip","Package":"example.com/dim/internal/x","Test":"TestA"}
{"Action":"pass","Package":"example.com/dim/internal/x"}
`)
	res := evaluateTests(events, []string{"internal/x"}, emptyList(t))
	if !hasProblem(res.Problems, "SKIPPED internal/x TestA: not in scripts/ready/may-skip.txt") {
		t.Fatalf("unlisted skip not reported: %v", res.Problems)
	}
}

// Switching off the allowed-skip check would turn a listed skip into a problem.
func TestListedSkipPasses(t *testing.T) {
	events := parse(t, `
{"Action":"skip","Package":"example.com/dim/internal/x","Test":"TestA"}
{"Action":"pass","Package":"example.com/dim/internal/x"}
`)
	list := listOf(t, "internal/x | TestA | AMQP | needs the broker\n")
	res := evaluateTests(events, []string{"internal/x"}, list)
	if len(res.Problems) != 0 {
		t.Fatalf("listed skip is a problem: %v", res.Problems)
	}
	if res.Skipped != 1 {
		t.Errorf("Skipped = %d, want 1", res.Skipped)
	}
}

// A listed subtest is matched by its full name, and a listed parent does not allow its subtests.
func TestSubtestSkipNeedsItsOwnLine(t *testing.T) {
	events := parse(t, `
{"Action":"skip","Package":"example.com/dim/internal/x","Test":"TestA/sub"}
{"Action":"skip","Package":"example.com/dim/internal/x","Test":"TestA"}
{"Action":"pass","Package":"example.com/dim/internal/x"}
`)
	list := listOf(t, "internal/x | TestA | AMQP | reason\n")
	res := evaluateTests(events, []string{"internal/x"}, list)
	if !hasProblem(res.Problems, "SKIPPED internal/x TestA/sub") {
		t.Fatalf("unlisted subtest skip not reported: %v", res.Problems)
	}
}

// Switching off the never-ran rule for packages with no result would let a package that did not
// compile pass.
func TestPackageWithTestFilesAndNoResultNeverRan(t *testing.T) {
	events := parse(t, `
{"Action":"pass","Package":"example.com/dim/internal/other","Test":"TestB"}
{"Action":"pass","Package":"example.com/dim/internal/other"}
`)
	res := evaluateTests(events, []string{"internal/x", "internal/other"}, emptyList(t))
	if !hasProblem(res.Problems, "NEVER RAN internal/x: has test files but go test reported no result") {
		t.Fatalf("missing package not reported: %v", res.Problems)
	}
	if hasProblem(res.Problems, "internal/other") {
		t.Errorf("a package with a result was reported: %v", res.Problems)
	}
}

// Switching off the zero-tests rule would let a package with only a pass line through.
func TestPackageThatReportsPassWithNoTestsNeverRan(t *testing.T) {
	events := parse(t, `{"Action":"pass","Package":"example.com/dim/internal/x"}`)
	res := evaluateTests(events, []string{"internal/x"}, emptyList(t))
	if !hasProblem(res.Problems, "NEVER RAN internal/x: has test files but no test ran") {
		t.Fatalf("zero-test package not reported: %v", res.Problems)
	}
}

// A skip-list line that no longer matches a skip is a warning, not a block.
func TestStaleSkipListLineIsAWarningOnly(t *testing.T) {
	events := parse(t, `
{"Action":"pass","Package":"example.com/dim/internal/x","Test":"TestA"}
{"Action":"pass","Package":"example.com/dim/internal/x"}
`)
	list := listOf(t, "internal/x | TestGone | AMQP | reason\n")
	res := evaluateTests(events, []string{"internal/x"}, list)
	if len(res.Problems) != 0 {
		t.Fatalf("stale line blocked: %v", res.Problems)
	}
	if !hasProblem(res.Warnings, "internal/x TestGone") {
		t.Fatalf("stale line not warned: %v", res.Warnings)
	}
}
