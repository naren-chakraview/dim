package steps

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/expr"
)

// AggregateStep collects related messages and emits combined output (M2.1.2, Phase 2)
type AggregateStep struct {
	correlationEvaluator *expr.Evaluator // Compiled correlation key expression
	completionStrategy   string          // "count" or "time_window"
	count                int             // for count strategy
	timeoutMs            int             // for count strategy: fallback timeout
	windowMs             int             // for time_window strategy
	maxMessages          int             // for time_window strategy: safety valve
	outputEvaluator      *expr.Evaluator // Compiled output transformation (optional)
	onNullCorrelation    string          // "error_path" or "skip"

	// State
	groups    map[string]*AggregationGroup
	mu        sync.RWMutex
	timers    map[string]*time.Timer
	drainCaps chan struct{} // Concurrent drain cap (M2.1.2)

	// emit hands a group flushed outside Execute (timeout, window, drain) to the executor. Set once, when the route is built.
	emit engine.EmitFunc
}

// The executor wires emit and calls Drain on shutdown.
var (
	_ engine.Emitter = (*AggregateStep)(nil)
	_ engine.Drainer = (*AggregateStep)(nil)
)

// SetEmit gives the step the executor's emit function. The executor calls it once, when the route is built.
func (as *AggregateStep) SetEmit(emit engine.EmitFunc) {
	as.emit = emit
}

// AggregationGroup tracks messages being aggregated for a correlation key
type AggregationGroup struct {
	CorrelationKey string
	Messages       []*engine.Message
	FirstIngested  time.Time
	LastIngested   time.Time
	Drained        bool // Marked during hot reload drain
}

// AggregateSpec defines aggregator configuration
type AggregateSpec struct {
	CorrelationKey     string `yaml:"correlation_key" json:"correlation_key"`
	CompletionStrategy string `yaml:"completion_strategy" json:"completion_strategy"` // "count" or "time_window"

	// Count strategy
	Count     int `yaml:"count,omitempty" json:"count,omitempty"`
	TimeoutMs int `yaml:"timeout_ms,omitempty" json:"timeout_ms,omitempty"`

	// Time-window strategy
	WindowMs    int `yaml:"window_ms,omitempty" json:"window_ms,omitempty"`
	MaxMessages int `yaml:"max_messages,omitempty" json:"max_messages,omitempty"`

	// Output transformation
	OutputExpr string `yaml:"output_expr,omitempty" json:"output_expr,omitempty"`

	// Error handling
	OnNullCorrelation string `yaml:"on_null_correlation,omitempty" json:"on_null_correlation,omitempty"` // "error_path" default
	OnError           string `yaml:"on_error,omitempty" json:"on_error,omitempty"`
}

