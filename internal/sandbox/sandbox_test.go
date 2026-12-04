package sandbox

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/functions"
	"github.com/naren-chakraview/dim/internal/policy"
)

// sampleInvoice is valid against invoice.v1. counter.wat embeds the same document.
const sampleInvoice = `{"source":{"system":"test","id":"inv-1"},"number":"INV-0","status":"open",` +
	`"issue_date":"2026-12-01","due_date":null,"currency":"USD","customer":{"system":"test","id":"cus-1","name":"Acme"},` +
	`"lines":[],"subtotal_minor":0,"tax_minor":0,"total_minor":0,"amount_paid_minor":0,"amount_due_minor":0}`

// fixture loads a reviewed .wasm, and refuses it unless its hash is the one recorded for it.
func fixture(t testing.TB, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name+".wasm"))
	if err != nil {
		t.Fatal(err)
	}
	want := pinnedHash(t, name+".wasm")
	sum := sha256.Sum256(b)
	if got := hex.EncodeToString(sum[:]); got != want {
		t.Fatalf("%s.wasm does not match fixtures.sha256 (got %s, want %s): rebuild with scripts/build-sandbox-fixtures.sh", name, got, want)
	}
	return b
}

func pinnedHash(t testing.TB, file string) string {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", "fixtures.sha256"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 2 && fields[1] == file {
			return fields[0]
		}
	}
	t.Fatalf("%s has no pinned hash in fixtures.sha256", file)
	return ""
}

// memSource serves functions by module hash.
type memSource struct{ fns map[string]Function }

func (m memSource) Function(_ context.Context, hash string) (Function, error) {
	f, ok := m.fns[hash]
	if !ok {
		return Function{}, errors.New("no such module")
	}
	return f, nil
}

func manifestFor(name string) *functions.Manifest {
	return &functions.Manifest{Name: name, Version: "1.0.0", Description: name, Input: "invoice.v1", Output: "invoice.v1",
		SideEffects: "pure", RiskClass: "low", Scope: "run"}
}

// fakeBroker records calls and returns a fixed result.
type fakeBroker struct {
	mu    sync.Mutex
	calls []string
	res   json.RawMessage
}

func (b *fakeBroker) Call(_ context.Context, tool string, args json.RawMessage) (json.RawMessage, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.calls = append(b.calls, tool+" "+string(args))
	return b.res, nil
}

func (b *fakeBroker) count() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.calls)
}

// newEngine builds an engine over the named fixtures. Each fixture is registered under its file
// name; the module hash is the sha256 of its bytes.
func newEngine(t testing.TB, cfg Config, broker ToolBroker, names ...string) (*Engine, map[string]string) {
	t.Helper()
	src := memSource{fns: map[string]Function{}}
	hashes := map[string]string{}
	for _, n := range names {
		b := fixture(t, n)
		sum := sha256.Sum256(b)
		h := "sha256:" + hex.EncodeToString(sum[:])
		src.fns[h] = Function{Module: b, Manifest: manifestFor(n)}
		hashes[n] = h
	}
	if cfg.Deadline == 0 {
		cfg.Deadline = 2 * time.Second
	}
	if cfg.MemoryMB == 0 {
		cfg.MemoryMB = 16
	}
	if cfg.Concurrency == 0 {
		cfg.Concurrency = 8
	}
	if cfg.PolicyTrust == nil {
		cfg.PolicyTrust, _ = functions.ParseTrust("none")
	}
	e, err := New(context.Background(), cfg, src, broker)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { e.Close(context.Background()) })
	return e, hashes
}

// The reviewed fixtures are the bytes the tests run. A fixture that changed without its hash
// being updated is refused here, before any test relies on it.
func TestFixturesAreTheReviewedBuilds(t *testing.T) {
	for _, n := range []string{"echo", "counter", "loop", "grow", "imports_fs", "imports_clock", "call_tool"} {
		fixture(t, n)
	}
}

// The ABI round trip: input goes in through alloc and memory, and the output comes back, unchanged.
func TestABIEchoesTheInputThroughGuestMemory(t *testing.T) {
	e, h := newEngine(t, Config{}, nil, "echo")
	out, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h["echo"], Input: json.RawMessage(sampleInvoice)})
	if err != nil {
		t.Fatalf("invoke: %v", err)
	}
	if string(out) != sampleInvoice {
		t.Fatalf("echo returned %s, want the input", out)
	}
}

