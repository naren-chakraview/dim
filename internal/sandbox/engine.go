package sandbox

import (
	"bytes"
	"container/list"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/naren-chakraview/dim/internal/functions"
	"github.com/naren-chakraview/dim/internal/policy"
	"github.com/naren-chakraview/dim/schemas"
	"github.com/santhosh-tekuri/jsonschema/v5"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

// Errors Invoke returns. Callers test them with errors.Is.
var (
	ErrDenied         = errors.New("tool call denied")
	ErrDeadline       = errors.New("call exceeded its deadline")
	ErrTrap           = errors.New("function trapped")
	ErrInstantiate    = errors.New("module could not be instantiated (it imports something the sandbox does not provide)")
	ErrABI            = errors.New("module does not implement the function interface (alloc, invoke, memory)")
	ErrInputInvalid   = errors.New("input does not match the manifest's input schema")
	ErrOutputInvalid  = errors.New("output does not match the manifest's output schema")
	ErrOutputTooLarge = errors.New("output exceeds the output cap")
	ErrInputTooLarge  = errors.New("input exceeds the input cap")
	ErrTool           = errors.New("tool failed")
)

// Function is a stored, admitted function as the engine needs it.
type Function struct {
	Module   []byte
	Manifest *functions.Manifest
}

// Source supplies functions by module hash. The registry implements it.
type Source interface {
	Function(ctx context.Context, moduleHash string) (Function, error)
}

// ToolBroker performs an allowed tool call. It is reached only after the grant and ceiling pass.
type ToolBroker interface {
	Call(ctx context.Context, tool string, args json.RawMessage) (json.RawMessage, error)
}

// RecordReader reads records the instance has kept. It returns the body of each record with the
// schema and ID. The registry's store implements it; an engine with none refuses get_record.
type RecordReader interface {
	RecordBodies(ctx context.Context, schema, recordID string) ([]json.RawMessage, error)
}

// ReservedTool is the host function a grant names for reading records. It cannot be reached
// through call_tool: the store is read only by dim.get_record, which takes its own arguments.
const ReservedTool = "get_record"

// Option configures an engine at construction.
type Option func(*Engine)

// WithRecords gives the engine a record store for dim.get_record.
func WithRecords(r RecordReader) Option {
	return func(e *Engine) { e.records = r }
}

// Call is one invocation.
type Call struct {
	Domain     string          // concurrency is capped per domain
	ModuleHash string          // sha256:<hex>
	RunID      string          // the run the grant must name
	Input      json.RawMessage // JSON, validated against the manifest's input schema
	Grant      *policy.Grant   // nil when the call needs no tools
}

// Engine runs functions. It is safe for concurrent use.
type Engine struct {
	cfg     Config
	rt      wazero.Runtime
	source  Source
	broker  ToolBroker
	records RecordReader
	now     func() time.Time

	mu      sync.Mutex
	cache   map[string]*list.Element // module hash -> element holding *cacheEntry
	lru     *list.List
	sems    map[string]chan struct{}
	schemas map[string]*jsonschema.Schema
}

type cacheEntry struct {
	hash     string
	compiled wazero.CompiledModule
}

type callKey struct{}

// callState is what the host function needs from the call that is running.
type callState struct {
	call Call
	deny error // set by call_tool when a call is refused; Invoke returns it
	tool error // set by call_tool when the broker failed
}

// New starts an engine with cfg. broker may be nil: then every allowed tool call fails.
func New(ctx context.Context, cfg Config, source Source, broker ToolBroker, opts ...Option) (*Engine, error) {
	rc := wazero.NewRuntimeConfig().
		WithCloseOnContextDone(true).
		WithMemoryLimitPages(cfg.Pages())
	rt := wazero.NewRuntimeWithConfig(ctx, rc)
	e := &Engine{
		cfg: cfg, rt: rt, source: source, broker: broker, now: time.Now,
		cache: map[string]*list.Element{}, lru: list.New(),
		sems: map[string]chan struct{}{}, schemas: map[string]*jsonschema.Schema{},
	}
	for _, opt := range opts {
		opt(e)
	}
	i32, i64 := api.ValueTypeI32, api.ValueTypeI64
	if _, err := rt.NewHostModuleBuilder("dim").
		NewFunctionBuilder().
		WithGoModuleFunction(api.GoModuleFunc(e.hostCallTool),
			[]api.ValueType{i32, i32, i32, i32}, []api.ValueType{i64}).
		Export("call_tool").
		NewFunctionBuilder().
		WithGoModuleFunction(api.GoModuleFunc(e.hostGetRecord),
			[]api.ValueType{i32, i32}, []api.ValueType{i64}).
		Export("get_record").
		Instantiate(ctx); err != nil {
		rt.Close(ctx)
		return nil, fmt.Errorf("host module: %w", err)
	}
	return e, nil
}

// Close releases the runtime and every compiled module.
func (e *Engine) Close(ctx context.Context) error {
	return e.rt.Close(ctx)
}

// Invoke runs one call: validate the input, take a domain slot, instantiate a fresh module, call
// it under the deadline, validate the output. Nothing from the call outlives it.
func (e *Engine) Invoke(parent context.Context, c Call) (json.RawMessage, error) {
	if len(c.Input) > InputCap {
		return nil, ErrInputTooLarge
	}
	fn, err := e.source.Function(parent, c.ModuleHash)
	if err != nil {
		return nil, err
	}
	if err := e.validate(fn.Manifest.Input, c.Input, ErrInputInvalid); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(parent, e.cfg.Deadline)
	defer cancel()
	release, err := e.acquire(ctx, c.Domain)
	if err != nil {
		return nil, deadlineOr(ctx, err)
	}
	defer release()

	compiled, err := e.compile(ctx, c.ModuleHash, fn.Module)
	if err != nil {
		return nil, err
	}
	st := &callState{call: c}
	ctx = context.WithValue(ctx, callKey{}, st)

	mod, err := e.rt.InstantiateModule(ctx, compiled, wazero.NewModuleConfig().
		WithName("").
		WithStartFunctions().
		WithStdout(io.Discard).
		WithStderr(io.Discard))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInstantiate, err)
	}
	defer mod.Close(context.Background())

	out, err := e.run(ctx, mod, c.Input, st)
	if err != nil {
		return nil, err
	}
	if err := e.validate(fn.Manifest.Output, out, ErrOutputInvalid); err != nil {
		return nil, err
	}
	return out, nil
}