// NewAggregateStep creates an aggregator step
func NewAggregateStep(spec *AggregateSpec) (*AggregateStep, error) {
	if spec.CorrelationKey == "" {
		return nil, fmt.Errorf("correlation_key is required")
	}

	if spec.CompletionStrategy != "count" && spec.CompletionStrategy != "time_window" {
		return nil, fmt.Errorf("completion_strategy must be 'count' or 'time_window', got %s", spec.CompletionStrategy)
	}

	if spec.CompletionStrategy == "count" {
		if spec.Count < 1 {
			return nil, fmt.Errorf("count strategy requires count >= 1, got %d", spec.Count)
		}
		// Every count group must have a bound, so a group that never fills still completes (decision D2.2).
		if spec.TimeoutMs < 100 {
			return nil, fmt.Errorf("count strategy requires timeout_ms >= 100, got %d", spec.TimeoutMs)
		}
	} else {
		if spec.WindowMs < 100 {
			return nil, fmt.Errorf("time_window strategy requires window_ms >= 100, got %d", spec.WindowMs)
		}
		if spec.MaxMessages < 1 {
			spec.MaxMessages = 1000 // 1000 default
		}
	}

	if spec.OnNullCorrelation == "" {
		spec.OnNullCorrelation = "error_path"
	}

	// Compile correlation key expression
	correlationEval, err := expr.CompileExpression(spec.CorrelationKey)
	if err != nil {
		return nil, fmt.Errorf("failed to compile correlation_key expression: %w", err)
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

	return &AggregateStep{
		correlationEvaluator: correlationEval,
		completionStrategy:   spec.CompletionStrategy,
		count:                spec.Count,
		timeoutMs:            spec.TimeoutMs,
		windowMs:             spec.WindowMs,
		maxMessages:          spec.MaxMessages,
		outputEvaluator:      outputEval,
		onNullCorrelation:    spec.OnNullCorrelation,
		groups:               make(map[string]*AggregationGroup),
		timers:               make(map[string]*time.Timer),
		drainCaps:            make(chan struct{}, 10), // Max 10 concurrent drains
	}, nil
}

// Execute processes a message through the aggregator
func (as *AggregateStep) Execute(ctx context.Context, msg *engine.Message) (*engine.Message, error) {
	// Evaluate correlation key
	correlationKey, err := as.correlationEvaluator.Eval(msg.Body)
	if err != nil {
		return nil, fmt.Errorf("correlation_key evaluation failed: %w", err)
	}

	// Handle null correlation key
	if correlationKey == nil {
		if as.onNullCorrelation == "error_path" {
			return nil, fmt.Errorf("correlation_key evaluated to null")
		}
		// "skip" — don't aggregate, pass through
		return msg, nil
	}

	keyStr := fmt.Sprintf("%v", correlationKey)

	as.mu.Lock()
	group, exists := as.groups[keyStr]
	if !exists {
		group = &AggregationGroup{
			CorrelationKey: keyStr,
			Messages:       []*engine.Message{},
			FirstIngested:  time.Now().UTC(),
		}
		as.groups[keyStr] = group

		// Start timeout for this group (M2.1.2)
		if as.completionStrategy == "count" {
			timer := time.AfterFunc(time.Duration(as.timeoutMs)*time.Millisecond, func() {
				as.flushGroup(keyStr, "timeout")
			})
			as.timers[keyStr] = timer
		} else {
			timer := time.AfterFunc(time.Duration(as.windowMs)*time.Millisecond, func() {
				as.flushGroup(keyStr, "window_expired")
			})
			as.timers[keyStr] = timer
		}
	}

	group.Messages = append(group.Messages, msg)
	group.LastIngested = time.Now().UTC()

	// Check completion
	shouldFlush := false
	trigger := ""

	if as.completionStrategy == "count" && len(group.Messages) >= as.count {
		shouldFlush = true
		trigger = "count_reached"
	} else if as.completionStrategy == "time_window" && len(group.Messages) >= as.maxMessages {
		shouldFlush = true
		trigger = "max_messages_reached"
	}

	if shouldFlush {
		// Cancel timer and remove group
		if timer, ok := as.timers[keyStr]; ok {
			timer.Stop()
			delete(as.timers, keyStr)
		}
		groupToFlush := as.groups[keyStr]
		delete(as.groups, keyStr)
		as.mu.Unlock()

		return as.buildAggregateOutput(ctx, groupToFlush, trigger)
	}

	as.mu.Unlock()

	// Don't output yet — message is being aggregated
	return nil, nil
}

// flushGroup flushes a group when timeout or window expires
func (as *AggregateStep) flushGroup(keyStr string, trigger string) {
	as.mu.Lock()
	group, exists := as.groups[keyStr]
	if !exists {
		as.mu.Unlock()
		return
	}

	delete(as.groups, keyStr)
	if timer, ok := as.timers[keyStr]; ok {
		timer.Stop()
		delete(as.timers, keyStr)
	}
	as.mu.Unlock()

	as.emitGroup(context.Background(), group, trigger)
}

// emitGroup sends a group that completed outside Execute to the executor. A group whose output cannot be
// built goes to the error path as a summary that names its members.
func (as *AggregateStep) emitGroup(ctx context.Context, group *AggregationGroup, trigger string) {
	if as.emit == nil {
		log.Printf("[ERROR] aggregate group %q completed with no executor attached: %d messages dropped", group.CorrelationKey, len(group.Messages))
		return
	}
	out, err := as.buildAggregateOutput(ctx, group, trigger)
	if err != nil {
		as.emit(ctx, as.groupSummary(group), err)
		return
	}
	as.emit(ctx, out, nil)
}

// groupSummary is the message dead-lettered when a group's output cannot be built. It lists the members.
func (as *AggregateStep) groupSummary(group *AggregationGroup) *engine.Message {
	ids := make([]string, 0, len(group.Messages))
	for _, m := range group.Messages {
		ids = append(ids, m.Metadata.CorrelationID)
	}
	first := group.Messages[0]
	return engine.NewMessage(map[string]interface{}{
		"correlation_key":        group.CorrelationKey,
		"member_correlation_ids": ids,
	}, first.Metadata.Route, first.Metadata.RouteVersion)
}

// buildAggregateOutput constructs the aggregated message
func (as *AggregateStep) buildAggregateOutput(ctx context.Context, group *AggregationGroup, trigger string) (*engine.Message, error) {
	// Build output structure
	msgBodies := make([]interface{}, len(group.Messages))
	for i, msg := range group.Messages {
		msgBodies[i] = map[string]interface{}{
			"body":    msg.Body,
			"headers": msg.Headers,
		}
	}

	output := map[string]interface{}{
		"messages":           msgBodies,
		"correlation_key":    group.CorrelationKey,
		"count":              len(group.Messages),
		"first_ingested":     group.FirstIngested.Format(time.RFC3339),
		"last_ingested":      group.LastIngested.Format(time.RFC3339),
		"completion_trigger": trigger,
	}

	// Apply optional output transformation
	if as.outputEvaluator != nil {
		transformed, err := as.outputEvaluator.Eval(output)
		if err != nil {
			return nil, fmt.Errorf("output_expr transformation failed: %w", err)
		}
		object, ok := transformed.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("output_expr must give an object, got %T", transformed)
		}
		output = object
	}

	// Create output message with lineage to all inputs
	outMsg := engine.NewMessage(output, group.Messages[0].Metadata.Route, group.Messages[0].Metadata.RouteVersion)

	// One output per group completion: the key and the flush time identify it
	outMsg.Metadata.CorrelationID = fmt.Sprintf("%s@%d", group.CorrelationKey, time.Now().UnixNano())
	memberIDs := make([]string, 0, len(group.Messages))
	for _, m := range group.Messages {
		memberIDs = append(memberIDs, m.Metadata.CorrelationID)
	}

	// Preserve first message's subject ID
	if group.Messages[0].Metadata.Principal != nil {
		outMsg.Metadata.Principal = group.Messages[0].Metadata.Principal
	}

	// Add aggregator facet to metadata
	outMsg.Metadata.AggregatorFacet = &AggregatorFacet{
		InputCount:         len(group.Messages),
		CorrelationKey:     group.CorrelationKey,
		CompletionStrategy: as.completionStrategy,
		CompletionTrigger:  trigger,
		MemberIDs:          memberIDs,
	}

	return outMsg, nil
}

