# M9.2 — Sandboxed execution engine: design for review

Status: **proposed, not implemented.** Questions marked **[Q]** need an answer before the
implementation branch starts.

## What exists today

- `internal/expr/wasm_runtime.go` is a Phase 1 stub. One wazero runtime is shared by every
  module, nothing limits memory or time, and `readWasmBinary` returns "not yet implemented"
  (file loading never worked). Its only callers are its own tests and `RegisterWASMFunction`.
- Registry modules (M9.1) are admitted before they are stored, so every module this engine
  runs is signed by a trusted key.
- `call_tool` does not exist. No tool registry exists in dim.
- The PBAC mode of the authorize step already takes a PDP endpoint (`steps/authorize.go`),
  which is an existing external policy point.

## Corrections to the plan

The plan says the deadline comes from "a context built with `WithCloseOnContextDone(true)`".
In wazero v1.12 that is a **runtime** option (`RuntimeConfig.WithCloseOnContextDone`), not a
context option. It closes a module instance when the context passed to a call ends. The memory
cap is also a runtime option (`RuntimeConfig.WithMemoryLimitPages`). Both settings apply to every
module the runtime holds, so the design uses one configured runtime.

## Design

**Lifecycle per call** (every step is deferred or bounded, so nothing outlives the call):

1. Fetch the module bytes by hash from the registry (`pgstore.ModuleBytes`). Only admitted
   modules are in the registry.
2. Compile once per hash and keep the `CompiledModule` in a bounded cache.
3. Take one slot from the domain's concurrency semaphore, waiting at most the call deadline.
4. Start a deadline context (`context.WithTimeout`) and instantiate a **fresh** module instance
   from the compiled module. No instance is reused.
5. Call the guest's `alloc`, write the input JSON into guest memory, then call `invoke`.
6. Read the result from guest memory, bounded by the output cap.
7. Close the instance, always, and release the slot.

**Guest ABI.** A module exports `memory`, `alloc(size i32) -> i32` and
`invoke(ptr i32, len i32) -> i64`. The return value packs the result pointer and length
(`ptr << 32 | len`). Inputs and outputs are JSON. Input is validated against the manifest's input
schema before the call; output is validated against the output schema after it. Both schemas are the
canonical schemas (`schemas/canonical`).

**No I/O by construction.** The runtime never instantiates WASI, and no host module exists
except the one below. A module that imports anything not provided — a filesystem, socket, clock or
random call — fails at instantiation. That is the refusal the plan asks for, and it is an error,
not a silent no-op. Module stdout is discarded.

**Host functions.** Exactly one host module, `dim`, with `call_tool(name_ptr, name_len, args_ptr,
args_len) -> i64`. It goes to a `ToolBroker` interface. Effectful functions have no other path to
the outside (see [Q5]).

**Limits.**
- Memory: one runtime cap (`WithMemoryLimitPages`), proposed 16 MiB per instance. [Q3]
- Time: the call deadline, proposed 2 s, applied as a context deadline. Expiry closes the
  instance through `WithCloseOnContextDone`. [Q2]
- Output: 1 MiB, enforced on the length the guest returns before any read. [Q6]
- Concurrency: a semaphore per domain. Proposed 8 concurrent calls per domain, so one workflow
  cannot take every slot the instance has.

**Isolation of concurrent calls.** Each call has its own instance, so a runaway call closes only
itself. The adversarial test for this checks an in-flight call still completes.

## The four adversarial tests (the gate)

Each runs against the real executor with a real module, and each must be seen to fail the attack:

1. **No state between calls.** A module writes a global in one call. The next call to the *same*
   function reads the global and gets its initial value.
2. **No ambient I/O.** A module that imports a filesystem, socket, clock or random function is
   refused at instantiation, and its error names the import. A second module calls `call_tool`
   with no broker configured and gets a denial.
3. **Deadline.** An infinite loop is stopped at its deadline (the call returns a deadline error and
   the instance is closed). A concurrent call on the same domain completes normally meanwhile.
4. **Memory cap.** A module that grows memory past the cap is stopped, the call returns an error,
   and a concurrent call completes.

## Fixtures [Q1]

No WebAssembly toolchain is installed here, and a test that skips without one does not count as
passing. Options:

- **A. Committed `.wat` sources and their compiled `.wasm`, with a test that checks each `.wasm`
  against a pinned SHA-256.** Readable, reviewable, needs wabt only when a fixture changes.
  **Recommended.**
- **B. Modules assembled in Go test code.** No tool dependency, but the test code is harder to read
  and review.

## Benchmark

The plan asks for a benchmark of instantiate-per-call overhead with a number attached. The
benchmark compares a single call that reuses an instance against one that instantiates fresh, for a
small function (the output of the `dim` host function is not measured). Budget **[Q2]**: I propose
the per-call instantiation overhead must stay under 1 ms on the CI runner, which must be
stated in the benchmark's output.

## Invocation

Routes do not call functions in M9.2. The engine is a Go API (`Invoke(ctx, moduleHash, input)`).
Binding a function into a route step is a later change. [Q4]

## Not in M9.2

- Route steps and JSONata binding (see [Q4]).
- Automatic patch upgrades (M9.1 decision Q1 put them in M9.2; see [Q7]).
- Function-hash lineage (the `records.function_hash` column is filled when a route calls a
  function).

## Open questions

- **[Q1] Fixture approach:** A (committed .wat and .wasm, with hash checks) or B (Go-assembled)?
- **[Q2] Time budgets:** deadline 2 s and the 1 ms instantiation budget. Confirm, or set your own.
- **[Q3] Memory:** 16 MiB per instance, one cap for all functions. Or should a manifest declare its own?
- **[Q4] Invocation:** Go API only in M9.2 (proposed), with route steps later? Or a route step now?
- **[Q5] Policy for `call_tool`:** this is the gap from M8.6 again. Options:
  1. **Default-deny broker in M9.2**, with a named policy decision point still to choose (proposed).
  2. The existing PBAC mode: each `call_tool` asks an external PDP endpoint. Reuses an existing
     mechanism, adds an external dependency on the call path.
  3. A new per-instance tool allow-list in configuration, like `DIM_MANAGEMENT_ROLES`, default empty.
- **[Q6] Output cap and compiled-module cache size:** 1 MiB and 64 modules (proposed).
- **[Q7] Automatic patch upgrades:** M9.1 deferred them to M9.2, but they need a test runner and
  the recorded test cases. Include in M9.2, or defer again?
