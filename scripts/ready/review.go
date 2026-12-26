package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// ReviewDir holds the milestone reviews, one file per milestone and date.
const ReviewDir = "design/reviews"

// behaviorPaths are the paths that change what dim does. A milestone's verified commit must still
// match HEAD on these, or the review no longer describes the code (see M11.0 in the plan).
var behaviorPaths = []string{
	"cmd", "internal", "pkg", "schemas", "templates", "domains", "examples", "deploy", "scripts",
	"go.mod", "go.sum", "REVIEW.md", "CLAUDE.md", ".claude", ".github", ".githooks",
}

var (
	milestoneRe = regexp.MustCompile(`^M[0-9]+\.[0-9]+$`)
	verdictRe   = regexp.MustCompile(`(?m)^\*\*Verdict:\*\*[ \t]*(.*?)[ \t]*$`)
	verifiedRe  = regexp.MustCompile(`(?m)^\*\*Verified at:\*\*[ \t]*(\S+)[ \t]*$`)
	hexSHARe    = regexp.MustCompile(`^[0-9a-fA-F]{7,40}$`)
)

// ValidMilestone reports whether s looks like a milestone id, such as M11.0.
func ValidMilestone(s string) bool { return milestoneRe.MatchString(s) }

// Git is the repository queries the review rules need. The real one runs git; tests fake it.
type Git interface {
	// CommitExists reports whether sha names a commit in this repository.
	CommitExists(sha string) bool
	// ChangedSince lists the files under paths that differ from sha, in the working tree.
	ChangedSince(sha string, paths []string) ([]string, error)
	// DeletedTestsSince lists the *_test.go files deleted or renamed since sha, in the working tree.
	DeletedTestsSince(sha string) ([]string, error)
}

// CheckReview applies the -milestone rules. reviewNames are the file names in design/reviews. The
// newest file for the milestone (by its date prefix) is the one that counts. It must say
// "**Verdict:** Ready", name a commit with "**Verified at:**", and show no change to behavior, and no
// deleted or renamed test file, since that commit. An unknown commit counts as changed.
func CheckReview(milestone string, reviewNames []string, read func(name string) (string, error), g Git) []string {
	if !ValidMilestone(milestone) {
		return []string{fmt.Sprintf("-milestone %q is not a milestone id such as M11.0", milestone)}
	}
	suffix := regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}-` + regexp.QuoteMeta(milestone) + `\.md$`)
	var matches []string
	for _, n := range reviewNames {
		if suffix.MatchString(n) {
			matches = append(matches, n)
		}
	}
	if len(matches) == 0 {
		return []string{fmt.Sprintf("no review file for %s: want %s/YYYY-MM-DD-%s.md", milestone, ReviewDir, milestone)}
	}
	sort.Strings(matches)
	newest := matches[len(matches)-1]
	path := ReviewDir + "/" + newest

	body, err := read(newest)
	if err != nil {
		return []string{fmt.Sprintf("%s: cannot read review: %v", path, err)}
	}
	// In the patterns below, $ matches only before \n, so a CRLF file's \r would end up in the values.
	body = strings.ReplaceAll(body, "\r\n", "\n")

	var problems []string
	verdict := ""
	if m := verdictRe.FindStringSubmatch(body); m != nil {
		verdict = m[1]
	}
	switch {
	case verdict == "":
		problems = append(problems, path+": no **Verdict:** line")
	case verdict != "Ready":
		problems = append(problems, fmt.Sprintf("%s: verdict is %q, not Ready", path, verdict))
	}

	m := verifiedRe.FindStringSubmatch(body)
	if m == nil {
		return append(problems, path+": no **Verified at:** commit")
	}
	// The skill writes the commit in backticks, as markdown code; the gate reads the id itself.
	sha := strings.Trim(m[1], "`")
	if !hexSHARe.MatchString(sha) || !g.CommitExists(sha) {
		return append(problems, fmt.Sprintf("%s: verified commit %q is unknown, so it counts as changed", path, sha))
	}

	changed, err := g.ChangedSince(sha, behaviorPaths)
	if err != nil {
		problems = append(problems, fmt.Sprintf("cannot diff since %s: %v", sha, err))
	} else if len(changed) > 0 {
		problems = append(problems, fmt.Sprintf("behavior changed since verified commit %s: %s",
			sha, strings.Join(changed, ", ")))
	}

	deleted, err := g.DeletedTestsSince(sha)
	if err != nil {
		problems = append(problems, fmt.Sprintf("cannot list deleted tests since %s: %v", sha, err))
	} else if len(deleted) > 0 {
		problems = append(problems, fmt.Sprintf("test file deleted or renamed since verified commit %s: %s",
			sha, strings.Join(deleted, ", ")))
	}
	return problems
}

// reviewProblems reads the review files in dir and judges the milestone's newest one.
func reviewProblems(dir, milestone string, g Git) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []string{fmt.Sprintf("cannot read %s: %v", dir, err)}
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	read := func(n string) (string, error) {
		b, err := os.ReadFile(filepath.Join(dir, n))
		return string(b), err
	}
	return CheckReview(milestone, names, read, g)
}
