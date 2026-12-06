package engine

import (
	"context"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/naren-chakraview/dim/internal/observability"
	"github.com/naren-chakraview/dim/internal/tenant"
)

// Step is the interface that all pipeline steps must implement.
// A step receives a message, performs an operation (filter, translate, route, etc.),
// and returns either a transformed message or an error.
type Step interface {
	// Execute processes a message through this step.
	// It returns the (possibly modified) message to pass downstream,
	// or an error if the step fails.
	// If the step needs to drop a message (e.g., filter predicate fails),
	// it returns nil as the message and no error.
	Execute(ctx context.Context, msg *Message) (*Message, error)
}

// FanOutStep is a step that turns one message into several. Each returned message is run through the
// steps after this one, and each reaches the output (or the error path) on its own. An empty result
// drops the message. The executor gives each child its own correlation ID, <parent>#<index>, and sets
// ParentCorrelationID. A FanOutStep is also a Step: its Execute is not used by the executor.
type FanOutStep interface {
	ExecuteFanOut(ctx context.Context, msg *Message) ([]*Message, error)
}

// RetryPolicy defines retry behavior for failed steps
type RetryPolicy struct {
	MaxAttempts int // Maximum number of retry attempts (>= 1)
	BackoffMs   int // Base backoff in milliseconds (>= 0, default 1000)
	JitterMs    int // Jitter range in milliseconds (>= 0, default 100)
}

// Executor is a configurable-worker message processor that runs messages through a pipeline of steps.
// It reads from an input channel, applies each configured step in order,
// and sends results to an output channel.
// Supports 1 to N workers for concurrent processing (M0.2+).
// Supports configurable retry logic with exponential backoff (M0.2.2+).
// Supports distributed tracing with OpenTelemetry (M0.5.1+).
// MessageObserver receives the outcome of each message an executor processes.
// The viewer implements it so the studio can show live route state.
type MessageObserver interface {
	RecordMessage(correlationID string, latency time.Duration, success bool)
}

type Executor struct {
	// name is a diagnostic identifier for this executor
	name string

	// observer, if set, is told the outcome of every processed message
	observer MessageObserver

	// inputCh receives messages to process
	inputCh *Channel

	// outputCh receives successfully processed messages
	outputCh *Channel

	// steps are applied to each message in order
	steps []Step

	// errorCh receives messages that fail processing
	// nil if error handling is not configured for this executor
	errorCh *Channel

	// stepNames maps step index to step type name (e.g., "filter", "translate")
	// Used for generating informative dead-letter envelopes
	// If empty, step types are inferred (or set to "unknown")
	stepNames []string

	// numWorkers is the number of concurrent workers (default 1)
	// M0.1 compatible: 1 worker runs serially
	// M0.2+: configurable 1-N workers for concurrent processing
	numWorkers int

	// retryPolicy defines retry behavior for transient errors (M0.2.2+)
	// nil means no retry (MaxAttempts = 1, fail-fast behavior)
	retryPolicy *RetryPolicy

	// tracingProvider enables distributed tracing (M0.5.1+)
	// nil if tracing is not configured
	tracingProvider *observability.TracingProvider

	// rateLimiter enforces per-domain rate limits (M3.4+)
	// nil if tenant isolation is not configured
	rateLimiter *tenant.MessageRateLimiter

	// slotManager manages per-domain worker slot allocation (M3.4+)
	// nil if tenant isolation is not configured
	slotManager *tenant.WorkerSlotManager

	// domain is the tenant domain for this executor's messages (M3.4+)
	// empty string if not using tenant isolation
	domain string

	// inFlightCount tracks active messages across all workers
	// Incremented on message receipt, decremented on completion
	inFlightCount int32
}

// NewExecutor creates a new single-worker executor (backward compatible with M0.1).
// inputCh and outputCh must not be nil; errorCh may be nil (errors are logged but not sent anywhere).
func NewExecutor(name string, inputCh, outputCh *Channel, steps []Step) *Executor {
	return NewExecutorWithStepNames(name, inputCh, outputCh, nil, steps, nil)
}

// NewExecutorWithErrorChannel creates an executor with an error channel for failed messages.
func NewExecutorWithErrorChannel(name string, inputCh, outputCh, errorCh *Channel, steps []Step) *Executor {
	return NewExecutorWithStepNames(name, inputCh, outputCh, errorCh, steps, nil)
}