// Adversarial 1: no state survives between calls. The same function, called again, starts from its
// initial state: the counter in the module reads 1 on every call, not 1, 2, 3.
func TestNoStateBetweenCalls(t *testing.T) {
	e, h := newEngine(t, Config{}, nil, "counter")
	for i := 0; i < 3; i++ {
		out, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h["counter"], Input: json.RawMessage(sampleInvoice)})
		if err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
		if !strings.Contains(string(out), `"number":"INV-1"`) {
			t.Fatalf("call %d saw state from an earlier call: %s", i, out)
		}
	}
}

// Adversarial 2a: a module that imports what the sandbox does not provide is refused at
// instantiation, not run with a silent no-op.
func TestImportsTheSandboxDoesNotProvideAreRefused(t *testing.T) {
	e, h := newEngine(t, Config{}, nil, "imports_fs", "imports_clock")
	for _, name := range []string{"imports_fs", "imports_clock"} {
		_, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h[name], Input: json.RawMessage(sampleInvoice)})
		if !errors.Is(err, ErrInstantiate) {
			t.Fatalf("%s: err = %v, want ErrInstantiate", name, err)
		}
	}
}

// Adversarial 2b: with no grant, a call_tool is denied, and the broker is never reached.
func TestCallToolWithoutGrantIsDenied(t *testing.T) {
	broker := &fakeBroker{res: json.RawMessage(sampleInvoice)}
	e, h := newEngine(t, Config{Ceiling: policy.NewCeiling("lookup")}, broker, "call_tool")
	_, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h["call_tool"], Input: json.RawMessage(sampleInvoice), RunID: "r1"})
	if !errors.Is(err, ErrDenied) {
		t.Fatalf("err = %v, want ErrDenied", err)
	}
	if broker.count() != 0 {
		t.Fatalf("broker reached without a grant: %v", broker.calls)
	}
}

// A grant that names the tool, from a trusted key, inside the ceiling, lets the call through once.
// The broker receives the call's arguments, and the result becomes the function's output.
func TestCallToolWithAGrantReachesTheBroker(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	trust, _ := functions.ParseTrust("ed25519:" + base64.StdEncoding.EncodeToString(pub))
	broker := &fakeBroker{res: json.RawMessage(sampleInvoice)}
	e, h := newEngine(t, Config{Ceiling: policy.NewCeiling("lookup"), PolicyTrust: trust}, broker, "call_tool")
	now := time.Now()
	g, err := policy.Sign(priv, policy.Body{GrantID: "g", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour),
		RunID: "r1", Tools: []policy.GrantTool{{Name: "lookup"}}})
	if err != nil {
		t.Fatal(err)
	}
	out, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h["call_tool"], Input: json.RawMessage(sampleInvoice), RunID: "r1", Grant: &g})
	if err != nil {
		t.Fatalf("granted call: %v", err)
	}
	if string(out) != sampleInvoice {
		t.Fatalf("output = %s", out)
	}
	if broker.count() != 1 || broker.calls[0] != "lookup {}" {
		t.Fatalf("broker calls = %v, want one call to lookup with {}", broker.calls)
	}
}

// A grant for the tool is not enough if the instance ceiling does not include it.
func TestCallToolOutsideTheCeilingIsDeniedEvenWithAGrant(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	trust, _ := functions.ParseTrust("ed25519:" + base64.StdEncoding.EncodeToString(pub))
	broker := &fakeBroker{res: json.RawMessage(sampleInvoice)}
	e, h := newEngine(t, Config{Ceiling: policy.NewCeiling("something_else"), PolicyTrust: trust}, broker, "call_tool")
	now := time.Now()
	g, _ := policy.Sign(priv, policy.Body{GrantID: "g", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour),
		RunID: "r1", Tools: []policy.GrantTool{{Name: "lookup"}}})
	_, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h["call_tool"], Input: json.RawMessage(sampleInvoice), RunID: "r1", Grant: &g})
	if !errors.Is(err, ErrDenied) || broker.count() != 0 {
		t.Fatalf("err = %v, broker calls = %v; want a denial and no broker call", err, broker.calls)
	}
}

