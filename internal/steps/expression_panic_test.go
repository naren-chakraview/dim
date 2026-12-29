package steps

import (
	"context"
	"testing"

	"github.com/naren-chakraview/dim/internal/engine"
)

// TestAuthorizeRefusesWhenItsExpressionPanics: the policy would allow the message if it could be evaluated, so
// only the failure can refuse it.
func TestAuthorizeRefusesWhenItsExpressionPanics(t *testing.T) {
	step, err := NewAuthorizeStep("abac", nil, `$count(body.lines[kind = "x"]) >= 0`, "", 30)
	if err != nil {
		t.Fatal(err)
	}
	run := func(lines ...interface{}) (*engine.Message, error) {
		msg := engine.NewMessage(map[string]interface{}{"lines": lines}, "r", "1")
		msg.Metadata.Principal = &engine.Principal{Subject: "s"}
		return step.Execute(context.Background(), msg)
	}
	line := map[string]interface{}{"kind": "x"}
	if out, err := run(line); err != nil || out == nil {
		t.Fatalf("a plain message: %v, %v, want it allowed", out, err)
	}
	if out, err := run([]interface{}{line}); err == nil || out != nil {
		t.Errorf("a message the policy cannot be evaluated on: %v, %v, want a refusal", out, err)
	}
}
