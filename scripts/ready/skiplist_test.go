package main

import (
	"strings"
	"testing"
)

func TestSkipListAcceptsServiceAndIssueLines(t *testing.T) {
	text := `# comment
internal/adapters/amqp | TestAMQPSourceBasic | AMQP | needs a broker
internal/steps | TestSplitIntegration | https://github.com/naren-chakraview/dim/issues/12 | TODO: $root in output expressions
internal/expr | TestJSONataLibrarySpike/function_call_-_length | https://github.com/naren-chakraview/dim/issues/13 | library signature mismatch
`
	list, problems := ParseSkipList(strings.NewReader(text))
	if len(problems) != 0 {
		t.Fatalf("valid list has problems: %v", problems)
	}
	if got := len(list.Keys()); got != 3 {
		t.Fatalf("entries = %d, want 3", got)
	}
	if !list.Has("internal/expr", "TestJSONataLibrarySpike/function_call_-_length") {
		t.Errorf("subtest entry not found")
	}
}

// Switching off the field-count rule would let a bare test name in.
func TestBareTestNameIsRejected(t *testing.T) {
	_, problems := ParseSkipList(strings.NewReader("internal/adapters/amqp | TestAMQPSourceBasic\n"))
	if !hasProblem(problems, "want 4 fields") {
		t.Fatalf("bare test name not rejected: %v", problems)
	}
}

// Switching off the needs check would let any text stand in for a service or an issue.
func TestNeedsMustBeAKnownServiceOrAnIssue(t *testing.T) {
	_, problems := ParseSkipList(strings.NewReader("internal/x | TestA | the weather | reason\n"))
	if !hasProblem(problems, "needs must be a known service or an issue URL") {
		t.Fatalf("unknown needs not rejected: %v", problems)
	}
}

// Switching off the Postgres rule would let a Postgres-missing skip into the list.
func TestPostgresSkipIsNeverAllowed(t *testing.T) {
	for _, needs := range []string{"Postgres", "postgres"} {
		_, problems := ParseSkipList(strings.NewReader("internal/pgstore | TestX | " + needs + " | no DSN\n"))
		if !hasProblem(problems, "a skip for Postgres is never allowed") {
			t.Fatalf("Postgres skip (%s) not rejected: %v", needs, problems)
		}
	}
}

func TestIssueURLMustBeAnIssueOfThisRepository(t *testing.T) {
	_, problems := ParseSkipList(strings.NewReader("internal/x | TestA | https://example.com/issues/1 | reason\n"))
	if !hasProblem(problems, "needs must be a known service or an issue URL") {
		t.Fatalf("foreign URL not rejected: %v", problems)
	}
}

func TestEmptyReasonIsRejected(t *testing.T) {
	_, problems := ParseSkipList(strings.NewReader("internal/x | TestA | AMQP |   \n"))
	if !hasProblem(problems, "has no reason") {
		t.Fatalf("empty reason not rejected: %v", problems)
	}
}

// Switching off the duplicate check would let one skip be listed twice.
func TestDuplicateLineIsRejected(t *testing.T) {
	text := "internal/x | TestA | AMQP | one\ninternal/x | TestA | AMQP | two\n"
	_, problems := ParseSkipList(strings.NewReader(text))
	if !hasProblem(problems, "listed twice") {
		t.Fatalf("duplicate not rejected: %v", problems)
	}
}

func TestTestNameMustLookLikeAGoTest(t *testing.T) {
	_, problems := ParseSkipList(strings.NewReader("internal/x | helper | AMQP | reason\n"))
	if !hasProblem(problems, "a test name (TestX) and a package are required") {
		t.Fatalf("non-test name not rejected: %v", problems)
	}
}
