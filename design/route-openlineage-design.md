# Route-level OpenLineage: design

**Status:** draft for the owner's review. Requirements and open decisions: [route-openlineage-requirements.md](route-openlineage-requirements.md). The design follows the proposed defaults there.
**Decision records:** [0003](../docs/decisions/0003-unknown-route-keys.md), [0007](../docs/decisions/0007-refuse-unknown-route-keys.md).
**Milestone:** M1.7 (OpenLineage emitter), which exists but is constructed by nothing.

## What exists

- `internal/lineage/openlineage.go`: `OpenLineageEmitter` with `Emit` (non-blocking: returns `event queue full` when its queue is full), a batch loop that flushes on a size or a timer, a retrying POST to `{marquez_url}/api/v1/lineage`, and an optional `deadLetterCh` that receives events the export could not send.
- The daemon and the pipeline never construct or call it.
- Route delivery is recorded by a hook: `factory.WithRecords` installs the writer, `recordHook` in `internal/factory/records.go` builds the per-route hook, and `internal/daemon/daemon.go` supplies the writer. This is the delivery point the design reuses.
- No example route carries an OpenLineage block. The `lineage:` block in `design/M1_7_OPENLINEAGE_MARQUEZ.md` (`mode`, `marquez_url`, `batch_size`, `flush_interval_ms`, `retry_policy`) was never implemented.

## Route configuration

The proposed form (requirement R1, decision 5) is a top-level key of the route, like `retention_policy`:

```yaml
routes:
  ingest-orders:
    from: orders-api
    error_path:
      target: orders-dlq
    openlineage:
      enabled: true
      marquez_url: http://localhost:5000     # required when enabled
      on_export_failure: lineage-export-dlq  # optional; a sink defined under sinks:
      batch_size: 100                        # optional; default 100
      flush_interval_ms: 5000                # optional; default 5000
```

Load-time rules (R2, R3):

- `marquez_url` is required when `enabled: true`, and must be an absolute `http` or `https` URL.
- `on_export_failure`, when set, must name a sink under `sinks:`. It is checked the way `sinks:` names are.
- `batch_size` must be at least 1; `flush_interval_ms` must be at least 1. Zero or negative values are refused,
  not replaced. (The emitter today replaces a flush interval under 100 ms with 5000 ms without saying so. The
  implementation removes that.)
- Unknown keys under `openlineage:` are refused, as unknown route keys are (decision 0007).
- `enabled: false`, or no block: no emitter, and no change from today.

## Events

One event per message the route delivers (R4), emitted at delivery:

| Field | Value |
| --- | --- |
| `eventType` | `COMPLETE` on delivery; `FAIL` for a message sent to `error_path` (R5) |
| `run.runId` | UUIDv5 of the message's correlation ID (R7; decision 4) |
| `job.namespace` | the instance identifier, `DIMD_INSTANCE_ID` (R13; decision 3) |
| `job.name` | the route name |
| `inputs` | one dataset: the route's source |
| `outputs` | one dataset per sink the message was delivered to (R6) |
| `outputs[].facets.schema` | the fields of the route's contract, when it has one; names and types only |
| `producer` | the dim producer URL the emitter already uses |

No message body, header or field value is sent (R8). The schema facet carries the contract's field names and
types, which the contract declares, not the message's values.

A fan-out route produces one event with one output per sink. A later delivery of the same message to another
sink adds to that event's outputs; it does not send a second event.

## Where events are emitted

- `COMPLETE`: in the delivery hook that `recordHook` already runs, after the sink accepts the message. A message
  that is not delivered produces no `COMPLETE`.
- `FAIL`: where the executor sends a message to `error_path`.

Emission is `Emit`, which never blocks (R9).

## Export failure and the dead-letter sink

The emitter sends a failed event to `deadLetterCh`. A bridge turns each one into a dim message and delivers it
to `on_export_failure` (R10):

- One bridge goroutine per route with export enabled. It reads `deadLetterCh` and delivers each event as a
  message whose body is the OpenLineage event JSON, through the sink's own channel.
- With no `on_export_failure`, a failed export is logged, one line per event, and dropped (R11). The route
  still delivers.
- **Feedback guard (R12).** A message the bridge delivers is marked as a dead-letter message, and the
  `COMPLETE` hook skips marked messages. Without this, a dead-letter sink that is itself an OpenLineage route
  would emit an event for each failed export, and each of those could fail too.

## Queue full

`Emit` returns `event queue full` when the queue is full, and the event is dropped and counted (decision 2,
default). The message is not held back (R9). The count is logged at the flush interval, not per event.

## Lifecycle

- The emitter starts with the route, using the pipeline context, and stops on shutdown with `Stop(ctx)`, which
  flushes queued events (R14).
- A changed `openlineage:` block restarts the route, as a change to its sinks or `error_path` does, because the
  emitter is tied to the route's channels (R15). An unchanged block keeps the emitter across hot reload.
- Each instance runs its own emitter (R16). Nothing is shared between instances, so the cluster needs no change.

## Changes this needs

1. **Loader:** the `openlineage` route key and its validation (`internal/config`). Once the key is in the route
   struct it is accepted; until then it is refused by decision 0007.
2. **Factory:** build the emitter for a route with export enabled, and its dead-letter bridge.
3. **Delivery hook:** emit `COMPLETE` after delivery, skipping dead-letter messages (R12).
4. **Executor error path:** emit `FAIL`.
5. **Emitter:** remove the silent flush-interval replacement; expose the drop count.

## Tests (to write with the implementation)

Mapped to the requirements:

- Loader (R2, R3): valid block loads; missing or relative `marquez_url` refused when enabled; undefined
  `on_export_failure` refused; unknown key under `openlineage` refused; zero `batch_size` refused.
- Event shape (R4, R7, R13): a delivered message produces one COMPLETE with the route job, the instance
  namespace, the source input and the sink output; two deliveries of one correlation ID share a run ID.
- Fan-out (R6): one event with two outputs.
- Failure (R5): a message to `error_path` produces one FAIL; an undelivered message produces none.
- No body leak (R8): as in the requirements.
- Non-blocking (R9): an export endpoint that never responds does not slow delivery.
- Dead-letter (R10, R11, R12): closed port delivers to the dead-letter sink; no dead-letter sink logs and
  drops; a dead-letter message produces no event.
- Lifecycle (R1, R14, R15): disabled block starts no emitter; a changed block restarts only its route.
- Marquez (R17): an integration test against a Marquez container, gated by an environment variable.

Marquez is not in the e2e compose file yet. The test container is added when the implementation starts, and
it is started through the same procedure as the other test containers.

## Not decided here

- Lineage for source-side events.
- Column-level lineage.
- Whether START events are sent. Decision 1 in the requirements; the default is no.