// run calls the guest's alloc and invoke, and reads the result from guest memory.
func (e *Engine) run(ctx context.Context, mod api.Module, input json.RawMessage, st *callState) (json.RawMessage, error) {
	alloc := mod.ExportedFunction("alloc")
	invoke := mod.ExportedFunction("invoke")
	mem := mod.Memory()
	if alloc == nil || invoke == nil || mem == nil {
		return nil, ErrABI
	}
	var inPtr uint64
	if len(input) > 0 {
		res, err := alloc.Call(ctx, uint64(len(input)))
		if err != nil {
			return nil, deadlineOr(ctx, fmt.Errorf("%w: alloc: %v", ErrTrap, err))
		}
		inPtr = res[0]
		if !mem.Write(uint32(inPtr), input) {
			return nil, fmt.Errorf("%w: input does not fit in guest memory", ErrTrap)
		}
	}
	res, err := invoke.Call(ctx, inPtr, uint64(len(input)))
	if st.deny != nil {
		return nil, st.deny
	}
	if st.tool != nil {
		return nil, st.tool
	}
	if err != nil {
		return nil, deadlineOr(ctx, fmt.Errorf("%w: %v", ErrTrap, err))
	}
	packed := res[0]
	ptr := uint32(packed >> 32)
	n := uint32(packed)
	if n > OutputCap {
		return nil, ErrOutputTooLarge
	}
	b, ok := mem.Read(ptr, n)
	if !ok {
		return nil, fmt.Errorf("%w: result is outside guest memory", ErrTrap)
	}
	out := make([]byte, len(b))
	copy(out, b)
	return out, nil
}