// NewExecutorWithStepNames creates an executor with explicit step type names.
// stepNames maps step indices to their type names (e.g., "filter", "translate").
// If stepNames is nil or has fewer entries than steps, missing entries are inferred or set to "unknown".
func NewExecutorWithStepNames(name string, inputCh, outputCh, errorCh *Channel, steps []Step, stepNames []string) *Executor {
	return NewExecutorWithWorkers(name, inputCh, outputCh, errorCh, steps, stepNames, 1)
}

// NewExecutorWithWorkers creates an executor with configurable worker count (M0.2+).
// numWorkers must be >= 1; defaults to 1 if invalid (backward compatible).
// Workers share the steps slice (read-only) and coordinate via inputCh and outputCh.
func NewExecutorWithWorkers(name string, inputCh, outputCh, errorCh *Channel, steps []Step, stepNames []string, numWorkers int) *Executor {
	return NewExecutorWithRetry(name, inputCh, outputCh, errorCh, steps, stepNames, numWorkers, nil)
}

// NewExecutorWithRetry creates an executor with retry policy support (M0.2.2+).
// retryPolicy may be nil (no retry, MaxAttempts=1).
// retryPolicy fields: MaxAttempts (>= 1), BackoffMs (default 1000), JitterMs (default 100)
// numWorkers must be >= 1; defaults to 1 if invalid (backward compatible).
func NewExecutorWithRetry(name string, inputCh, outputCh, errorCh *Channel, steps []Step, stepNames []string, numWorkers int, retryPolicy *RetryPolicy) *Executor {
	return NewExecutorWithTracing(name, inputCh, outputCh, errorCh, steps, stepNames, numWorkers, retryPolicy, nil)
}

// NewExecutorWithTracing creates an executor with tracing support (M0.5.1+).
// tracingProvider may be nil (no tracing).
func NewExecutorWithTracing(name string, inputCh, outputCh, errorCh *Channel, steps []Step, stepNames []string, numWorkers int, retryPolicy *RetryPolicy, tracingProvider *observability.TracingProvider) *Executor {
	return NewExecutorWithTenantLimiting(name, inputCh, outputCh, errorCh, steps, stepNames, numWorkers, retryPolicy, tracingProvider, nil, nil, "")
}

// NewExecutorWithTenantLimiting creates an executor with multi-tenant isolation (M3.4+).
// rateLimiter, slotManager, and domain may be nil/"" if tenant isolation is not configured.
func NewExecutorWithTenantLimiting(name string, inputCh, outputCh, errorCh *Channel, steps []Step, stepNames []string, numWorkers int, retryPolicy *RetryPolicy, tracingProvider *observability.TracingProvider, rateLimiter *tenant.MessageRateLimiter, slotManager *tenant.WorkerSlotManager, domain string) *Executor {
	if numWorkers < 1 {
		numWorkers = 1
	}

	names := make([]string, len(steps))

	// Populate from provided stepNames
	for i := 0; i < len(steps) && i < len(stepNames); i++ {
		names[i] = stepNames[i]
	}

	// Fill missing entries with inferred types
	for i := len(stepNames); i < len(steps); i++ {
		names[i] = inferStepType(steps[i])
	}

	// Normalize retry policy: nil or invalid defaults to no retry
	normalizedPolicy := normalizeRetryPolicy(retryPolicy)

	return &Executor{
		name:            name,
		inputCh:         inputCh,
		outputCh:        outputCh,
		steps:           steps,
		errorCh:         errorCh,
		stepNames:       names,
		numWorkers:      numWorkers,
		retryPolicy:     normalizedPolicy,
		tracingProvider: tracingProvider,
		rateLimiter:     rateLimiter,
		slotManager:     slotManager,
		domain:          domain,
	}
}

