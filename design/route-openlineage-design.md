# Route-level OpenLineage: a route configures its own lineage export

**Status:** proposed; awaiting the owner's answers to the questions at the end.
**Decision record:** docs/decisions/0003-unknown-route-keys.md, open question 2 ("they should": a route should configure OpenLineage).
**Milestone:** M1.7 (OpenLineage emitter), which exists but is not wired to any route.

## Problem

- `internal/lineage/openlineage.go` has a batched OpenLineage emitter with a dead-letter channel (M1.7.2, M1.7.4).
- Nothing constructs it. The daemon and the pipeline never call `Emit`.
- Three example routes carry a `lineage:` block with `openlineage` settings (`enabled`, `marquez_url`, `on_export_failure`). The loader reads no route key from it, so the block does nothing.

The owner's answer is that a route should configure OpenLineage. This design says how.

## Route configuration

The `lineage:` block replaces the unread block in the examples. `retention_policy` stays where it is
today, at route level.

```yaml
routes:
  ingest-orders:
    from: orders-api
    error_path:
      target: orders-dlq
    lineage:
      openlineage:
        enabled: true
        marquez_url: http://localhost:5000     # required when enabled
        on_export_failure: lineage-export-dlq  # a sink, defined under sinks:
        batch_size: 100                        # optional; default 100
        flush_interval_ms: 5000                # optional; default 5000
```

Validation at load:
- `marquez_url` is required when `enabled: true`, and must be an absolute http(s) URL.
- `on_export_failure`, when set, must name a sink defined under `sinks:` (checked like `sinks:` names).
- Unknown keys inside `lineage.openlineage` are refused, not warned. This block is new, so no existing
  document depends on silent drop.
- `enabled: false` or an absent block: no emitter, no change from today.

## Events

One event per message that the route delivers. Emitted at delivery, not at arrival, so an event means
the sink took the message.

| Field | Value |
| --- | --- |
| `eventType` | `COMPLETE` for a delivered message; `FAIL` for a message that goes to the route's `error_path` |
| `run.runId` | UUIDv5 of the message's correlation ID (OpenLineage requires a UUID; the derivation keeps a retry on the same ID)|
| `job` | namespace from `DIM_INSTANCE_ID` (see question 3), name = route name |
| `inputs` | one dataset: the route's source name |
| `outputs` | one dataset per sink the message was delivered to |
| `outputs[].facets.schema` | the route's first contract's fields, when it declares one |
| `producer` | the dim producer URL already used by the emitter |

No message body, header or field value is sent. Only names, types and route metadata leave the instance,
which matches the existing lineage store's rule that bodies are not copied into lineage.

Fan-out (a route with `sinks:`): one `COMPLETE` event per message, with one output dataset per sink. A
second delivery of the same message to another sink adds to the same event rather than sending another.

## Where the event is emitted

The emitter is called from the same delivery hook the record keeper uses (`attachRecorder`), so the event
follows a successful delivery to a route's sink. A message that is not delivered produces no `COMPLETE`.

`FAIL` is emitted from the executor's error path (the same point that sends to `error_path`).

## Export failure and the dead-letter sink

The emitter already sends events it cannot export to `deadLetterCh`. A bridge turns each one into a dim
message and delivers it to `on_export_failure`:

- One bridge goroutine per route with an emitter. It reads `deadLetterCh` and sends each event, as a
  message whose body is the OpenLineage event, to the named sink.
- If `on_export_failure` is not set, a failed export is logged and dropped. The route still delivers.
- The bridge sends to the sink through the same channel the sink reads, so it does not bypass the sink's
  own handling.

## Lifecycle

- The emitter starts with the pipeline context and stops with a flush (`Stop(ctx)`) at shutdown.
- A route's `lineage` block is part of the route's definition. A running route whose `lineage` changes
  needs a restart, as its sinks and `error_path` do, because the emitter is bound to the running channels.
- Hot reload keeps the emitter when the block is unchanged.

## Failure modes

- **Marquez down or slow.** Export retries, then dead-letters. Delivery is not affected: the emitter runs
  on its own goroutine, and `Emit` never blocks.
- **Event queue full** (`Emit` returns "event queue full"). Options in question 2. Either way the message is
  not held back.
- **Dead-letter sink full or missing.** The bridge drops and logs, as the emitter does now.

## Tests (to write with the implementation)

- Loader: a valid block loads; `marquez_url` missing when enabled is refused; `on_export_failure` naming an
  undefined sink is refused; unknown key inside `openlineage` is refused.
- Event shape: a delivered message produces one `COMPLETE` with the route's job, source input, sink outputs,
  and a run ID that is the same UUID for the same correlation ID.
- Fan-out: one event with two outputs, not two events.
- Failure: a `FAIL` event on the error path; a `COMPLETE` for a message that is not delivered is absent.
- Export failure: an emitter pointed at a closed port sends the event to `on_export_failure`'s sink.
- No body leak: an event for a message with a secret-looking field contains no part of the body.
- Lifecycle: `enabled: false` starts no emitter; a changed block on a running route is refused.

## Questions for the owner

1. **Event granularity.** One `COMPLETE` per delivered message (proposed), or `START` and `COMPLETE` around
   each message?
2. **Event queue full.** Drop and count (proposed, so delivery is never held back), or send the event to the
   dead-letter sink?
3. **Namespace.** Use `DIM_INSTANCE_ID` (proposed; the cluster example already reads it), or a `namespace:`
   key on the `openlineage` block?
4. **Run ID.** UUIDv5 of the correlation ID (proposed), so a redelivery produces the same run?

## Not decided here

- Lineage for source-side events (a source emitting before delivery).
- Column-level lineage. The schema facet carries field names and types only.