// hostCallTool is dim.call_tool(name, args) -> packed result. It refuses unless the call's grant
// and the ceiling allow the tool, and records the refusal so Invoke returns it.
func (e *Engine) hostCallTool(ctx context.Context, mod api.Module, stack []uint64) {
	st, _ := ctx.Value(callKey{}).(*callState)
	// The parameters sit in stack[0..3] until the result is written, so they are read first.
	namePtr, nameLen := uint32(stack[0]), uint32(stack[1])
	argsPtr, argsLen := uint32(stack[2]), uint32(stack[3])
	stack[0] = 0
	if st == nil {
		return
	}
	nameB, ok1 := mod.Memory().Read(namePtr, nameLen)
	argsB, ok2 := mod.Memory().Read(argsPtr, argsLen)
	if !ok1 || !ok2 {
		st.deny = fmt.Errorf("%w: call_tool arguments are outside guest memory", ErrDenied)
		return
	}
	tool := string(nameB)
	args := append(json.RawMessage(nil), argsB...)

	if tool == ReservedTool {
		st.deny = fmt.Errorf("%w: %s is read through dim.get_record, not call_tool", ErrDenied, tool)
		return
	}
	if err := policy.Verify(st.call.Grant, e.cfg.PolicyTrust, e.cfg.Ceiling, st.call.RunID, tool, args, e.now()); err != nil {
		st.deny = fmt.Errorf("%w: %s: %v", ErrDenied, tool, err)
		return
	}
	if e.broker == nil {
		st.deny = fmt.Errorf("%w: %s: no tool broker is configured", ErrDenied, tool)
		return
	}
	res, err := e.broker.Call(ctx, tool, args)
	if err != nil {
		st.tool = fmt.Errorf("%w: %s: %v", ErrTool, tool, err)
		return
	}
	packed, err := writeGuest(ctx, mod, res)
	if err != nil {
		st.tool = err
		return
	}
	stack[0] = packed
}

// hostGetRecord is dim.get_record(args) -> packed result. args is JSON {"schema", "id"}. It is
// authorized exactly like a tool call, under the reserved name, and reads only the instance's
// own record store.
func (e *Engine) hostGetRecord(ctx context.Context, mod api.Module, stack []uint64) {
	st, _ := ctx.Value(callKey{}).(*callState)
	argsPtr, argsLen := uint32(stack[0]), uint32(stack[1])
	stack[0] = 0
	if st == nil {
		return
	}
	argsB, ok := mod.Memory().Read(argsPtr, argsLen)
	if !ok {
		st.deny = fmt.Errorf("%w: get_record arguments are outside guest memory", ErrDenied)
		return
	}
	args := append(json.RawMessage(nil), argsB...)
	if err := policy.Verify(st.call.Grant, e.cfg.PolicyTrust, e.cfg.Ceiling, st.call.RunID, ReservedTool, args, e.now()); err != nil {
		st.deny = fmt.Errorf("%w: %s: %v", ErrDenied, ReservedTool, err)
		return
	}
	if e.records == nil {
		st.deny = fmt.Errorf("%w: %s: no record store is configured", ErrDenied, ReservedTool)
		return
	}
	var q struct {
		Schema string `json:"schema"`
		ID     string `json:"id"`
	}
	dec := json.NewDecoder(bytes.NewReader(args))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&q); err != nil || q.Schema == "" || q.ID == "" {
		st.tool = fmt.Errorf("%w: get_record needs a schema and an id", ErrTool)
		return
	}
	bodies, err := e.records.RecordBodies(ctx, q.Schema, q.ID)
	if err != nil {
		st.tool = fmt.Errorf("%w: get_record: %v", ErrTool, err)
		return
	}
	out, err := json.Marshal(bodies)
	if err != nil {
		st.tool = fmt.Errorf("%w: encode records: %v", ErrTool, err)
		return
	}
	if len(out) > OutputCap {
		st.tool = fmt.Errorf("%w: get_record result exceeds the output cap", ErrTool)
		return
	}
	packed, err := writeGuest(ctx, mod, out)
	if err != nil {
		st.tool = err
		return
	}
	stack[0] = packed
}

