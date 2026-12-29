package expr

import (
	"strings"
	"testing"
)

// nestedList is a body on which jsonata-go v1.5.4 panics when an expression filters the list by a field.
func nestedList() interface{} {
	return map[string]interface{}{"lines": []interface{}{[]interface{}{map[string]interface{}{"kind": "x"}}}}
}

// TestAPanicInTheLibraryIsAnError: a sender chooses the input, so a panic in the library must not leave Eval.
func TestAPanicInTheLibraryIsAnError(t *testing.T) {
	ev, err := CompileExpression(`lines[kind = "x"].kind`)
	if err != nil {
		t.Fatal(err)
	}
	out, err := ev.Eval(nestedList())
	if err == nil || !strings.Contains(err.Error(), "expression library panicked") {
		t.Errorf("Eval = %v, %v, want an error that says the library panicked", out, err)
	}
	if out != nil {
		t.Errorf("Eval gave %v with its error, want nothing", out)
	}
	// The same evaluator still works on the next message.
	out, err = ev.Eval(map[string]interface{}{"lines": []interface{}{map[string]interface{}{"kind": "x"}}})
	if err != nil || out != "x" {
		t.Errorf("the next Eval = %v, %v, want x", out, err)
	}
}
