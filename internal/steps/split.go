package steps

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/blues/jsonata-go"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/expr"
)

// sourcePathRE matches an expression that starts from a plain path into the body, optionally inside
// [ ], such as body.line_items or [body.line_items.{...}]. Group 1 is the path.
var sourcePathRE = regexp.MustCompile(`^\s*\[?\s*(body(?:\.[A-Za-z_][A-Za-z0-9_]*)+)`)

// SplitStep splits one message into many by evaluating an array expression (M2.2.2, Phase 2)
type SplitStep struct {
	splitEvaluator  *expr.Evaluator // Compiled split expression
	outputEvaluator *expr.Evaluator // Compiled output transformation (optional)
	onNonArray      string          // "error_path" or "skip"
	sourcePath      []string        // keys from the body to the array, when the expression starts with a plain path
}

// SplitSpec defines splitter configuration
type SplitSpec struct {
	Expr       string `yaml:"expr" json:"expr"`                                     // JSONata expression producing array (required)
	OutputExpr string `yaml:"output_expr,omitempty" json:"output_expr,omitempty"`   // Optional output transformation
	OnNonArray string `yaml:"on_non_array,omitempty" json:"on_non_array,omitempty"` // "error_path" (default) or "skip"
	OnError    string `yaml:"on_error,omitempty" json:"on_error,omitempty"`         // Error handling
}

// NewSplitStep creates a splitter step
func NewSplitStep(spec *SplitSpec) (*SplitStep, error) {
	if spec.Expr == "" {
		return nil, fmt.Errorf("expr is required")
	}

	if spec.OnNonArray == "" {
		spec.OnNonArray = "error_path"
	}

	if spec.OnNonArray != "error_path" && spec.OnNonArray != "skip" {
		return nil, fmt.Errorf("on_non_array must be 'error_path' or 'skip', got %s", spec.OnNonArray)
	}

	// Compile split expression
	splitEval, err := expr.CompileExpression(spec.Expr)
	if err != nil {
		return nil, fmt.Errorf("failed to compile split expression: %w", err)
	}

	// Compile optional output expression
	var outputEval *expr.Evaluator
	if spec.OutputExpr != "" {
		var err error
		outputEval, err = expr.CompileExpression(spec.OutputExpr)
		if err != nil {
			return nil, fmt.Errorf("failed to compile output_expr expression: %w", err)
		}
	}

	var sourcePath []string
	if m := sourcePathRE.FindStringSubmatch(spec.Expr); m != nil {
		sourcePath = strings.Split(m[1], ".")[1:]
	}

	return &SplitStep{
		splitEvaluator:  splitEval,
		outputEvaluator: outputEval,
		onNonArray:      spec.OnNonArray,
		sourcePath:      sourcePath,
	}, nil
}

