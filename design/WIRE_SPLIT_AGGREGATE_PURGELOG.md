# Wiring split, aggregate and purge-log export into the spec

**Status:** Draft for decision. No code yet.

Three pieces of code exist but no route or daemon setting can reach them:

| Piece | Code | What is missing |
| --- | --- | --- |
| Split step | `internal/steps/split.go`, tests | schema key, `StepSpec` field, factory builder |
| Aggregate step | `internal/steps/aggregate.go`, tests | same |
| Purge-log export | `internal/lineage/purgelog.go` (M2.6.2) | no caller of `NewPurgeLogReaper` outside tests; no config key |

The design doc for aggregate (`design/M2_1_AGGREGATOR_STEP.md`) and split (`design/M2_2_SPLITTER_STEP.md`)
still say "Design phase"; the purge-log doc says "M2.6.1 Design" above an implementation section.
Those status lines are updated as part of this work.

## 1. Split step

Shape (existing code): `split: { expr, output_expr?, on_non_array?: error_path|skip, on_error? }`.

Decisions:

- **D1.1 Output of a split.** Each element becomes its own message through the rest of the route.
  *Recommended:* yes, in the order of the array, with a `SplitterFacet` attached to the lineage record.
- **D1.2 Non-array input.** *Recommended:* `error_path` by default, as the code already does.

## 2. Aggregate step

Shape (existing code): `aggregate: { correlation_key, completion_strategy: count|time_window, count?, timeout_ms?, window_ms?, max_messages?, output_expr?, on_null_correlation?, on_error? }`.

The step holds groups in memory and completes them with timers.

Decisions:

- **D2.1 Restart.** Groups held in memory are lost on restart, and their messages are not redelivered.
  *Options:* (a) accept and document it; (b) persist groups in the lineage store and resume them at startup.
  *Recommended:* (a) for this change, with the loss stated in the spec. Persisting is a separate design.
- **D2.2 Groups that never complete.** A `count` group with no `timeout_ms` can wait forever.
  *Recommended:* require `timeout_ms` for `count`, or `max_messages`, so every group has a bound. The loader refuses a route without one.
- **D2.3 Output timing.** A group's output appears when it completes, not per input.
  *Recommended:* the output is one message per group, as the code does now.

## 3. Purge-log export

Existing code: a `PurgeLogReaper` that keeps purge evidence in the lineage store, warns before expiry,
and batches expiring entries to S3 as JSONL.

Facts that shape the decisions:

- The lineage store is a local database file (`lineage.Store.dbPath`), not the instance database.
- No daemon code builds the reaper.
- `docs/LANGUAGE_REFERENCE.md` (around lines 620–631) already documents an `export:` block on a route's
  `retention` section, with `s3_prefix`. The M2.6 example uses a different shape, `purge_log:` with `auto_export:`.
  Those two must become one.

Decisions:

- **D3.1 Where the setting lives.** *Options:* (a) a daemon-level `purge_log:` section in the instance
  config (the M2.6 example's shape); (b) the route's `retention` block, as the language reference already
  says. *Recommended:* (a). Purge evidence is per instance, not per route, and the reaper runs once.
- **D3.2 Default.** *Recommended:* off. Export starts only when the section is present, so no deployment
  starts writing to S3 by upgrading.
- **D3.3 S3 credentials.** *Recommended:* `${SECRET:name}` references only, resolved through the secret
  provider. No literal keys in the file, as with connections in the management API.
- **D3.4 The documented `export:` block.** *Recommended:* remove it from the language reference, since (a)
  replaces it, and say so in the PR.

## Open questions for the owner

1. D1.1–D1.2: accept the recommendations?
2. D2.1: accept losing in-flight aggregate groups on restart, documented, with persistence left for later?
3. D2.2: require `timeout_ms` or `max_messages` on every `count` aggregate?
4. D3.1: daemon-level section (recommended) or per-route?
5. D3.4: remove the documented `export:` block from the language reference?

## Plan once decided

One PR, `feat/wire-split-aggregate-purgelog`:

1. Schema: add `split` and `aggregate` to the step `oneOf`, `purge_log` to the daemon config; regenerate the capability manifest.
2. Config: `StepSpec` fields and the daemon's purge-log config.
3. Factory: build split and aggregate in `internal/steps/factory.go`; start the reaper when configured.
4. Tests: a route with split and aggregate runs end to end; a `count` aggregate without a bound is refused; purge export is off unless configured.
5. Examples: move `splitter-example.yaml`, `aggregator-example.yaml` and `M2_6_PURGE_LOG_EXPORT_EXAMPLE.yaml` back from `examples/pending/`, and remove them from the README there.
6. Docs: status lines in the three design docs; language reference.

## Findings from checking the code before implementing

These came from reading the code after the decisions above were accepted. They change the plan.

1. **Split does not fit the engine.** `SplitStep.Execute` returns `[]*engine.Message`. The executor's
   `Step` interface returns one `*engine.Message`. Fan-out needs an executor change: how children are
   numbered, how each child gets its own lineage, and how an error on one child is handled. D1.1 assumed
   this already worked.
2. **Aggregate loses every output today.** `AggregateStep.flushGroup` builds the output and then discards
   it (`_, _ = as.buildAggregateOutput(...)`). The code comment says production would "queue to output
   channel", and no such channel exists. D2.3 assumed the output reaches the next step. It does not. Fixing
   this is a bug fix, and it also needs the same engine change as split.
3. **Nothing in the daemon writes lineage or purge events.** `RecordLineage` and `RecordPurgeEvent` have
   no caller outside the lineage package and its tests. `NewReaper` (retention) has no caller either. The
   purge-log reaper exports what is in the purge-event table, so with no writer it exports nothing.
   Wiring export therefore means the daemon must record lineage for every message. That stores message
   bodies and headers (`insertLineage` takes both), which is a privacy and storage decision that needs its
   own sign-off. It is not a wiring task. D3.1 assumed the reaper had data to export.

## Revised plan

- Purge-log export: stop. It needs a decision on per-message lineage recording (finding 3) before it can be wired.
- Split and aggregate: stop. They need an engine change (finding 1) and a fix to aggregate output (finding 2).
  Each is a design question on its own, to be taken to the owner before code.
