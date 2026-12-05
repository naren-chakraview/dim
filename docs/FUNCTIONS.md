# Function registry

The function registry stores signed functions in the instance database (M9.1). A function is a
manifest plus a module. Its module is stored by content hash, and only admitted bundles are stored.

## Trust

`DIM_FUNCTION_TRUST` is required whenever `DIM_DATABASE_URL` is set. It lists the Ed25519 public
keys whose signatures admit a module, as comma-separated `ed25519:<base64 key>` entries, or
`file:<path>` for a file with one entry per line (`#` comments allowed). `none` names an empty list.
Unset refuses to start.

## Admission

Every module enters through `dimctl function store`, which admits the bundle and then stores it.
Admission refuses, and stores nothing, when:

- the module is over 5 MiB;
- the manifest fails the schema in `schemas/function.schema.json`, or a rule the schema can't express
  (for example, a pure function that requires tools);
- an input or output names a schema that is not a canonical schema (`schemas/canonical`);
- the signer is not in the trust list;
- the signature does not cover this module and manifest, including an unsigned bundle.

Every module is signed, local or shared, with the instance's authoring key (decision Q2).

## Commands

```
dimctl function keygen --out signer.key        # prints the trust entry; keep signer.key secret
dimctl function sign --key signer.key --manifest manifest.json --module module.wasm --out bundle.json
dimctl function store --bundle bundle.json     # needs DIM_DATABASE_URL and DIM_FUNCTION_TRUST
dimctl function search --input invoice.v1 --text total
```

`search` lists the latest version of each function. An `--input` of `invoice.v1` also finds functions
over `invoice.v1[]`.

## Pins

A route pins a function to one exact module, written `name@sha256:<hash>`. A newer version does not
move a pin. Only an explicit upgrade, or an automatic patch upgrade that passes its tests, does.

## Running functions

`internal/sandbox` runs a stored function (`sandbox.Engine.Invoke`). A route runs one with a `function`
step; see [Route function steps](#route-function-steps).

- **A fresh instance per call.** Each call instantiates the module again, so no state survives
  between calls. Compiled modules are cached (64 at most).
- **Limits.** Each call has a deadline and each instance a memory cap. A call that runs past its
  deadline is stopped; a module that grows past its cap traps.
- **No I/O.** The sandbox provides no WASI and no host imports except `dim.call_tool` and `dim.get_record`. A module that
  imports anything else does not instantiate.
- **Input and output** are JSON, checked against the manifest's canonical input and output schemas.
- **`call_tool`** needs a harness-signed grant for the run, and the tool in the instance ceiling
  (see below). Without both, the call is denied and no tool is called.
- **`get_record(args)`** reads the instance's own kept records by `{"schema", "id"}` and returns an
  array of their bodies. It is authorized like a tool call under the reserved name `get_record`, so a
  grant must name it, with constraints on schema and ID if wanted, and the ceiling must allow it. It
  cannot be reached through `call_tool`. Without a record store configured it is denied.
- **`lookup_term`** is not provided. It needs the term registry, which is M10.3 and on hold.

Settings (all optional; defaults shown):

| Variable | Default | Meaning |
|---|---|---|
| `DIM_FUNCTION_DEADLINE_MS` | 2000 | per-call deadline |
| `DIM_FUNCTION_MEMORY_MB` | 16 | memory cap per instance, for every function (max 1024) |
| `DIM_FUNCTION_INSTANTIATE_BUDGET_US` | 1000 | budget the instantiation benchmark checks against |
| `DIM_FUNCTION_CONCURRENCY` | 8 | calls in flight per domain |
| `DIM_TOOL_CEILING` | (none) | comma-separated tools this instance may call at all |
| `DIM_POLICY_TRUST` | `none` | keys whose signatures make a grant valid (same format as `DIM_FUNCTION_TRUST`) |

A bad value stops the daemon from starting.

### Tool grants

The harness signs a grant per run, naming the tools allowed, an expiry and the run ID
(`internal/policy`). The effective permission is the grant **and** the ceiling. A grant can narrow
the ceiling; it cannot widen it. With no grant, an unset ceiling, or an unset `DIM_POLICY_TRUST`,
every tool call is denied.

## Route function steps

A route runs a pinned function on each message with a `function` step:

```yaml
routes:
  invoices:
    steps:
      - function:
          name: normalise-invoice      # resolved through this route's pin
          input: "$.body"              # optional JSONata; default: the whole body
          grant_header: dim-grant      # optional; default dim-grant
```

- **The pin decides the version.** The step names the function; the route's pin supplies the module.
  A name the route does not pin is refused when the route is built, with the same message from the
  file path and the management API. The route then needs the instance database, since pins live there.
  Without one, a route with a function step is refused.
- **The output replaces the body.** The message's headers are kept, except the grant header, which is
  removed so no sink receives it. The record keeps the hash of the function that last changed the body
  (`get_lineage` returns it).
- **Grants.** A message that carries a signed grant in the grant header can call tools and read records
  that grant allows. A message without one cannot: `call_tool` and `get_record` are denied. No tool
  broker is configured yet, so `call_tool` is denied even with a grant.
- **Failures.** A bad grant, an input or output that breaks the contract, and a trap are permanent: the
  message goes to the route's error path without retry. A deadline and a failed tool call are transient
  and use the route's retry policy.
- **Pin changes.** A new pin, including an automatic patch upgrade, rebuilds the route on the next
  database poll. A message already in flight finishes on the old version.
- **Cost.** Each function step instantiates its module for the message. Measured on a live instance with
  the echo fixture (`go test -bench BenchmarkFunctionStepOverhead ./internal/registry`): about 1 ms per
  message on the development machine. A route without the step adds no sandbox cost.

## Automatic patch upgrades

A route's pin moves to a newer **patch** version of the same minor (`x.y.z` to `x.y.(z+1)` or later)
when that version's manifest tests all pass in the sandbox. Minor and major versions are never moved
automatically. A passing move is recorded; a blocked one is recorded with the failing test, and the pin
stays where it was. Run `registry.AutoUpgradeAll` after storing a new version.

## Not yet

- A tool broker. Until one exists, `call_tool` is denied for every grant. `lookup_term` is not provided (M10.3 on hold).
- Reducing per-message cost: each call instantiates the module again.
- Model calls avoided come from the harness (`report_avoided_model_calls`). A harness that does not report reads zero.
- Audit records for tool calls.
- A dimctl command to run a function.
