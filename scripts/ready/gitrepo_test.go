package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitIn runs git in dir and fails the test on error. Commits are made with a fixed identity so the
// test does not depend on the machine's git config.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=test", "-c", "user.email=test@example.invalid",
		"-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// newRepo makes a repository with one commit that holds a behavior file and a test file, and returns
// the commit id. The test runs inside it, because gitRepo queries the repository of the working directory.
func newRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	gitIn(t, dir, "init", "-q")
	writeFile(t, filepath.Join(dir, "internal", "x", "x.go"), "package x\n")
	writeFile(t, filepath.Join(dir, "internal", "x", "x_test.go"), "package x\n")
	writeFile(t, filepath.Join(dir, "docs", "note.md"), "note\n")
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-q", "-m", "base")
	return gitIn(t, dir, "rev-parse", "HEAD")
}

// Switching off the commit check would let a made-up id count as known.
func TestGitCommitExists(t *testing.T) {
	sha := newRepo(t)
	g := gitRepo{}
	if !g.CommitExists(sha) {
		t.Errorf("the base commit is not found")
	}
	if g.CommitExists("1234567") {
		t.Errorf("an unknown commit is found")
	}
	if g.CommitExists("--all") {
		t.Errorf("a value that is not a hex id reaches git")
	}
}

// Switching off the working-tree diff would let an edit after the review pass; switching off the
// untracked list would let a new file under internal/ pass.
func TestGitChangedSince(t *testing.T) {
	sha := newRepo(t)
	dir, _ := os.Getwd()
	g := gitRepo{}

	changed, err := g.ChangedSince(sha, behaviorPaths)
	if err != nil || len(changed) != 0 {
		t.Fatalf("clean tree: changed=%v err=%v", changed, err)
	}

	writeFile(t, filepath.Join(dir, "internal", "x", "x.go"), "package x // edited\n")
	changed, _ = g.ChangedSince(sha, behaviorPaths)
	if !contains(changed, "internal/x/x.go") {
		t.Errorf("an uncommitted edit is not reported: %v", changed)
	}

	writeFile(t, filepath.Join(dir, "internal", "x", "new.go"), "package x\n")
	changed, _ = g.ChangedSince(sha, behaviorPaths)
	if !contains(changed, "internal/x/new.go") {
		t.Errorf("an untracked file is not reported: %v", changed)
	}

	// A docs-only change is not behavior.
	writeFile(t, filepath.Join(dir, "docs", "note.md"), "changed\n")
	changed, _ = g.ChangedSince(sha, behaviorPaths)
	if contains(changed, "docs/note.md") {
		t.Errorf("a documentation change counts as behavior: %v", changed)
	}
}

// Switching off the deleted-test check would let a removed test count as a pass. A deletion that is
// not committed must count too.
func TestGitDeletedTestsSince(t *testing.T) {
	sha := newRepo(t)
	dir, _ := os.Getwd()
	g := gitRepo{}

	deleted, err := g.DeletedTestsSince(sha)
	if err != nil || len(deleted) != 0 {
		t.Fatalf("no deletion: deleted=%v err=%v", deleted, err)
	}

	if err := os.Remove(filepath.Join(dir, "internal", "x", "x_test.go")); err != nil {
		t.Fatal(err)
	}
	deleted, _ = g.DeletedTestsSince(sha)
	if !contains(deleted, "internal/x/x_test.go") {
		t.Errorf("an uncommitted test deletion is not reported: %v", deleted)
	}
}

// A rename counts as a deletion of the test file: the old name is gone.
func TestGitRenamedTestCountsAsDeleted(t *testing.T) {
	sha := newRepo(t)
	dir, _ := os.Getwd()
	gitIn(t, dir, "mv", "internal/x/x_test.go", "internal/x/y_test.go")
	gitIn(t, dir, "commit", "-q", "-m", "rename")
	deleted, err := gitRepo{}.DeletedTestsSince(sha)
	if err != nil || !contains(deleted, "internal/x/x_test.go") {
		t.Errorf("renamed test not reported as deleted: %v err=%v", deleted, err)
	}
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
