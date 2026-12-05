package steps

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/policy"
	"github.com/naren-chakraview/dim/internal/sandbox"
)

// FunctionRuntime is what a function step needs from the instance: the module a route pins for a
// function name, the sandbox that runs it, and the header that carries a run's grant.
type FunctionRuntime interface {
	Pin(ctx context.Context, route, name string) (string, error)
	Invoke(ctx context.Context, call sandbox.Call) (json.RawMessage, error)
	GrantHeader() string
	// RecordCall counts one call that reached the sandbox. It is metadata only.
	RecordCall(ctx context.Context, name, moduleHash string, ok bool) error
	// RecordSuccess notes a successful call for its correlation ID, so a later harness report can
	// be checked against it.
	RecordSuccess(ctx context.Context, moduleHash, correlationID string) error
}

// UnpinnedError is the refusal for a function name the route does not pin. The file path and the
// management API both return it, so a route is refused with the same words wherever it arrives.
func UnpinnedError(route, name string) error {
	return fmt.Errorf("function %q is not pinned for route %q: pin it before the route uses it", name, route)
}

// FunctionStep runs a pinned registry function on each message. The function's output replaces the
// body, and the module hash is recorded on the message as its lineage. The pin is resolved when the
// step is built, so a route runs one module version until it is rebuilt.
type FunctionStep struct {
	fns        FunctionRuntime
	domain     string
	moduleHash string
	name       string
	grantHdr   string
	input      *TranslateStep // nil: the input is the whole body
}

// NewFunctionStep builds a function step for route. It refuses a name the route does not pin, and an
// input expression that does not compile.
func NewFunctionStep(ctx context.Context, fns FunctionRuntime, route, domain string, spec config.FunctionStepSpec) (*FunctionStep, error) {
	if spec.Name == "" {
		return nil, fmt.Errorf("function step needs a name")
	}
	hash, err := fns.Pin(ctx, route, spec.Name)
	if err != nil {
		return nil, UnpinnedError(route, spec.Name)
	}
	header := spec.GrantHeader
	if header == "" {
		header = fns.GrantHeader()
	}
	s := &FunctionStep{fns: fns, domain: domain, moduleHash: hash, name: spec.Name, grantHdr: header}
	if spec.Input != "" {
		in, err := NewTranslateStep(spec.Input)
		if err != nil {
			return nil, fmt.Errorf("function %q input expression: %w", spec.Name, err)
		}
		s.input = in
	}
	return s, nil
}

// Execute runs the function on msg. A failure is a *FunctionError, classed for the retry policy.
func (s *FunctionStep) Execute(ctx context.Context, msg *engine.Message) (*engine.Message, error) {
	if msg == nil {
		return nil, fmt.Errorf("function step: message is nil")
	}

	// The input: the whole body, or the input expression's result.
	inMsg := msg
	if s.input != nil {
		mapped, err := s.input.Execute(ctx, msg)
		if err != nil {
			return nil, permanentFunctionError(fmt.Errorf("input expression: %w", err))
		}
		inMsg = mapped
	}
	input, err := json.Marshal(inMsg.Body)
	if err != nil {
		return nil, permanentFunctionError(fmt.Errorf("encode input: %w", err))
	}

	// The grant, if the message carries one. The header is removed from the output either way.
	var grant *policy.Grant
	if raw, ok := msg.Headers[s.grantHdr]; ok {
		str, isStr := raw.(string)
		if !isStr {
			return nil, permanentFunctionError(fmt.Errorf("grant header %q is not a string", s.grantHdr))
		}
		g, err := policy.Parse([]byte(str))
		if err != nil {
			return nil, permanentFunctionError(fmt.Errorf("grant header %q does not parse", s.grantHdr))
		}
		grant = &g
	}

	out, err := s.fns.Invoke(ctx, sandbox.Call{
		Domain:     s.domain,
		ModuleHash: s.moduleHash,
		RunID:      msg.Metadata.CorrelationID,
		Input:      input,
		Grant:      grant,
	})
	if err != nil {
		s.count(ctx, false, msg.Metadata.CorrelationID)
		return nil, functionFailure(err)
	}
	var body interface{}
	if err := json.Unmarshal(out, &body); err != nil {
		s.count(ctx, false, msg.Metadata.CorrelationID)
		return nil, permanentFunctionError(fmt.Errorf("function output is not JSON: %w", err))
	}
	s.count(ctx, true, msg.Metadata.CorrelationID)

	next := msg.Copy()
	delete(next.Headers, s.grantHdr)
	next.Body = body
	next.Metadata.FunctionHash = s.moduleHash
	return next, nil
}

// count records one call that reached the sandbox, and for a success, the correlation ID it ran
// under. A failed count is logged, not returned: the message's outcome does not depend on the
// counter.
func (s *FunctionStep) count(ctx context.Context, ok bool, correlationID string) {
	if err := s.fns.RecordCall(ctx, s.name, s.moduleHash, ok); err != nil {
		log.Printf("[WARN] function %q: usage not recorded: %v", s.name, err)
	}
	if ok {
		if err := s.fns.RecordSuccess(ctx, s.moduleHash, correlationID); err != nil {
			log.Printf("[WARN] function %q: success not recorded (correlation_id=%s): %v", s.name, correlationID, err)
		}
	}
}

// FunctionError is a function step's failure. Transient failures may succeed on retry.
type FunctionError struct {
	Err       error
	transient bool
}

func (e *FunctionError) Error() string { return fmt.Sprintf("function step: %v", e.Err) }
func (e *FunctionError) Unwrap() error { return e.Err }

// Transient reports whether the executor may retry the step. The engine's classifier reads it.
func (e *FunctionError) Transient() bool { return e.transient }

func permanentFunctionError(err error) error {
	return &FunctionError{Err: err}
}

// functionFailure classes a sandbox failure. A deadline and a failed tool call can succeed later;
// every other sandbox failure repeats for the same input.
func functionFailure(err error) error {
	transient := errors.Is(err, sandbox.ErrDeadline) || errors.Is(err, sandbox.ErrTool)
	return &FunctionError{Err: err, transient: transient}
}
