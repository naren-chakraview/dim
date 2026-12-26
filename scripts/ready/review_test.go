package main

import (
	"errors"
	"strings"
	"testing"
)

const verifiedSHA = "abcdef1234567"

// fakeGit answers the review rules from fields, so each rule can be set on or off by the test.
type fakeGit struct {
	known      map[string]bool
	changed    []string
	deleted    []string
	changedErr error
	deletedErr error
}

func (f fakeGit) CommitExists(sha string) bool { return f.known[sha] }

func (f fakeGit) ChangedSince(string, []string) ([]string, error) { return f.changed, f.changedErr }

func (f fakeGit) DeletedTestsSince(string) ([]string, error) { return f.deleted, f.deletedErr }

func cleanGit() fakeGit {
	return fakeGit{known: map[string]bool{verifiedSHA: true}}
}

func reviewBody(verdict, verified string) string {
	return "# Review\n\n**Verdict:** " + verdict + "\n**Verified at:** " + verified + "\n"
}

// reads serves review files from a map, so a test controls exactly what the gate sees.
func reads(files map[string]string) func(string) (string, error) {
	return func(name string) (string, error) {
		body, ok := files[name]
		if !ok {
			return "", errors.New("no such file")
		}
		return body, nil
	}
}

func TestReviewReadyAndUnchangedPasses(t *testing.T) {
	name := "2026-12-24-M11.0.md"
	problems := CheckReview("M11.0", []string{name}, reads(map[string]string{name: reviewBody("Ready", verifiedSHA)}), cleanGit())
	if len(problems) != 0 {
		t.Fatalf("clean review has problems: %v", problems)
	}
}

// Switching off the file-presence rule would let a milestone merge with no review.
func TestMissingReviewFileIsNotReady(t *testing.T) {
	problems := CheckReview("M11.0", []string{"README.md"}, reads(nil), cleanGit())
	if !hasProblem(problems, "no review file for M11.0") {
		t.Fatalf("missing review not reported: %v", problems)
	}
}

// Switching off the verdict rule would let a Not ready review pass.
func TestNotReadyVerdictBlocks(t *testing.T) {
	name := "2026-12-24-M11.0.md"
	problems := CheckReview("M11.0", []string{name}, reads(map[string]string{name: reviewBody("Not ready", verifiedSHA)}), cleanGit())
	if !hasProblem(problems, `verdict is "Not ready", not Ready`) {
		t.Fatalf("Not ready verdict not reported: %v", problems)
	}
}

// "Ready with notes" is not "Ready": the verdict must be exactly Ready.
func TestVerdictMustBeExactlyReady(t *testing.T) {
	name := "2026-12-24-M11.0.md"
	problems := CheckReview("M11.0", []string{name}, reads(map[string]string{name: reviewBody("Ready with notes", verifiedSHA)}), cleanGit())
	if !hasProblem(problems, "not Ready") {
		t.Fatalf("qualified verdict accepted: %v", problems)
	}
}

// Switching off the commit rule would let a review with no verified commit pass.
func TestReviewWithNoCommitBlocks(t *testing.T) {
	name := "2026-12-24-M11.0.md"
	body := "**Verdict:** Ready\n"
	problems := CheckReview("M11.0", []string{name}, reads(map[string]string{name: body}), cleanGit())
	if !hasProblem(problems, "no **Verified at:** commit") {
		t.Fatalf("missing commit not reported: %v", problems)
	}
}

// Switching off the unknown-commit rule would let a made-up commit count as unchanged.
func TestUnknownCommitCountsAsChanged(t *testing.T) {
	name := "2026-12-24-M11.0.md"
	problems := CheckReview("M11.0", []string{name}, reads(map[string]string{name: reviewBody("Ready", "1234567")}), cleanGit())
	if !hasProblem(problems, `verified commit "1234567" is unknown`) {
		t.Fatalf("unknown commit not reported: %v", problems)
	}
}

// A ref that is not a hex id is never passed to git, so it cannot be read as an option.
func TestVerifiedValueMustBeAHexCommit(t *testing.T) {
	name := "2026-12-24-M11.0.md"
	problems := CheckReview("M11.0", []string{name}, reads(map[string]string{name: reviewBody("Ready", "--all")}), cleanGit())
	if !hasProblem(problems, "is unknown") {
		t.Fatalf("non-hex ref not reported: %v", problems)
	}
}

