# Route function steps (design, for review)

**Status:** decided. All eight decisions below were accepted as recommended on 2026-12-04. Implementation follows this document.
**Builds on:** `design/m92-sandboxed-execution-design.md` (Q4 deferred route steps to "a later change"; this is that change), `design/m91-function-registry-design.md`.
**Closes:** the M9.1 criterion that lineage shows the function hash for a record, end to end. The storage and query side is merged (#134). Nothing sets the hash until this lands.

## What exists

- Functions run through `sandbox.Engine.Invoke`, the Go API from M9.2. Routes do not call them.
- Route steps are declared in `config.StepSpec` and built by `steps.BuildStepsFromSpec`. Each step implements `engine.Step.Execute(ctx, *engine.Message)`. A step error goes through the route's retry policy and then to the dead-letter / error path (`internal/engine/executor.go`).
- Records are captured from the delivered message at the sink (`internal/factory/records.go`, `attachRecorder`). The captured fields come from `msg.Metadata` (route, correlation ID, versions) and `msg.Headers` and `msg.Body`.
- Function pins are per route: `function_pins (route, name) -> module_hash`, resolved by `ResolvePin`.
- Translate uses `github.com/blues/jsonata-go`. The JSONata context is the body, headers and metadata.

## Decisions (accepted as recommended)

R1 name only via the route pin; R2 whole body by default, optional JSONata `input`; R3 signed grant in a message header (`grant_header`, default `dim-grant`), run ID = correlation ID; R4 `Metadata.FunctionHash`, never sent to sinks; R5 permanent errors to the error path, transient errors through the route's retry policy; R6 pin resolved at route build, a pin change rebuilds the route; R7 hash of the last function that changed the body; R8 refused without an instance database.

## Proposed shape

```yaml
routes:
  invoices:
    steps:
      - function:
          name: normalise-invoice      # resolved through this route's pin
          input: "$.body"              # optional JSONata; default: the whole body
```

- The step takes the message body (or the JSONata result) as input. The function's output replaces the body. The output is checked against the manifest's output contract (already enforced by the sandbox).
- Authorization, deadline, memory cap and tool access are the sandbox's, unchanged. The step adds no privilege.
- A function failure is a step error. It goes through the route's existing retry and dead-letter path.

## The options considered (history)

Each had a recommendation, all accepted.

**R1. How a step names its function.**
Recommended: by name only. The route must have a pin for that name, and the pin supplies the module hash. Changing the function version is then one operation, a pin upgrade, and the route config doesn't change. Alternative: an explicit `name@sha256:<hash>` in the YAML, which makes every upgrade a config edit.

**R2. Input mapping.**
Recommended: default to the whole body, with an optional `input` JSONata expression. This reuses the translate step's machinery. Alternative: whole body only, with a translate step before the function.

**R3. Where a run's grant comes from.**
A `call_tool` or `get_record` call needs a harness-signed grant for the run. A route step has no grant today.
Recommended: a signed grant carried in a message header named by config (for example `dim-grant`), verified for each message. The run ID is the message's correlation ID. A message without a grant gets no tool access, and `get_record` is denied for it.
Alternative: grants registered through the management API and looked up by correlation ID. This is more work and adds a table.

**R4. Carrying the function hash to the record.**
A record is captured from the message at delivery, so the hash has to be on the message.
Recommended: a new `Metadata.FunctionHash` field, set only by function steps and never sent to sinks. Records read it.
Alternative: a header. Headers are delivered to sinks, so an HTTP sink would send the hash to the vendor.

**R5. Which function errors are retried.**
Recommended:
- Permanent, straight to the error path: denied grant, input or output contract violation, trap, missing function.
- Transient, through the route's retry policy: deadline exceeded, and a failed tool call from the broker.
Alternative: retry every function error through the route's policy. That repeats failures that cannot succeed.

**R6. What happens when a pin changes.**
This includes an automatic patch upgrade from M9.2.
Recommended: the route's pin is resolved when the route is built, and a pin change rebuilds the routes that use that function, through the existing reload path. A running message is never switched between versions midway. Alternative: pins read per message. That changes behaviour mid-stream, which is hard to audit.

**R7. Several function steps in one route.**
Recommended: the recorded hash is the last function that changed the body. Each record carries one hash. Alternative: a list of hashes per record, which means a schema change to `records`.

**R8. Instance database required.**
Recommended: a route with a function step is refused when the instance has no database, the same rule as the REST source. Pins and the registry live there.

## Validation parity

A route with a function step must be refused in the same way by every path (file load, daemon start, management API). Load-time validation (`factory.ValidateRouteConfig`) has no database, so it can check only the shape: a step names a function, and `input` is a valid JSONata expression. The pin check (the name has a pin for this route) runs where the database is available: at pipeline build and in the management API. A parity test feeds the same route through each path and checks that the same error comes back.

## Acceptance criteria (for the implementation PR)

Each one is proven by running the scenario, not by a mocked unit test.

1. A route with a function step delivers the transformed body to its output sink, from a real source through the real pipeline.
2. A delivered record from that route carries the function's hash, and `get_lineage` returns it. This is the M9.1 gap.
3. A message with no grant that calls `call_tool` or `get_record` through the function gets a denial. The error path receives it with the reason, and the broker is not reached.
4. An unpinned name is refused at build with the same error from the file path and the management API.
5. A pin change rebuilds the route. The next message uses the new version, and an in-flight message finishes on the old one.
6. A function failure follows R5: permanent errors reach the error path without retries, and transient errors retry under the route's policy.
7. Per-message overhead is measured against a route without a function step, and the number is reported.

## Not in this change

- `lookup_term` (M10.3, on hold).
- Dimctl commands to author or test a route with a function step.
- Changing the sandbox's limits or tool model (those were decided in M9.2).