// normalizeRetryPolicy ensures retry policy has valid defaults
// nil policy returns nil (no retry)
// policy with MaxAttempts < 1 is treated as no retry (returns nil)
// policy with BackoffMs < 0 defaults to 1000ms
// policy with JitterMs < 0 defaults to 100ms
func normalizeRetryPolicy(policy *RetryPolicy) *RetryPolicy {
	if policy == nil {
		return nil
	}

	// No retry if max attempts < 1
	if policy.MaxAttempts < 1 {
		return nil
	}

	// Set defaults for backoff and jitter
	backoffMs := policy.BackoffMs
	if backoffMs <= 0 {
		backoffMs = 1000 // Default 1 second
	}

	jitterMs := policy.JitterMs
	if jitterMs < 0 {
		jitterMs = 100 // Default 100ms jitter
	}

	return &RetryPolicy{
		MaxAttempts: policy.MaxAttempts,
		BackoffMs:   backoffMs,
		JitterMs:    jitterMs,
	}
}

// inferStepType attempts to infer the step type from the step's concrete type.
// Returns "unknown" if the type cannot be determined.
func inferStepType(step Step) string {
	// Try to extract a meaningful type name from the type string
	// e.g., "*steps.FilterStep" -> "filter", "*steps.TranslateStep" -> "translate"
	// For now, just return "unknown" as a safe default for Phase 0
	// In M0.2+ this can be enhanced with actual type introspection
	_ = fmt.Sprintf("%T", step) // inspect type, but defer parsing to future work

	return "unknown"
}

// Run starts the executor's worker pool.
// It spawns numWorkers goroutines that concurrently read messages from inputCh,
// process them through the configured steps, and send results to outputCh or errorCh.
//
// Lifecycle:
// 1. Spawn N worker goroutines
// 2. Each worker reads from inputCh until closed
// 3. On context cancel: stop accepting new messages, wait for workers to finish (30s timeout)
// 4. Return nil on successful shutdown, error on timeout or internal error
//
// Backpressure: Handled by inputCh buffer size (bounded, FIFO fairness).
// Message ordering: Preserved at channel level; workers process in parallel but dequeue FIFO.
func (e *Executor) Run(ctx context.Context) error {
	log.Printf("[DEBUG] Executor %q starting with %d workers", e.name, e.numWorkers)

	var wg sync.WaitGroup
	wg.Add(e.numWorkers)

	// Spawn worker goroutines
	for workerID := 1; workerID <= e.numWorkers; workerID++ {
		go e.worker(ctx, workerID, &wg)
	}

	// Wait for all workers to finish
	wg.Wait()

	// After all workers exit, wait for in-flight messages to complete
	deadline := time.Now().Add(30 * time.Second)
	for {
		inFlight := int(atomic.LoadInt32(&e.inFlightCount))
		if inFlight == 0 {
			log.Printf("[DEBUG] Executor %q shutdown complete, all workers exited", e.name)
			return nil
		}

		if time.Now().After(deadline) {
			return fmt.Errorf("executor %q graceful shutdown timeout: %d messages still in flight", e.name, inFlight)
		}

		time.Sleep(10 * time.Millisecond)
	}
}

// worker is the main loop for a single worker goroutine.
// It reads messages from inputCh, processes them, and sends to output/error channels.
// Exits when inputCh is closed (receives nil).
// M0.5.1+: Records distributed tracing spans for message processing
func (e *Executor) worker(ctx context.Context, workerID int, wg *sync.WaitGroup) {
	defer func() {
		log.Printf("[DEBUG] Executor %q worker %d exiting", e.name, workerID)
		wg.Done()
	}()

	log.Printf("[DEBUG] Executor %q worker %d started", e.name, workerID)

	for {
		// Read a message from the input channel
		msg, err := e.inputCh.Recv(ctx)
		if err != nil {
			// Context cancelled or channel error; exit gracefully
			log.Printf("[DEBUG] Executor %q worker %d recv error: %v", e.name, workerID, err)
			return
		}

		// If the channel is closed, msg is nil; exit gracefully
		if msg == nil {
			return
		}

		// Process message within a closure so defers execute per-iteration, not per-function
		e.processMessageIteration(ctx, workerID, msg)
	}
}