// writeGuest copies b into guest memory through the guest's alloc and returns the packed pointer
// and length the guest reads.
func writeGuest(ctx context.Context, mod api.Module, b []byte) (uint64, error) {
	alloc := mod.ExportedFunction("alloc")
	if alloc == nil {
		return 0, ErrABI
	}
	r, err := alloc.Call(ctx, uint64(len(b)))
	if err != nil {
		return 0, fmt.Errorf("%w: alloc for result: %v", ErrTrap, err)
	}
	if !mod.Memory().Write(uint32(r[0]), b) {
		return 0, fmt.Errorf("%w: result does not fit in guest memory", ErrTrap)
	}
	return r[0]<<32 | uint64(len(b)), nil
}

// compile returns the compiled module for hash, compiling it once and keeping at most CacheSize.
func (e *Engine) compile(ctx context.Context, hash string, wasm []byte) (wazero.CompiledModule, error) {
	e.mu.Lock()
	if el, ok := e.cache[hash]; ok {
		e.lru.MoveToFront(el)
		c := el.Value.(*cacheEntry).compiled
		e.mu.Unlock()
		return c, nil
	}
	e.mu.Unlock()

	compiled, err := e.rt.CompileModule(ctx, wasm)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInstantiate, err)
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	if el, ok := e.cache[hash]; ok { // another call compiled it first
		compiled.Close(context.Background())
		e.lru.MoveToFront(el)
		return el.Value.(*cacheEntry).compiled, nil
	}
	e.cache[hash] = e.lru.PushFront(&cacheEntry{hash: hash, compiled: compiled})
	for e.lru.Len() > CacheSize {
		old := e.lru.Back()
		entry := old.Value.(*cacheEntry)
		e.lru.Remove(old)
		delete(e.cache, entry.hash)
		entry.compiled.Close(context.Background())
	}
	return compiled, nil
}

// acquire takes one slot in domain, waiting until one is free or ctx ends.
func (e *Engine) acquire(ctx context.Context, domain string) (func(), error) {
	e.mu.Lock()
	ch, ok := e.sems[domain]
	if !ok {
		ch = make(chan struct{}, e.cfg.Concurrency)
		e.sems[domain] = ch
	}
	e.mu.Unlock()
	select {
	case ch <- struct{}{}:
		return func() { <-ch }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// validate checks v against the canonical schema named by ref ("invoice.v1" or "invoice.v1[]").
func (e *Engine) validate(ref string, raw json.RawMessage, failure error) error {
	schema, err := e.schemaFor(ref)
	if err != nil {
		return err
	}
	var generic interface{}
	if len(raw) == 0 {
		return fmt.Errorf("%w: empty value", failure)
	}
	if err := json.Unmarshal(raw, &generic); err != nil {
		return fmt.Errorf("%w: not JSON: %v", failure, err)
	}
	if err := schema.Validate(generic); err != nil {
		return fmt.Errorf("%w: %v", failure, err)
	}
	return nil
}

func (e *Engine) schemaFor(ref string) (*jsonschema.Schema, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if s, ok := e.schemas[ref]; ok {
		return s, nil
	}
	id := ref
	array := false
	if len(ref) > 2 && ref[len(ref)-2:] == "[]" {
		id = ref[:len(ref)-2]
		array = true
	}
	body, ok := schemas.CanonicalSchema(id)
	if !ok {
		return nil, fmt.Errorf("%q is not a canonical schema", id)
	}
	doc := body
	if array {
		doc = []byte(`{"type":"array","items":` + string(body) + `}`)
	}
	c := jsonschema.NewCompiler()
	name := "ref-" + ref + ".json"
	if err := c.AddResource(name, bytes.NewReader(doc)); err != nil {
		return nil, fmt.Errorf("schema %s: %w", ref, err)
	}
	s, err := c.Compile(name)
	if err != nil {
		return nil, fmt.Errorf("schema %s: %w", ref, err)
	}
	e.schemas[ref] = s
	return s, nil
}

// deadlineOr reports a deadline as ErrDeadline, and any other error as it is.
func deadlineOr(ctx context.Context, err error) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("%w: %v", ErrDeadline, err)
	}
	return err
}
