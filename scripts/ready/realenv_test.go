package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeTree writes files (relative path to body) under dir.
func writeTree(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		writeFile(t, filepath.Join(dir, name), body)
	}
}

// The review check reads the newest review file in a directory and judges it.
func TestReviewProblemsReadsTheDirectory(t *testing.T) {
	dir := t.TempDir()
	if p := reviewProblems(filepath.Join(dir, "missing"), "M11.0", fakeGit{}); len(p) == 0 {
		t.Fatalf("a missing review directory is not a problem")
	}
	if p := reviewProblems(dir, "M11.0", fakeGit{}); len(p) != 1 || !strings.Contains(p[0], "no review file") {
		t.Fatalf("an empty directory: %v", p)
	}
	sha := "0123456789abcdef0123456789abcdef01234567"
	ready := "**Verdict:** Ready\n**Verified at:** " + sha + "\n"
	writeTree(t, dir, map[string]string{"2026-12-25-M11.0.md": ready})
	g := fakeGit{known: map[string]bool{sha: true}}
	if p := reviewProblems(dir, "M11.0", g); len(p) != 0 {
		t.Fatalf("a Ready review at a known commit has problems: %v", p)
	}
	writeTree(t, dir, map[string]string{"2026-12-26-M11.0.md": strings.Replace(ready, "Ready", "Not ready", 1)})
	if p := reviewProblems(dir, "M11.0", g); len(p) != 1 || !strings.Contains(p[0], "2026-12-26-M11.0.md") {
		t.Fatalf("the newest review is not the one judged: %v", p)
	}
}

// A git error while listing deleted tests blocks the review.
func TestDeletedTestsErrorBlocksReview(t *testing.T) {
	sha := "0123456789abcdef0123456789abcdef01234567"
	body := "**Verdict:** Ready\n**Verified at:** " + sha + "\n"
	g := fakeGit{known: map[string]bool{sha: true}, deletedErr: os.ErrPermission}
	p := CheckReview("M11.0", []string{"2026-12-25-M11.0.md"},
		func(string) (string, error) { return body, nil }, g)
	if len(p) != 1 || !strings.Contains(p[0], "cannot list deleted tests") {
		t.Fatalf("a deleted-tests error does not block: %v", p)
	}
}

// Run returns the command's output and exit error.
func TestRealRunReportsOutputAndExit(t *testing.T) {
	out, err := realEnv{}.Run("sh", "-c", "echo hello; exit 3")
	if err == nil || !strings.Contains(out, "hello") {
		t.Fatalf("Run = %q, %v; want output and an exit error", out, err)
	}
	if out, err := (realEnv{}).Run("true"); err != nil || out != "" {
		t.Fatalf("passing command: %q, %v", out, err)
	}
}

// Module reads the module path from go.mod in the working directory.
func TestRealModuleIsTheGoModPath(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{"go.mod": "module example.com/tmpmod\n\ngo 1.26\n"})
	t.Chdir(dir)
	mod, err := realEnv{}.Module()
	if err != nil || mod != "example.com/tmpmod" {
		t.Fatalf("Module = %q, %v", mod, err)
	}
}

// SkipList reads scripts/ready/may-skip.txt, and a missing file is a problem.
func TestRealSkipListReadsTheFile(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if _, probs := (realEnv{}).SkipList(); len(probs) == 0 {
		t.Fatalf("a missing skip list is not a problem")
	}
	writeTree(t, dir, map[string]string{SkipFile: "internal/x | TestA | AMQP | needs a broker\n"})
	list, probs := (realEnv{}).SkipList()
	if len(probs) != 0 || len(list.Keys()) != 1 {
		t.Fatalf("SkipList = %d keys, problems %v", len(list.Keys()), probs)
	}
}

// TestPackages lists the packages that declare tests, and leaves out the rest.
func TestRealTestPackagesFollowTheRules(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod":      "module example.com/tmpmod\n\ngo 1.26\n",
		"a/a.go":      "package a\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
		"b/b.go":      "package b\n",
		"b/b_test.go": "package b\n\nimport \"testing\"\n\nfunc BenchmarkB(b *testing.B) {}\n",
		"c/c.go":      "package c\n",
		"c/c_test.go": "package c\n\nfunc TestC(t *testing.T {\n",
		"d/d.go":      "package d\n",
	})
	t.Chdir(dir)
	got, err := realEnv{}.TestPackages("example.com/tmpmod")
	if err != nil {
		t.Fatalf("TestPackages: %v", err)
	}
	want := "a c"
	if strings.Join(got, " ") != want {
		t.Fatalf("TestPackages = %v, want %s (a declares a test, c does not parse so stays expected; b and d are left out)", got, want)
	}
}

// GoTest runs go test -race -json and returns its stream; a failing test shows in the stream and the error.
func TestRealGoTestReportsFailures(t *testing.T) {
	dir := t.TempDir()
	writeTree(t, dir, map[string]string{
		"go.mod":      "module example.com/tmpmod\n\ngo 1.26\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestFails(t *testing.T) { t.Fatal(\"no\") }\n",
		"a/a.go":      "package a\n",
	})
	t.Chdir(dir)
	stdout, _, err := realEnv{}.GoTest()
	if err == nil || !strings.Contains(stdout, `"Action":"fail"`) {
		t.Fatalf("GoTest: err %v, stream lacks the failure:\n%s", err, stdout)
	}
}

// Postgres answers for the real database, so an unreachable DSN is a problem.
func TestRealPostgresReportsUnreachable(t *testing.T) {
	if p := (realEnv{}).Postgres(""); !strings.Contains(p, "not set") {
		t.Fatalf("empty DSN: %q", p)
	}
	dsn := "postgres://dim_test:x@127.0.0.1:1/dim_test?sslmode=disable&connect_timeout=1"
	if p := (realEnv{}).Postgres(dsn); !strings.Contains(p, "not reachable") {
		t.Fatalf("unreachable DSN: %q", p)
	}
}

// A go list that fails (no module here) is an error, so the test list is not silently empty.
func TestRealTestPackagesReportsGoListFailure(t *testing.T) {
	t.Chdir(t.TempDir())
	if _, err := (realEnv{}).TestPackages("example.com/none"); err == nil {
		t.Fatalf("go list failure is not an error")
	}
}
