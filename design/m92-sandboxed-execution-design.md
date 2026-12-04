# M9.2 — Sandboxed execution engine: design for review

Status: **decided, not implemented.** Every question is answered; implementation can start once
this PR is merged.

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
args_len) -> i64`. Every call is checked against a harness-signed grant, and against the instance
ceiling, before it reaches the broker (see [Q5]). Effectful functions have no other path to the
outside.

**Limits.**
- Memory: one runtime cap (`WithMemoryLimitPages`), 16 MiB per instance by default, set by
  `DIM_FUNCTION_MEMORY_MB`. One cap applies to every function on the instance. [Q3]
- Time: the call deadline, 2 s by default, set by `DIM_FUNCTION_DEADLINE_MS`. It is applied as a
  context deadline; expiry closes the instance through `WithCloseOnContextDone`. [Q2]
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

## Fixtures [Q1: decided, option A]

Committed `.wat` sources and their compiled `.wasm`, with a test that checks each `.wasm` against a
pinned SHA-256. wabt is needed only when a fixture changes. A test that skips without a toolchain
does not count as passing.

## Benchmark

The plan asks for a benchmark of instantiate-per-call overhead with a number attached. The
benchmark compares a single call that reuses an instance against one that instantiates fresh, for a
small function (the output of the `dim` host function is not measured). The budget is
configurable with `DIM_FUNCTION_INSTANTIATE_BUDGET_US` (default 1000, i.e. 1 ms, on the CI
runner). The benchmark's output states the measured number and the budget it was checked against.

## Invocation [Q4: decided]

Routes do not call functions in M9.2. The engine is a Go API (`Invoke(ctx, moduleHash, input)`).
Binding a function into a route step is a later change.

## Policy for `call_tool` (decided: harness-signed grants, bounded by the instance ceiling)

The caller supplies the policy, but dim decides whether it counts. A policy sent as a plain
request field is not trusted, because the caller could grant itself any tool.

**Grant.** The harness signs a JSON grant with an Ed25519 key. It names:

- `grant_id`, `issuer` (the signer's key ID), `issued_at`, and a required `expires_at`;
- `run_id`, so a grant covers one run and cannot be used elsewhere;
- `tools`: the tool names allowed, each with optional argument constraints (proposed: exact-match
  fields only in M9.2).

**Verification, on each `call_tool`:**

1. The grant's signature verifies against a key in the policy trust list, `DIM_POLICY_TRUST`.
2. The issuer is in that list. A key that signs function modules (`DIM_FUNCTION_TRUST`) is not
   accepted here, and the reverse, so a function-signing key cannot authorise tools.
3. The grant has not expired and its `run_id` matches the run making the call.
4. The tool is in the grant **and** in the instance ceiling. The effective permission is the
   intersection, so a grant can narrow the ceiling and never widen it.

Any failure is a denial, with no tool call made. An absent grant is a denial.

**Ceiling.** `DIM_TOOL_CEILING` lists the tools this instance may ever call. Unset means none,
so the default denies every tool call.

**Trust list.** `DIM_POLICY_TRUST` uses the same format as `DIM_FUNCTION_TRUST`. Unset means
no grant can verify, so every tool call is denied. It is optional, unlike the function trust list,
because an instance that calls no tools needs no grant key.

**Tests (added to the gate).** A call with no grant, an unsigned grant, a grant from an untrusted
key, an expired grant, a grant for another run, and a tool outside the ceiling are each denied,
with no broker call made. A valid grant inside the ceiling reaches the broker once.

**Not in M9.2.** Audit records for tool calls (the plan's audit obligations, to define with the
harness). Revoking a grant before it expires. The same mechanism could replace the role grant for
`records:read` in M8.6 later, but that is not part of this milestone.

## Automatic patch upgrades [Q7: decided, included]

M9.1 deferred automatic patch upgrades to this milestone. A route pinned to a module may move to a
newer **patch** version of the same function (same major and minor) automatically, but only when the
newer version's recorded test cases pass in this instance's sandbox. The rules:

- Only patch versions qualify: `x.y.z` to `x.y.(z+1)` or later within `x.y`. A minor or major change
  is never automatic.
- The newer version's `tests` (in its manifest) run through the executor, with each `expected_output`
  checked. Any failing test blocks the upgrade, and the pin stays where it is.
- An upgrade records the previous and the new module hash, like an explicit upgrade (`UpgradePin`).
- A failed auto-upgrade is recorded, with the failing test, so the route owner can see why it did not move.

## Not in M9.2

- Route steps and JSONata binding (see [Q4]).
- Function-hash lineage (the `records.function_hash` column is filled when a route calls a
  function).

## Decisions

- **Q1** Fixtures: committed `.wat` and `.wasm` with pinned hashes (option A).
- **Q2** Deadline: 2 s by default, configurable with `DIM_FUNCTION_DEADLINE_MS`. The instantiation
  budget (1 ms by default) is configurable with `DIM_FUNCTION_INSTANTIATE_BUDGET_US`.
- **Q3** Memory: 16 MiB per instance by default, one cap for all functions, set by
  `DIM_FUNCTION_MEMORY_MB`.
- **Q4** Invocation: a Go API in M9.2; route steps come later.
- **Q5** `call_tool` policy: harness-signed grants, bounded by the instance ceiling (see above).
- **Q6** Output cap 1 MiB, compiled-module cache 64 modules.
- **Q7** Automatic patch upgrades are in M9.2, under the rules above.