// processMessageIteration processes a single message with proper defer handling.
// Defers in this function execute after each message, not when worker() returns.
func (e *Executor) processMessageIteration(ctx context.Context, workerID int, msg *Message) {
	// Increment in-flight counter
	atomic.AddInt32(&e.inFlightCount, 1)

	// Apply tenant rate limiting (M3.4+)
	if e.rateLimiter != nil {
		allowed, rate := e.rateLimiter.AllowMessage(e.domain)
		if !allowed {
			log.Printf("[DEBUG] Executor %q domain %q rate limited (current: %.2f msgs/sec)", e.name, e.domain, rate)
			// Decrement in-flight for re-queued message
			atomic.AddInt32(&e.inFlightCount, -1)
			// Re-queue message for later processing
			if err := e.inputCh.Send(ctx, msg); err != nil {
				log.Printf("[ERROR] Executor %q failed to re-queue rate-limited message: %v", e.name, err)
				return
			}
			return
		}
	}

	// Acquire worker slot for domain (M3.4+)
	slotAcquired := true
	if e.slotManager != nil {
		slotAcquired = e.slotManager.AcquireSlot(e.domain)
		if !slotAcquired {
			log.Printf("[DEBUG] Executor %q domain %q no available worker slots, queueing", e.name, e.domain)
			// Decrement in-flight for re-queued message
			atomic.AddInt32(&e.inFlightCount, -1)
			// Re-queue message for later processing
			if err := e.inputCh.Send(ctx, msg); err != nil {
				log.Printf("[ERROR] Executor %q failed to re-queue message waiting for slot: %v", e.name, err)
				return
			}
			return
		}
	}

	// Release slot when done (M3.4+)
	defer func() {
		if slotAcquired && e.slotManager != nil {
			e.slotManager.ReleaseSlot(e.domain)
		}
	}()

	// Defer decrement of in-flight counter
	defer atomic.AddInt32(&e.inFlightCount, -1)

	// Start message processing span for tracing
	var msgSpan *observability.Span
	if e.tracingProvider != nil {
		principal := convertPrincipal(msg.Metadata.Principal)
		ctx, msgSpan = e.tracingProvider.StartMessageSpan(
			ctx,
			msg.Metadata.Route,
			msg.Metadata.RouteVersion,
			msg.Metadata.CorrelationID,
			msg.Metadata.ContractVersion,
			principal,
		)
	}

	// Process the message through all steps
	processStart := time.Now()
	outcomes := e.runSteps(ctx, msg, 0)

	// A message that fans out is one observed message: it succeeds only if no child failed.
	succeeded := true
	delivered := false
	var firstErr error
	for _, o := range outcomes {
		if o.err != nil {
			succeeded = false
			if firstErr == nil {
				firstErr = o.err
			}
		}
		if o.result != nil {
			delivered = true
		}
	}
	if e.observer != nil {
		// A message a filter drops is processed without error, so it counts as success.
		e.observer.RecordMessage(msg.Metadata.CorrelationID, time.Since(processStart), succeeded)
	}

	if msgSpan != nil {
		e.tracingProvider.RecordMessageComplete(msgSpan, succeeded && delivered, firstErr)
	}

	for _, o := range outcomes {
		if o.err != nil {
			e.sendDeadLetter(ctx, workerID, o)
			continue
		}
		// A dropped message (e.g., a filter rejection) is not sent to output
		if o.result == nil {
			continue
		}
		// Send successful result to output. ExecutedBy names this route, so a sink that
		// cannot deliver it can send it to this route's error path (M7.1).
		o.result.Metadata.ExecutedBy = e.name
		if err := e.outputCh.Send(ctx, o.result); err != nil {
			log.Printf("[DEBUG] Executor %q worker %d output send failed: %v", e.name, workerID, err)
		}
	}
}

// sendDeadLetter sends a failed outcome to the error channel as a dead-letter envelope, when one is configured.
func (e *Executor) sendDeadLetter(ctx context.Context, workerID int, o stepOutcome) {
	if e.errorCh == nil {
		return
	}
	stepType := "unknown"
	if o.failedStep >= 0 && o.failedStep < len(e.stepNames) {
		stepType = e.stepNames[o.failedStep]
	}

	// Extract retry attempt count and original error
	retryAttempt := 0
	actualErr := o.err
	if see, ok := o.err.(*stepExecutionError); ok {
		retryAttempt = see.retryAttempt
		actualErr = see.originalError
	}

	in := o.input
	envelope := NewDeadLetterEnvelopeWithRetryAttempt(in, actualErr, o.failedStep, stepType, retryAttempt)
	envelopeMsg := &Message{
		Headers: make(map[string]interface{}),
		Body:    envelope,
		Metadata: Metadata{
			CorrelationID:   in.Metadata.CorrelationID,
			IngestedAt:      in.Metadata.IngestedAt,
			Route:           in.Metadata.Route,
			RouteVersion:    in.Metadata.RouteVersion,
			ContractVersion: in.Metadata.ContractVersion,
			Stage:           "error_path",
			Principal:       in.Metadata.Principal,
		},
	}

	if sendErr := e.errorCh.Send(ctx, envelopeMsg); sendErr != nil {
		log.Printf("[DEBUG] Executor %q worker %d error send failed: %v", e.name, workerID, sendErr)
	}
}

