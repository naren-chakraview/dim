package main

import (
	"fmt"
	"os/exec"
	"strings"
)

// gitRepo answers the review rules from the repository the gate runs in.
type gitRepo struct{}

// CommitExists reports whether sha names a commit. Only a hex id is passed to git, so a value that
// starts with "-" cannot be read as an option.
func (gitRepo) CommitExists(sha string) bool {
	if !hexSHARe.MatchString(sha) {
		return false
	}
	return exec.Command("git", "cat-file", "-e", sha+"^{commit}").Run() == nil
}

// ChangedSince compares the working tree with sha, so an uncommitted edit counts. Untracked files
// under paths count too.
func (gitRepo) ChangedSince(sha string, paths []string) ([]string, error) {
	changed, err := gitLines(append([]string{"diff", "--name-only", sha, "--"}, paths...)...)
	if err != nil {
		return nil, err
	}
	untracked, err := gitLines(append([]string{"ls-files", "--others", "--exclude-standard", "--"}, paths...)...)
	if err != nil {
		return nil, err
	}
	return append(changed, untracked...), nil
}

// DeletedTestsSince compares the working tree with sha, so a deletion not yet committed counts.
func (gitRepo) DeletedTestsSince(sha string) ([]string, error) {
	return gitLines("diff", "--name-only", "--no-renames", "--diff-filter=D", sha, "--", "*_test.go")
}

func gitLines(args ...string) ([]string, error) {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	var lines []string
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines, nil
}