// Execute processes a message through the splitter
// Returns a list of output messages (one per array element)
// Note: In a real pipeline, these would be queued to output channels
func (ss *SplitStep) Execute(ctx context.Context, msg *engine.Message) ([]*engine.Message, error) {
	// Build the context object for expression evaluation
	// Contains body, headers, and metadata from the message
	evalContext := map[string]interface{}{
		"body":     msg.Body,
		"headers":  msg.Headers,
		"metadata": msg.Metadata,
	}

	// Evaluate split expression
	result, err := ss.splitEvaluator.Eval(evalContext)
	if err != nil {
		if !errors.Is(err, jsonata.ErrUndefined) {
			return nil, fmt.Errorf("split expression evaluation failed: %w", err)
		}
		result = nil // the path matched no value; the source check below decides what that means
	}

	// JSONata gives an empty array no value, the same as a missing field, so it cannot tell them apart.
	// The source path can: an empty array is a valid input with zero outputs, and a missing field is a
	// non-array, handled as null below.
	if ss.sourcePath != nil {
		switch ss.sourceState(msg.Body) {
		case sourceEmpty:
			return []*engine.Message{}, nil
		case sourceMissing:
			result = nil
		}
	}

	// Handle non-array results
	if result == nil {
		if ss.onNonArray == "error_path" {
			return nil, fmt.Errorf("split expression evaluated to null: its source path is missing from the message")
		}
		// "skip" — no outputs
		return []*engine.Message{}, nil
	}

	// Convert to slice if it's an array
	arrayElements, ok := result.([]interface{})
	if !ok {
		if ss.onNonArray == "error_path" {
			return nil, fmt.Errorf("split expression must produce array, got %T (a path that maps over a one-element array gives one value; wrap the expression in [ ])", result)
		}
		// "skip" — no outputs
		return []*engine.Message{}, nil
	}

	// Empty array produces no outputs
	if len(arrayElements) == 0 {
		return []*engine.Message{}, nil
	}

	// Create output message for each array element
	outputs := make([]*engine.Message, 0, len(arrayElements))

	for index, element := range arrayElements {
		// Apply optional output transformation
		outputValue := element
		if ss.outputEvaluator != nil {
			// Build context for output transformation (element is the body, original context preserved)
			outputContext := map[string]interface{}{
				"body":     element,
				"headers":  msg.Headers,
				"metadata": msg.Metadata,
			}
			transformed, err := ss.outputEvaluator.Eval(outputContext)
			if err != nil {
				return nil, fmt.Errorf("output_expr transformation failed at index %d: %w", index, err)
			}
			outputValue = transformed
		}

		// Create output message
		outMsg := engine.NewMessage(outputValue, msg.Metadata.Route, msg.Metadata.RouteVersion)

		// Preserve input metadata
		outMsg.Metadata.CorrelationID = msg.Metadata.CorrelationID // Share correlation ID
		outMsg.Metadata.Principal = msg.Metadata.Principal
		outMsg.Metadata.ContractVersion = msg.Metadata.ContractVersion

		// Add splitter facet to metadata
		outMsg.Metadata.SplitterFacet = &SplitterFacet{
			SplitExpr:     "expr", // In production, would store the actual expression string
			TotalElements: len(arrayElements),
			ElementIndex:  index,
			SplitTrigger:  "array_produced",
		}

		// Preserve input subject ID
		if msg.Metadata.Principal != nil {
			outMsg.Metadata.Principal = msg.Metadata.Principal
		}

		outputs = append(outputs, outMsg)
	}

	return outputs, nil
}

type sourceKind int

const (
	sourcePresent sourceKind = iota
	sourceEmpty              // the path leads to an empty array
	sourceMissing            // the path leads nowhere
)

// sourceState walks the source path through the message body.
func (ss *SplitStep) sourceState(body interface{}) sourceKind {
	cur := body
	for _, key := range ss.sourcePath {
		m, ok := cur.(map[string]interface{})
		if !ok {
			return sourceMissing
		}
		if cur, ok = m[key]; !ok {
			return sourceMissing
		}
	}
	if list, ok := cur.([]interface{}); ok && len(list) == 0 {
		return sourceEmpty
	}
	return sourcePresent
}

// splitFanOut runs a SplitStep inside the executor. The executor sees a fan-out step, so it calls
// ExecuteFanOut; Execute is never used on a route.
type splitFanOut struct {
	split *SplitStep
}

var _ engine.FanOutStep = (*splitFanOut)(nil)

// AsEngineStep wraps a split step for a route. Its children are run through the rest of the route.
func (ss *SplitStep) AsEngineStep() engine.Step {
	return &splitFanOut{split: ss}
}

// Execute refuses: a split produces many messages, and only ExecuteFanOut can return them.
func (f *splitFanOut) Execute(ctx context.Context, msg *engine.Message) (*engine.Message, error) {
	return nil, fmt.Errorf("split produces many messages; the executor must call ExecuteFanOut")
}

// ExecuteFanOut returns one message per array element.
func (f *splitFanOut) ExecuteFanOut(ctx context.Context, msg *engine.Message) ([]*engine.Message, error) {
	return f.split.Execute(ctx, msg)
}

// SplitterFacet captures split metadata for lineage (inverse of AggregatorFacet)
type SplitterFacet struct {
	SplitExpr     string `json:"split_expr"`
	TotalElements int    `json:"total_elements"`
	ElementIndex  int    `json:"element_index"`
	SplitTrigger  string `json:"split_trigger"` // "array_produced" or "empty_array"
}
