package daemon

import (
	"os"
	"strings"
	"testing"
	"time"
)

// TestAMessageThatPanicsAnExpressionDoesNotStopTheDaemon: the message goes to the error path with the reason,
// and the route delivers the next one.
func TestAMessageThatPanicsAnExpressionDoesNotStopTheDaemon(t *testing.T) {
	in := newInstance(t, "0")
	in.writeFile(doc{"mapped": doc{"from": "in", "auth": "none", "sinks": []string{"output"}, "error_path": doc{"target": "errors"},
		"steps": []doc{{"translate": doc{"expr": `{"id": body.id, "kinds": [body.lines[kind = "x"].kind]}`}}}}})
	in.start()
	line := doc{"kind": "x"}
	bad := in.send("mapped", doc{"id": "bad", "lines": []any{[]any{line}}})
	in.send("mapped", doc{"id": "next", "lines": []any{line}})
	holds := func(path string, texts ...string) func() bool {
		return func() bool {
			b, _ := os.ReadFile(path)
			for _, text := range texts {
				if !strings.Contains(string(b), text) {
					return false
				}
			}
			return true
		}
	}
	waitFor(t, 10*time.Second, "the next message to be delivered", holds(in.out, `"next"`))
	waitFor(t, 10*time.Second, "the bad message on the error path", holds(in.errs, bad, "expression library panicked"))
	if holds(in.out, `"bad"`)() {
		t.Error("the bad message was delivered too")
	}
}