// stepExecutionError wraps an error with retry attempt tracking
// This is used to pass retry attempt count from executeStepWithRetry to error handling
type stepExecutionError struct {
	originalError error
	retryAttempt  int
	stepIndex     int
}

// Error implements the error interface
func (see *stepExecutionError) Error() string {
	return see.originalError.Error()
}

// Unwrap returns the underlying error
func (see *stepExecutionError) Unwrap() error {
	return see.originalError
}

// ProcessMessageAll processes one message through all configured steps and returns every message it
// delivers: one for a plain route, one per child for a fan-out step, none if a step drops it.
// The first failure is returned as the error.
func (e *Executor) ProcessMessageAll(ctx context.Context, msg *Message) ([]*Message, error) {
	var out []*Message
	var firstErr error
	for _, o := range e.runSteps(ctx, msg, 0) {
		if o.err != nil {
			if firstErr == nil {
				firstErr = o.err
			}
			continue
		}
		if o.result != nil {
			out = append(out, o.result)
		}
	}
	return out, firstErr
}

// ProcessMessage processes a single message through all configured steps.
// This is useful for testing individual message processing without running the full loop.
// Returns the final message (nil if a step drops it) or an error if any step fails.
// A message that fans out to several outputs is an error here; use ProcessMessageAll.
func (e *Executor) ProcessMessage(ctx context.Context, msg *Message) (*Message, error) {
	outs, err := e.ProcessMessageAll(ctx, msg)
	if err != nil {
		return nil, err
	}
	if len(outs) > 1 {
		return nil, fmt.Errorf("message produced %d outputs; use ProcessMessageAll", len(outs))
	}
	if len(outs) == 0 {
		return nil, nil
	}
	return outs[0], nil
}

// InFlightCount returns the number of messages currently being processed across all workers.
func (e *Executor) InFlightCount() int {
	return int(atomic.LoadInt32(&e.inFlightCount))
}

// GetInputChannel returns the executor's input channel.
// Used for routing messages from a source to this executor.
// GetOutputChannel returns the channel this executor sends results to. A reload
// reuses it, so the new generation feeds the same sink.
func (e *Executor) GetOutputChannel() *Channel {
	return e.outputCh
}

// GetErrorChannel returns the channel dead-letter envelopes go to, or nil if the
// route has no error path.
func (e *Executor) GetErrorChannel() *Channel {
	return e.errorCh
}

// SetObserver sets the observer told the outcome of each processed message.
// Call it before the executor runs.
func (e *Executor) SetObserver(o MessageObserver) {
	e.observer = o
}

func (e *Executor) GetInputChannel() *Channel {
	return e.inputCh
}

// GetDomain returns the tenant domain for this executor (M3.4+)
func (e *Executor) GetDomain() string {
	return e.domain
}