// Drain flushes all in-flight groups on hot reload (M2.1.2)
func (as *AggregateStep) Drain(ctx context.Context, timeout time.Duration) error {
	// Acquire drain cap (max 10 concurrent drains)
	select {
	case as.drainCaps <- struct{}{}:
		defer func() { <-as.drainCaps }()
	case <-ctx.Done():
		return ctx.Err()
	}

	deadline := time.Now().Add(timeout)

	for {
		as.mu.Lock()
		if len(as.groups) == 0 {
			as.mu.Unlock()
			return nil
		}

		// Flush all groups
		for keyStr, group := range as.groups {
			if timer, ok := as.timers[keyStr]; ok {
				timer.Stop()
				delete(as.timers, keyStr)
			}
			groupToFlush := group
			delete(as.groups, keyStr)
			as.mu.Unlock()

			as.emitGroup(context.Background(), groupToFlush, "drained")

			as.mu.Lock()
		}

		if len(as.groups) == 0 {
			as.mu.Unlock()
			return nil
		}

		as.mu.Unlock()

		if time.Now().After(deadline) {
			return fmt.Errorf("drain timeout exceeded with %d in-flight groups", len(as.groups))
		}

		time.Sleep(10 * time.Millisecond)
	}
}

// AggregatorFacet captures aggregation metadata for lineage
type AggregatorFacet struct {
	InputCount         int      `json:"input_count"`
	CorrelationKey     string   `json:"correlation_key"`
	CompletionStrategy string   `json:"completion_strategy"`
	CompletionTrigger  string   `json:"completion_trigger"`
	MemberIDs          []string `json:"member_correlation_ids"`
}
