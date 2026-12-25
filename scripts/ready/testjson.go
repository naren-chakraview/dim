package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

// testEvent is one line of `go test -json` output. Only the fields the gate reads are kept.
type testEvent struct {
	Action  string
	Package string
	Test    string
	Output  string
}

// parseTestJSON reads `go test -json` output. Lines that are not JSON (go command notices, for
// example) are ignored; a package that produced no JSON result is caught as "never ran" later.
// Package names are returned relative to the module, so they match scripts/ready/may-skip.txt.
func parseTestJSON(r io.Reader, module string) ([]testEvent, error) {
	var events []testEvent
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, "{") {
			continue
		}
		var raw struct {
			Action  string `json:"Action"`
			Package string `json:"Package"`
			Test    string `json:"Test"`
			Output  string `json:"Output"`
		}
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			continue
		}
		events = append(events, testEvent{
			Action:  raw.Action,
			Package: relPackage(raw.Package, module),
			Test:    raw.Test,
			Output:  raw.Output,
		})
	}
	return events, sc.Err()
}

// relPackage turns a full import path into a path relative to the module root.
func relPackage(importPath, module string) string {
	if importPath == module {
		return "."
	}
	return strings.TrimPrefix(importPath, module+"/")
}

// testResult is what the gate concludes from one `go test -json` run. Problems block READY;
// warnings do not.
type testResult struct {
	Problems []string
	Warnings []string
	Passed   int
	Skipped  int
}

// evaluateTests applies the gate's rules for test results:
//   - any failed test or failed package is a problem;
//   - any skipped test must be in the skip list;
//   - every package in expected (one with test files) must report a result, and at least one test
//     must have run in it. A package that never ran does not fail, so it is named separately.
//
// A skip-list line that no longer matches a skip is a warning, so the list can be tidied.
func evaluateTests(events []testEvent, expected []string, list SkipList) testResult {
	var res testResult
	pkgResult := map[string]string{} // package -> pass, fail or skip
	testsRun := map[string]int{}     // package -> number of test-level results
	failedTests := map[string]bool{} // package -> had a failed test
	used := map[string]bool{}

	for _, e := range events {
		switch {
		case e.Test != "" && (e.Action == "pass" || e.Action == "fail" || e.Action == "skip"):
			testsRun[e.Package]++
		}
		switch {
		case e.Test != "" && e.Action == "fail":
			failedTests[e.Package] = true
			res.Problems = append(res.Problems, fmt.Sprintf("FAILED  %s %s", e.Package, e.Test))
		case e.Test != "" && e.Action == "skip":
			if list.Has(e.Package, e.Test) {
				used[SkipKey(e.Package, e.Test)] = true
				res.Skipped++
			} else {
				res.Problems = append(res.Problems,
					fmt.Sprintf("SKIPPED %s %s: not in scripts/ready/may-skip.txt", e.Package, e.Test))
			}
		case e.Test != "" && e.Action == "pass":
			res.Passed++
		case e.Test == "" && (e.Action == "pass" || e.Action == "fail" || e.Action == "skip"):
			pkgResult[e.Package] = e.Action
		}
	}

	// A package that failed without a failed test (build failure, panic, setup) is a problem of
	// its own. A failed test already has its line above.
	var failedPkgs []string
	for pkg, action := range pkgResult {
		if action == "fail" && !failedTests[pkg] {
			failedPkgs = append(failedPkgs, pkg)
		}
	}
	sort.Strings(failedPkgs)
	for _, pkg := range failedPkgs {
		res.Problems = append(res.Problems, fmt.Sprintf("FAILED  %s: package did not pass (build or setup failure?)", pkg))
	}

	sortedExpected := append([]string(nil), expected...)
	sort.Strings(sortedExpected)
	for _, pkg := range sortedExpected {
		action, ok := pkgResult[pkg]
		switch {
		case !ok || action == "skip":
			res.Problems = append(res.Problems,
				fmt.Sprintf("NEVER RAN %s: has test files but go test reported no result", pkg))
		case testsRun[pkg] == 0:
			res.Problems = append(res.Problems,
				fmt.Sprintf("NEVER RAN %s: has test files but no test ran", pkg))
		}
	}

	for _, key := range list.Keys() {
		if !used[key] {
			res.Warnings = append(res.Warnings,
				fmt.Sprintf("may-skip.txt entry not skipped in this run: %s (line %d)", key, list.Line(key)))
		}
	}
	return res
}