// retryCall runs call, retrying transient failures as the retry policy allows. It returns the call's
// value, the final error (a *stepExecutionError unless the context was cancelled), and the retry count.
func retryCall[T any](e *Executor, ctx context.Context, call func() (T, error)) (T, error, int) {
	var zero T
	maxAttempts := 1 // Default: no retry
	if e.retryPolicy != nil && e.retryPolicy.MaxAttempts > 1 {
		maxAttempts = e.retryPolicy.MaxAttempts
	}

	backoffMs := 1000
	jitterMs := 100
	if e.retryPolicy != nil {
		backoffMs = e.retryPolicy.BackoffMs
		jitterMs = e.retryPolicy.JitterMs
	}

	var lastErr error
	var retryAttempts int

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		select {
		case <-ctx.Done():
			return zero, ctx.Err(), retryAttempts
		default:
		}

		result, err := call()
		if err == nil {
			return result, nil, retryAttempts
		}

		errType := ClassifyError(err)
		if attempt > 1 || maxAttempts > 1 {
			log.Printf("[DEBUG] Executor %q step execution attempt %d/%d failed (error type: %s): %v",
				e.name, attempt, maxAttempts, errType, err)
		}

		if errType == ErrorTypePermanent {
			return zero, &stepExecutionError{originalError: err, retryAttempt: retryAttempts}, retryAttempts
		}

		lastErr = err
		if attempt == maxAttempts {
			break
		}

		backoff := CalculateBackoff(attempt, backoffMs, jitterMs)
		log.Printf("[DEBUG] Executor %q backing off for %v before retry attempt %d/%d",
			e.name, backoff, attempt+1, maxAttempts)

		select {
		case <-ctx.Done():
			return zero, ctx.Err(), retryAttempts
		case <-time.After(backoff):
			retryAttempts++
		}
	}

	if lastErr == nil {
		lastErr = fmt.Errorf("step execution failed after %d attempts", maxAttempts)
	}
	return zero, &stepExecutionError{originalError: lastErr, retryAttempt: retryAttempts}, retryAttempts
}

// stepOutcome is the final state of one message that left a step chain. It is delivered (result set),
// dropped (result and err both nil), or failed (err set, with failedStep the index of the step that failed).
// input is the message the chain started with: the parent for a plain route, the child for a fan-out child.
type stepOutcome struct {
	input      *Message
	result     *Message
	err        error
	failedStep int
}

// runSteps applies the steps from index start to msg, retrying transient failures. A fan-out step's
// children each continue through the steps after it, so runSteps returns one outcome per message that
// leaves the chain, in array order.
// M0.5.1+: Records step execution spans for distributed tracing.
func (e *Executor) runSteps(ctx context.Context, msg *Message, start int) []stepOutcome {
	current := msg

	for i := start; i < len(e.steps); i++ {
		step := e.steps[i]
		stepStartTime := time.Now()

		var result *Message
		var children []*Message
		var err error
		fan, isFan := step.(FanOutStep)
		if isFan {
			children, err, _ = retryCall(e, ctx, func() ([]*Message, error) { return fan.ExecuteFanOut(ctx, current) })
		} else {
			result, err, _ = retryCall(e, ctx, func() (*Message, error) { return step.Execute(ctx, current) })
		}

		stepDuration := time.Since(stepStartTime)
		stepSuccess := err == nil && (result != nil || children != nil)

		if e.tracingProvider != nil {
			stepType := "unknown"
			if i < len(e.stepNames) {
				stepType = e.stepNames[i]
			}
			stepName := fmt.Sprintf("%s_%d", stepType, i)
			e.tracingProvider.RecordStepExecution(ctx, i, stepType, stepName, stepDuration, stepSuccess, err)
		}

		if err != nil {
			if see, ok := err.(*stepExecutionError); ok {
				see.stepIndex = i
				return []stepOutcome{{input: msg, err: see, failedStep: i}}
			}
			return []stepOutcome{{input: msg, err: fmt.Errorf("step %d in executor %q failed: %w", i, e.name, err), failedStep: i}}
		}

		if isFan {
			outcomes := make([]stepOutcome, 0, len(children))
			for n, child := range children {
				if child == nil {
					outcomes = append(outcomes, stepOutcome{input: msg, failedStep: i,
						err: fmt.Errorf("step %d in executor %q returned a nil fan-out message", i, e.name)})
					continue
				}
				child.Metadata.ParentCorrelationID = current.Metadata.CorrelationID
				child.Metadata.CorrelationID = fmt.Sprintf("%s#%d", current.Metadata.CorrelationID, n)
				outcomes = append(outcomes, e.runSteps(ctx, child, i+1)...)
			}
			return outcomes
		}

		// A step that returns nil (e.g., filter rejection) drops the message
		if result == nil {
			return []stepOutcome{{input: msg, failedStep: -1}}
		}

		current = result
	}

	return []stepOutcome{{input: msg, result: current, failedStep: -1}}
}

// convertPrincipal converts engine.Principal to observability.Principal
// Returns nil if the input principal is nil
func convertPrincipal(p *Principal) *observability.Principal {
	if p == nil {
		return nil
	}
	return &observability.Principal{
		Subject: p.Subject,
		Roles:   p.Roles,
	}
}
