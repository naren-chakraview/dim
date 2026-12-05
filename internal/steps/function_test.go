package steps

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/policy"
	"github.com/naren-chakraview/dim/internal/sandbox"
)

// fakeFunctions is a FunctionRuntime with fixed pins and a recorded invoke.
type fakeFunctions struct {
	pins   map[string]string // "route/name" -> hash
	out    json.RawMessage
	err    error
	calls  []sandbox.Call
	header string
	usage  []usageRec
	// successes holds the correlation IDs of successful calls the step recorded.
	successes []string
}

// usageRec is one call the step counted.
type usageRec struct {
	name, hash string
	ok         bool
}

func (f *fakeFunctions) RecordCall(_ context.Context, name, hash string, ok bool) error {
	f.usage = append(f.usage, usageRec{name, hash, ok})
	return nil
}

func (f *fakeFunctions) RecordSuccess(_ context.Context, hash, correlationID string) error {
	f.successes = append(f.successes, correlationID)
	return nil
}

func (f *fakeFunctions) Pin(_ context.Context, route, name string) (string, error) {
	h, ok := f.pins[route+"/"+name]
	if !ok {
		return "", errors.New("not pinned")
	}
	return h, nil
}

func (f *fakeFunctions) Invoke(_ context.Context, c sandbox.Call) (json.RawMessage, error) {
	f.calls = append(f.calls, c)
	return f.out, f.err
}

func (f *fakeFunctions) GrantHeader() string {
	if f.header == "" {
		return "dim-grant"
	}
	return f.header
}

const testHash = "sha256:" + "aa11aa11aa11aa11aa11aa11aa11aa11aa11aa11aa11aa11aa11aa11aa11aa11"

func newFakeFunctions() *fakeFunctions {
	return &fakeFunctions{pins: map[string]string{"invoices/normalise": testHash}, out: json.RawMessage(`{"number":"INV-1"}`)}
}

func fnMessage() *engine.Message {
	return &engine.Message{
		Headers:  map[string]interface{}{"x-trace": "t1"},
		Body:     map[string]interface{}{"number": "INV-0", "amount": 10.0},
		Metadata: engine.Metadata{Route: "invoices", CorrelationID: "corr-1"},
	}
}

// The function's output replaces the body, the module hash is recorded on the message, and the call
// names the pinned module, the route's domain, and the message's correlation ID as its run.
func TestFunctionStepReplacesBodyAndRecordsHash(t *testing.T) {
	fns := newFakeFunctions()
	step, err := NewFunctionStep(context.Background(), fns, "invoices", "finance", config.FunctionStepSpec{Name: "normalise"})
	if err != nil {
		t.Fatal(err)
	}
	out, err := step.Execute(context.Background(), fnMessage())
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if body, _ := out.Body.(map[string]interface{}); body["number"] != "INV-1" {
		t.Fatalf("body = %#v, want the function's output", out.Body)
	}
	if out.Metadata.FunctionHash != testHash {
		t.Fatalf("function hash = %q, want %q", out.Metadata.FunctionHash, testHash)
	}
	c := fns.calls[0]
	if c.ModuleHash != testHash || c.Domain != "finance" || c.RunID != "corr-1" {
		t.Fatalf("call = %+v", c)
	}
	if string(c.Input) != `{"amount":10,"number":"INV-0"}` {
		t.Fatalf("input = %s, want the whole body", c.Input)
	}
}

