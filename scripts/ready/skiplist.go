package main

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// SkipFile is the skip list, read from the repository root.
const SkipFile = "scripts/ready/may-skip.txt"

// knownServices are the external services a skipped test may need. Postgres is not one of them:
// a live Postgres test that skips for want of Postgres is never allowed, and the gate requires
// DIM_TEST_DATABASE_URL to be reachable before it runs anything.
var knownServices = map[string]bool{
	"AMQP":       true,
	"Kafka":      true,
	"Apicurio":   true,
	"LocalStack": true,
	"RabbitMQ":   true,
	"Marquez":    true,
	"SFTP":       true,
	"E2E stack":  true, // deploy/docker-compose.e2e.yml, for the live sink tests
}

var (
	issueURL = regexp.MustCompile(`^https://github\.com/naren-chakraview/dim/issues/[0-9]+$`)
	testName = regexp.MustCompile(`^Test[A-Za-z0-9_]*(/\S+)?$`)
)

// SkipEntry is one allowed skip: the test, what it needs, and why it is skipped.
type SkipEntry struct {
	Package string
	Test    string
	Needs   string
	Reason  string
	Line    int
}

// SkipList is the parsed may-skip.txt.
type SkipList struct {
	entries map[string]SkipEntry
	order   []string
}

// SkipKey is the key a skip is looked up by: the package and the full test name, subtests included.
func SkipKey(pkg, test string) string { return pkg + " " + test }

// Has reports whether a skip of this test in this package is allowed.
func (l SkipList) Has(pkg, test string) bool {
	_, ok := l.entries[SkipKey(pkg, test)]
	return ok
}

// Keys returns the entries in file order.
func (l SkipList) Keys() []string { return l.order }

// Line returns the line number of an entry, for messages.
func (l SkipList) Line(key string) int { return l.entries[key].Line }

// ParseSkipList reads may-skip.txt. Each line is:
//
//	package | TestName | needs | reason
//
// needs is one of the known services, or the GitHub issue that tracks the skip. A line that does not
// fit that shape, or a bare test name, is a problem; so is a duplicate line.
func ParseSkipList(r io.Reader) (SkipList, []string) {
	list := SkipList{entries: map[string]SkipEntry{}}
	var problems []string
	sc := bufio.NewScanner(r)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "|")
		if len(fields) != 4 {
			problems = append(problems, fmt.Sprintf("%s:%d: want 4 fields (package | test | needs | reason), got %d",
				SkipFile, lineNo, len(fields)))
			continue
		}
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}
		e := SkipEntry{Package: fields[0], Test: fields[1], Needs: fields[2], Reason: fields[3], Line: lineNo}
		if e.Package == "" || !testName.MatchString(e.Test) {
			problems = append(problems, fmt.Sprintf("%s:%d: a test name (TestX) and a package are required", SkipFile, lineNo))
			continue
		}
		if e.Reason == "" {
			problems = append(problems, fmt.Sprintf("%s:%d: %s has no reason", SkipFile, lineNo, e.Test))
			continue
		}
		if strings.EqualFold(e.Needs, "Postgres") {
			problems = append(problems, fmt.Sprintf("%s:%d: %s: a skip for Postgres is never allowed", SkipFile, lineNo, e.Test))
			continue
		}
		if !knownServices[e.Needs] && !issueURL.MatchString(e.Needs) {
			problems = append(problems, fmt.Sprintf("%s:%d: %s: needs must be a known service or an issue URL, got %q",
				SkipFile, lineNo, e.Test, e.Needs))
			continue
		}
		key := SkipKey(e.Package, e.Test)
		if _, dup := list.entries[key]; dup {
			problems = append(problems, fmt.Sprintf("%s:%d: %s listed twice", SkipFile, lineNo, key))
			continue
		}
		list.entries[key] = e
		list.order = append(list.order, key)
	}
	if err := sc.Err(); err != nil {
		problems = append(problems, fmt.Sprintf("%s: %v", SkipFile, err))
	}
	return list, problems
}
