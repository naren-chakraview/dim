# Route-level OpenLineage: requirements

**Status:** draft for the owner's review. Open decisions are in the last section, each with a proposed default.
**Design:** [route-openlineage-design.md](route-openlineage-design.md)
**Decision records:** [0003](../docs/decisions/0003-unknown-route-keys.md) (open question 2: a route should configure OpenLineage); [0007](../docs/decisions/0007-refuse-unknown-route-keys.md) (unknown route keys are refused).
**Milestone:** M1.7 (OpenLineage emitter), whose emitter exists in `internal/lineage/openlineage.go` but is constructed by nothing.

## Context

The OpenLineage emitter is built (batching, retries, a dead-letter channel) but no route uses it. The owner's
decision is that a route configures its own OpenLineage export. Today a route cannot say so: the emitter is
not started by the daemon, and no route key reads OpenLineage settings.

## Requirements

Each requirement has an acceptance check. A check is met by a test or by a stated manual procedure.

### Configuration

- **R1. A route configures its OpenLineage export.** A route with no OpenLineage configuration emits nothing,
  and behaves as it does today.
  *Check:* a route without the configuration sends no HTTP request to Marquez in an integration test.
- **R2. Configuration is validated at load.** Settings that cannot work are refused before the route starts:
  an export endpoint that is missing or not an absolute http(s) URL when export is enabled; a dead-letter
  sink that is not defined; any unknown setting.
  *Check:* one load test per refusal, each naming the route and the setting.
- **R3. Settings that are not defined in the route are refused, not defaulted silently** except the
  documented defaults (batch size, flush interval).
  *Check:* a route that omits a documented default loads with the documented value.

### Events

- **R4. A delivered message produces one COMPLETE event.** The event is emitted when the route's sink
  accepts the message, not when the message arrives.
  *Check:* a delivered message yields one COMPLETE with the route as job and the sink as output; a message
  that is not delivered yields none.
- **R5. A message sent to the route's error path produces one FAIL event.**
  *Check:* a message that fails a step and goes to `error_path` yields one FAIL event.
- **R6. A fan-out delivery produces one event with one output per sink.** Not one event per sink.
  *Check:* a route with two sinks yields one event with two outputs.
- **R7. A run ID is stable for a correlation ID.** A redelivery of the same message carries the same run ID.
  *Check:* two events for the same correlation ID carry the same run ID; two correlation IDs do not.
- **R8. No message content leaves the instance.** Events carry route names, dataset names, and schema field
  names and types only. No body, header, or field value.
  *Check:* an event for a message whose body contains a distinctive string contains no part of that string.

### Failure behaviour

- **R9. Delivery is never held back by OpenLineage.** A slow, down, or full export path does not delay or
  fail delivery to a sink.
  *Check:* with an export endpoint that never responds, message delivery latency is unchanged within a
  stated tolerance, and every message is delivered.
- **R10. A failed export is kept, not lost, when a dead-letter sink is configured.** The failed event is sent
  to that sink as a message.
  *Check:* an export to a closed port results in the event arriving at the dead-letter sink.
- **R11. Without a dead-letter sink, a failed export is logged and dropped.** The route keeps delivering.
  *Check:* the same failure with no dead-letter sink logs one line per event and the route still delivers.
- **R12. OpenLineage does not feed back into itself.** Messages the dead-letter sink receives are not emitted
  as lineage events, so a failing export cannot cause more events.
  *Check:* a route whose `on_export_failure` sink is itself an OpenLineage route produces no event for the
  dead-letter message.

### Identity and lifecycle

- **R13. Events name the instance.** The job namespace comes from the instance's identifier, so events from
  two instances of the same route can be told apart.
  *Check:* two instances with different identifiers produce events with different namespaces.
- **R14. The export stops cleanly.** On shutdown, queued events are flushed, or the ones that cannot be are
  logged.
  *Check:* a shutdown with events queued exports them, or logs each one not exported.
- **R15. A changed configuration takes effect like any other route change.** A running route whose
  OpenLineage configuration changes is restarted; an unchanged one keeps its exporter.
  *Check:* a configuration change restarts that route and no other.

### Non-functional

- **R16. Works in a single daemon and in the cluster example.** Each instance exports on its own.
- **R17. Tested against a real Marquez.** At least one integration test runs against a Marquez server in a
  container, gated by an environment variable the same way the LocalStack tests are.

## Non-goals

- Lineage for source-side events (a source emitting before delivery).
- Column-level lineage. Schema facets carry field names and types only.
- Hosting or operating Marquez.
- Replacing the lineage store. OpenLineage is an export; the store stays the record.

## Open decisions (owner)

Each has a proposed default. The design follows the default until the owner decides otherwise.

1. **Event types.** One COMPLETE per delivered message (default), or START and COMPLETE around each message?
2. **Queue full.** Drop and count, so delivery is never held back (default), or send the event to the
   dead-letter sink?
3. **Namespace.** Use the instance identifier, `DIMD_INSTANCE_ID` (default), or a `namespace:` setting?
4. **Run ID.** UUIDv5 of the correlation ID (default).
5. **Placement of the configuration.** A top-level `openlineage:` key in the route, as `retention_policy` and
   `subject_id_expr` are (default), or a `lineage:` block with `openlineage:` nested inside it? The language
   reference says nesting under `lineage:` is not read, and decision 0007 now refuses a `lineage:` key, so the
   nested form needs a rule change.
6. **Mode.** The M1.7 design used `mode: continuous | batch | off`. The default drops `mode` and uses
   `enabled: true | false`, since batching is a setting (`batch_size`, `flush_interval_ms`), not a mode.