// An input expression chooses what the function receives.
func TestFunctionStepInputExpression(t *testing.T) {
	fns := newFakeFunctions()
	step, err := NewFunctionStep(context.Background(), fns, "invoices", "finance", config.FunctionStepSpec{Name: "normalise", Input: "$.body.number"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := step.Execute(context.Background(), fnMessage()); err != nil {
		t.Fatal(err)
	}
	if got := string(fns.calls[0].Input); got != `"INV-0"` {
		t.Fatalf("input = %s, want the expression's result", got)
	}
}

// The grant is read from its header, and the header is removed from the output, so a sink never
// receives the grant.
func TestFunctionStepPassesTheGrantAndStripsTheHeader(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	_ = pub
	now := time.Now()
	g, err := policy.Sign(priv, policy.Body{GrantID: "g", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour),
		RunID: "corr-1", Tools: []policy.GrantTool{{Name: "lookup"}}})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(g)
	fns := newFakeFunctions()
	step, _ := NewFunctionStep(context.Background(), fns, "invoices", "finance", config.FunctionStepSpec{Name: "normalise"})
	msg := fnMessage()
	msg.Headers["dim-grant"] = string(raw)
	out, err := step.Execute(context.Background(), msg)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if fns.calls[0].Grant == nil || fns.calls[0].Grant.Body.GrantID != "g" {
		t.Fatalf("grant not passed to the sandbox: %+v", fns.calls[0].Grant)
	}
	if _, present := out.Headers["dim-grant"]; present {
		t.Fatal("the grant header reached the output message")
	}
	if out.Headers["x-trace"] != "t1" {
		t.Fatal("other headers were dropped")
	}
}

// A grant header that does not parse is a permanent failure: retrying the same bytes cannot help.
func TestFunctionStepBadGrantIsPermanent(t *testing.T) {
	fns := newFakeFunctions()
	step, _ := NewFunctionStep(context.Background(), fns, "invoices", "finance", config.FunctionStepSpec{Name: "normalise"})
	msg := fnMessage()
	msg.Headers["dim-grant"] = "not a grant"
	_, err := step.Execute(context.Background(), msg)
	if err == nil || engine.ClassifyError(err) != engine.ErrorTypePermanent || len(fns.calls) != 0 {
		t.Fatalf("err = %v, class = %v, calls = %d; want a permanent refusal with no invoke", err, engine.ClassifyError(err), len(fns.calls))
	}
}

// Each sandbox failure has a class. Deadline and broker failures are transient; a denial or a
// contract violation is permanent.
func TestFunctionErrorClasses(t *testing.T) {
	cases := map[string]struct {
		err  error
		want engine.ErrorType
	}{
		"denied":         {sandbox.ErrDenied, engine.ErrorTypePermanent},
		"input invalid":  {sandbox.ErrInputInvalid, engine.ErrorTypePermanent},
		"output invalid": {sandbox.ErrOutputInvalid, engine.ErrorTypePermanent},
		"trap":           {sandbox.ErrTrap, engine.ErrorTypePermanent},
		"deadline":       {sandbox.ErrDeadline, engine.ErrorTypeTransient},
		"tool failed":    {sandbox.ErrTool, engine.ErrorTypeTransient},
	}
	for name, tc := range cases {
		fns := newFakeFunctions()
		fns.err = tc.err
		step, _ := NewFunctionStep(context.Background(), fns, "invoices", "finance", config.FunctionStepSpec{Name: "normalise"})
		_, err := step.Execute(context.Background(), fnMessage())
		if got := engine.ClassifyError(err); got != tc.want {
			t.Errorf("%s: class = %v, want %v (err %v)", name, got, tc.want, err)
		}
		if !errors.Is(err, tc.err) {
			t.Errorf("%s: the sandbox error is not preserved: %v", name, err)
		}
	}
}

// An unpinned function is refused when the route is built, with the name and route in the error.
func TestFunctionStepRefusedWhenUnpinned(t *testing.T) {
	fns := newFakeFunctions()
	_, err := NewFunctionStep(context.Background(), fns, "invoices", "finance", config.FunctionStepSpec{Name: "missing"})
	if err == nil || !strings.Contains(err.Error(), `"missing"`) || !strings.Contains(err.Error(), "invoices") {
		t.Fatalf("err = %v, want a refusal naming the function and route", err)
	}
}

// A route with a function step cannot be built without a function runtime: the instance has no
// database to hold pins.
func TestFunctionStepNeedsTheInstanceDatabase(t *testing.T) {
	specs := []config.StepSpec{{Function: &config.FunctionStepSpec{Name: "normalise"}}}
	_, _, err := BuildStepsFromSpec(specs, config.NewContractStore(), "invoices", nil)
	if err == nil || !strings.Contains(err.Error(), "instance database") {
		t.Fatalf("err = %v, want a refusal that names the instance database", err)
	}
}

// A bad input expression is refused at build, like a bad translate expression.
func TestFunctionStepRejectsABadInputExpression(t *testing.T) {
	fns := newFakeFunctions()
	_, err := NewFunctionStep(context.Background(), fns, "invoices", "finance", config.FunctionStepSpec{Name: "normalise", Input: "$.(("})
	if err == nil {
		t.Fatal("a broken input expression was accepted")
	}
}

// Every call that reaches the sandbox is counted, with whether it succeeded. A call refused before it
// reaches the sandbox, such as a grant that does not parse, is not counted.
func TestFunctionStepCountsEachCallThatReachesTheSandbox(t *testing.T) {
	fns := newFakeFunctions()
	step, _ := NewFunctionStep(context.Background(), fns, "invoices", "finance", config.FunctionStepSpec{Name: "normalise"})

	if _, err := step.Execute(context.Background(), fnMessage()); err != nil {
		t.Fatal(err)
	}
	fns.err = sandbox.ErrTrap
	if _, err := step.Execute(context.Background(), fnMessage()); err == nil {
		t.Fatal("trapping call succeeded")
	}
	fns.err = nil
	fns.out = json.RawMessage("not json")
	if _, err := step.Execute(context.Background(), fnMessage()); err == nil {
		t.Fatal("non-JSON output was accepted")
	}
	bad := fnMessage()
	bad.Headers["dim-grant"] = "not a grant"
	if _, err := step.Execute(context.Background(), bad); err == nil {
		t.Fatal("unparseable grant was accepted")
	}

	want := []usageRec{{"normalise", testHash, true}, {"normalise", testHash, false}, {"normalise", testHash, false}}
	if len(fns.usage) != len(want) {
		t.Fatalf("usage = %+v, want %+v", fns.usage, want)
	}
	for i := range want {
		if fns.usage[i] != want[i] {
			t.Fatalf("usage[%d] = %+v, want %+v", i, fns.usage[i], want[i])
		}
	}
}

// A successful call is recorded against its correlation ID, which is what a later harness report must
// match. A failed call is not.
func TestFunctionStepRecordsSuccessOnlyForTheCorrelationID(t *testing.T) {
	fns := newFakeFunctions()
	step, _ := NewFunctionStep(context.Background(), fns, "invoices", "finance", config.FunctionStepSpec{Name: "normalise"})
	msg := fnMessage()
	msg.Metadata.CorrelationID = "corr-ok"
	if _, err := step.Execute(context.Background(), msg); err != nil {
		t.Fatal(err)
	}
	fns.err = sandbox.ErrTrap
	bad := fnMessage()
	bad.Metadata.CorrelationID = "corr-failed"
	if _, err := step.Execute(context.Background(), bad); err == nil {
		t.Fatal("trapping call succeeded")
	}
	if len(fns.successes) != 1 || fns.successes[0] != "corr-ok" {
		t.Fatalf("successes = %v, want [corr-ok]", fns.successes)
	}
}