// Switching off the behavior-change rule would let code change after the review.
func TestBehaviorChangeSinceVerifiedBlocks(t *testing.T) {
	name := "2026-12-24-M11.0.md"
	g := cleanGit()
	g.changed = []string{"internal/steps/split.go"}
	problems := CheckReview("M11.0", []string{name}, reads(map[string]string{name: reviewBody("Ready", verifiedSHA)}), g)
	if !hasProblem(problems, "behavior changed since verified commit") || !hasProblem(problems, "internal/steps/split.go") {
		t.Fatalf("behavior change not reported: %v", problems)
	}
}

// Switching off the deleted-test rule would let a removed test count as a pass.
func TestDeletedTestFileBlocks(t *testing.T) {
	name := "2026-12-24-M11.0.md"
	g := cleanGit()
	g.deleted = []string{"internal/x/x_test.go"}
	problems := CheckReview("M11.0", []string{name}, reads(map[string]string{name: reviewBody("Ready", verifiedSHA)}), g)
	if !hasProblem(problems, "test file deleted or renamed since verified commit") {
		t.Fatalf("deleted test not reported: %v", problems)
	}
}

func TestDiffErrorIsAProblem(t *testing.T) {
	name := "2026-12-24-M11.0.md"
	g := cleanGit()
	g.changedErr = errors.New("git broke")
	problems := CheckReview("M11.0", []string{name}, reads(map[string]string{name: reviewBody("Ready", verifiedSHA)}), g)
	if !hasProblem(problems, "cannot diff since") {
		t.Fatalf("diff error swallowed: %v", problems)
	}
}

// Switching off the newest-file rule would let an old Ready review cover a new Not ready one.
func TestNewestReviewCounts(t *testing.T) {
	older := "2026-12-20-M11.0.md"
	newer := "2026-12-24-M11.0.md"
	files := map[string]string{
		older: reviewBody("Ready", verifiedSHA),
		newer: reviewBody("Not ready", verifiedSHA),
	}
	problems := CheckReview("M11.0", []string{older, newer}, reads(files), cleanGit())
	if !hasProblem(problems, newer) || hasProblem(problems, older) {
		t.Fatalf("the newest review should decide: %v", problems)
	}
}

// M11.1 must not match a review for M11.10, which ends the same way.
func TestMilestoneNameMatchesWholeIdOnly(t *testing.T) {
	name := "2026-12-24-M11.10.md"
	problems := CheckReview("M11.1", []string{name}, reads(nil), cleanGit())
	if !hasProblem(problems, "no review file for M11.1") {
		t.Fatalf("M11.10 review matched M11.1: %v", problems)
	}
}

func TestInvalidMilestoneIsRejected(t *testing.T) {
	problems := CheckReview("11.0", nil, reads(nil), cleanGit())
	if len(problems) != 1 || !strings.Contains(problems[0], "not a milestone id") {
		t.Fatalf("bad milestone accepted: %v", problems)
	}
}

// The behavior paths must cover the files the plan names; dropping one would let it change unseen.
func TestBehaviorPathsCoverThePlan(t *testing.T) {
	want := []string{"cmd", "internal", "pkg", "schemas", "templates", "domains", "examples", "deploy", "scripts",
		"go.mod", "go.sum", "REVIEW.md", "CLAUDE.md", ".claude", ".github", ".githooks"}
	have := map[string]bool{}
	for _, p := range behaviorPaths {
		have[p] = true
	}
	for _, p := range want {
		if !have[p] {
			t.Errorf("behavior path %q is missing", p)
		}
	}
}

// The verify-milestone skill writes the verified commit in backticks. A correct Ready review in that
// format must pass; before this rule the gate read the backticks as part of the id and refused it.
func TestVerifiedCommitInBackticksIsAccepted(t *testing.T) {
	name := "2026-12-25-M11.0.md"
	body := "**Verdict:** Ready\n**Verified at:** `" + verifiedSHA + "`\n"
	problems := CheckReview("M11.0", []string{name}, reads(map[string]string{name: body}), cleanGit())
	if len(problems) != 0 {
		t.Fatalf("backticked commit refused: %v", problems)
	}
}

// A Windows checkout or editor can leave a review with CRLF line endings. .gitattributes keeps
// checkouts on LF, but a file saved with CRLF must still be read the same way.
func TestReviewWithCRLFLineEndingsIsAccepted(t *testing.T) {
	name := "2026-12-25-M11.0.md"
	body := strings.ReplaceAll(reviewBody("Ready", "`"+verifiedSHA+"`"), "\n", "\r\n")
	problems := CheckReview("M11.0", []string{name}, reads(map[string]string{name: body}), cleanGit())
	if len(problems) != 0 {
		t.Fatalf("CRLF review refused: %v", problems)
	}
}