// Adversarial 3: an infinite loop is stopped at its deadline, and a concurrent call completes.
func TestDeadlineStopsAnInfiniteLoopWithoutStoppingOthers(t *testing.T) {
	e, h := newEngine(t, Config{Deadline: 300 * time.Millisecond}, nil, "loop", "echo")
	done := make(chan error, 1)
	start := time.Now()
	go func() {
		_, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h["loop"], Input: json.RawMessage(sampleInvoice)})
		done <- err
	}()
	time.Sleep(50 * time.Millisecond)

	out, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h["echo"], Input: json.RawMessage(sampleInvoice)})
	if err != nil || string(out) != sampleInvoice {
		t.Fatalf("concurrent call during the loop: %v", err)
	}

	err = <-done
	if !errors.Is(err, ErrDeadline) {
		t.Fatalf("loop: err = %v, want ErrDeadline", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("loop was not stopped promptly: %v", elapsed)
	}
}

// Adversarial 4: a memory bomb is stopped at the instance cap, and a concurrent call completes.
func TestMemoryCapStopsAMemoryBombWithoutStoppingOthers(t *testing.T) {
	e, h := newEngine(t, Config{MemoryMB: 4}, nil, "grow", "echo")
	done := make(chan error, 1)
	go func() {
		_, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h["grow"], Input: json.RawMessage(sampleInvoice)})
		done <- err
	}()
	out, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h["echo"], Input: json.RawMessage(sampleInvoice)})
	if err != nil || string(out) != sampleInvoice {
		t.Fatalf("concurrent call during the bomb: %v", err)
	}
	if err := <-done; !errors.Is(err, ErrTrap) {
		t.Fatalf("bomb: err = %v, want ErrTrap (growth refused at the cap)", err)
	}
}

// Input is checked against the manifest's schema before any instance is created.
func TestInputIsValidatedBeforeTheModuleRuns(t *testing.T) {
	e, h := newEngine(t, Config{}, nil, "echo")
	_, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h["echo"], Input: json.RawMessage(`{"not":"an invoice"}`)})
	if !errors.Is(err, ErrInputInvalid) {
		t.Fatalf("err = %v, want ErrInputInvalid", err)
	}
}

// The concurrency cap is per domain: a second call waits for a slot, and gives up at its deadline.
func TestConcurrencyCapWaitsThenTimesOut(t *testing.T) {
	e, h := newEngine(t, Config{Concurrency: 1, Deadline: 2 * time.Second}, nil, "loop", "echo")
	loopCtx, stopLoop := context.WithCancel(context.Background())
	defer stopLoop()
	go e.Invoke(loopCtx, Call{Domain: "d", ModuleHash: h["loop"], Input: json.RawMessage(sampleInvoice)})
	time.Sleep(30 * time.Millisecond)
	// The waiting call has its own, shorter deadline: it gives up waiting for the slot.
	waitCtx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	_, err := e.Invoke(waitCtx, Call{Domain: "d", ModuleHash: h["echo"], Input: json.RawMessage(sampleInvoice)})
	if !errors.Is(err, ErrDeadline) {
		t.Fatalf("second call in a full domain: err = %v, want ErrDeadline", err)
	}
	out, err := e.Invoke(context.Background(), Call{Domain: "other", ModuleHash: h["echo"], Input: json.RawMessage(sampleInvoice)})
	if err != nil || string(out) != sampleInvoice {
		t.Fatalf("another domain was blocked: %v", err)
	}
	stopLoop()
}

func TestConfigFromEnvDefaultsAndRejections(t *testing.T) {
	cfg, err := ConfigFromEnv(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Deadline != 2*time.Second || cfg.MemoryMB != 16 || cfg.InstantiateBudget != time.Millisecond || cfg.Concurrency != 8 {
		t.Fatalf("defaults = %+v", cfg)
	}
	if cfg.Pages() != 256 {
		t.Fatalf("16 MB = %d pages, want 256", cfg.Pages())
	}
	if cfg.Ceiling.Allows("anything") {
		t.Fatal("unset ceiling allows a tool")
	}
	env := map[string]string{DeadlineEnv: "500", MemoryEnv: "32", DeadlineEnv + "_": ""}
	cfg, err = ConfigFromEnv(func(k string) string { return env[k] })
	if err != nil || cfg.Deadline != 500*time.Millisecond || cfg.MemoryMB != 32 {
		t.Fatalf("configured = %+v, %v", cfg, err)
	}
	for _, bad := range []map[string]string{
		{DeadlineEnv: "0"}, {DeadlineEnv: "soon"}, {MemoryEnv: "4096"}, {ConcurrencyEnv: "-1"}, {PolicyTrustEnv: "rsa:x"},
	} {
		if _, err := ConfigFromEnv(func(k string) string { return bad[k] }); err == nil {
			t.Errorf("accepted %v", bad)
		}
	}
}
