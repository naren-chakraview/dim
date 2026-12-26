package steps

import (
	"context"
	"fmt"

	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/expr"
)

// TranslateStep evaluates a JSONata expression against a message and returns
// a new message with the evaluated result as its body.
// The JSONata context contains the message body, headers, and metadata.
type TranslateStep struct {
	evaluator *expr.Evaluator
}

// NewTranslateStep creates a new translate step from a JSONata expression string.
// The expression is compiled during initialization; compilation errors are returned immediately.
func NewTranslateStep(exprStr string) (*TranslateStep, error) {
	evaluator, err := expr.CompileExpression(exprStr)
	if err != nil {
		return nil, fmt.Errorf("failed to compile JSONata expression: %w", err)
	}

	return &TranslateStep{
		evaluator: evaluator,
	}, nil
}

// Execute evaluates the JSONata expression against the message and returns
// a new message with the result as its body. The headers and metadata are
// preserved from the original message.
// If the expression evaluation fails, an error is returned.
func (t *TranslateStep) Execute(ctx context.Context, msg *engine.Message) (*engine.Message, error) {
	if msg == nil {
		return nil, fmt.Errorf("translate step: message is nil")
	}

	// Build the context object for JSONata evaluation
	// Contains body, headers, and metadata from the message
	context := map[string]interface{}{
		"body":     msg.Body,
		"headers":  msg.Headers,
		"metadata": msg.Metadata,
	}

	// Evaluate the expression
	result, err := t.evaluator.Eval(context)
	if err != nil {
		return nil, fmt.Errorf("translate step: expression evaluation failed: %w", err)
	}

	// Create a new message with the result as the body
	// Copy the original message structure to preserve headers
	newMsg := msg.Copy()
	plainNulls(result)
	newMsg.Body = result

	return newMsg, nil
}

// plainNulls replaces each JSONata null inside a mapped body with nil. The library returns a typed nil
// pointer for null, which marshals as null but which JSON Schema validation refuses. Only the maps and
// lists that hold one are written to, and those are the mapping's own output, never the input message.
func plainNulls(v interface{}) {
	isNull := func(item interface{}) bool {
		p, ok := item.(*interface{})
		return ok && p == nil
	}
	switch c := v.(type) {
	case map[string]interface{}:
		for k, item := range c {
			if isNull(item) {
				c[k] = nil
			}
			plainNulls(item)
		}
	case []interface{}:
		for i, item := range c {
			if isNull(item) {
				c[i] = nil
			}
			plainNulls(item)
		}
	}
}
