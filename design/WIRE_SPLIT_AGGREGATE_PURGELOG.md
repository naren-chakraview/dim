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

## Purge-log: decision and design update

**Decided by the owner:** lineage records carry metadata only, not message bodies or headers.

Corrections to the decisions above:

- **D3.1 is superseded.** The instance has no daemon config file. Its settings are `DIM_*` environment
  variables (`internal/daemon/daemon.go`, `internal/daemon/management.go`). The purge-log settings are
  environment variables too, for example `DIM_LINEAGE_PATH` (the store) and `DIM_PURGE_LOG_S3_BUCKET`.

**Design (see the questions below before code):**

- The daemon opens a lineage store when `DIM_LINEAGE_PATH` is set. Without it, nothing is recorded and no purge events are produced.
- One metadata row per delivered message: correlation ID, route, route version, contract version, ingested-at time,
  and the subject ID when the route defines `subject_id_expr`. No body and no headers. This matches
  `lineage.RecordLineage`, which stores the body and headers today, so it needs a metadata-only path.
- The purge-log reaper starts only when both the store and the S3 settings are present. A missing store with
  S3 settings refuses to start and names the setting.
- Retention (`retention_policy`) is started with the same store, because purge events come from it.

**Questions for the owner**

A. **Storage.** The existing store is a local database file. Each instance keeps its own, so purge evidence is per
   instance. In clustered mode (M3) that breaks the shared-state model. Accept a local file for now, or use the instance database?
B. **Subject IDs.** A subject ID is personal data in most cases. Is it allowed in the metadata row? Purge events and
   subject-based deletion need it, so without it those features do not work.
C. **S3 credentials.** Environment variables cannot hold `${SECRET:name}` references the way route files do. Options:
   (a) an env var naming a secret in the instance's secret domain, read through the secret provider, as the management API
   does; (b) plain env vars for the key pair, which puts a literal credential in the environment.
   Recommended: (a).

## Decisions (accepted in PR #148)

| Decision | Outcome |
| --- | --- |
| D1.1 split output | Each element is its own message, in array order. Accepted. |
| D1.2 non-array input | `error_path` by default. Accepted. |
| D2.1 aggregate restart | In-memory groups are lost on restart; documented in the spec. Accepted. |
| D2.2 count timeout | `count` aggregates **require** `timeout_ms`; the route is refused without it. The 60-second default is removed. To be reconsidered if authors find the requirement too strict; see `docs/decisions/0004-aggregate-count-requires-timeout.md`. |
| D3.1 purge-log location | Daemon-level settings (environment variables), not per route. Accepted. |
| D3.4 documented `export:` block | Removed from `docs/LANGUAGE_REFERENCE.md`. Accepted. |

Still open: **A** (purge evidence in a local per-instance store or in the instance database) and **B** (whether subject IDs
are allowed in lineage metadata rows). Purge-log wiring waits on both.

## Split and aggregate wiring: findings (PR for feat/wire-split-aggregate)

- **Empty array (open decision).** JSONata reports an empty array at a path the same way as a missing field, and no expression over the path can tell them apart (`$exists`, `[ ]` and `items[]` were all checked). So an empty array currently goes to the error path, like a missing field. The step's own comment says an empty array should produce no outputs. Options: (a) an empty array yields no outputs, and a missing field is then also silent; (b) keep the error path for both, as now; (c) ask the upstream to always send an array. Needs an owner decision.
- **One-element mapping.** A path that maps a one-element array returns a single value, so the step rejects it. Documented; the expression is wrapped in `[ ]`.
- **correlation_key runs on the body.** It is evaluated against `msg.Body`, not the `{body, headers, metadata}` wrapper that filter, split and translate use. Kept, because the aggregate tests and its output expression work the same way; the schema and reference say so.
- **Unknown keys inside a step are dropped, not refused.** The loader validates the typed struct, so an unknown key in any step (`filter` included) is silently ignored. This predates the change and is not fixed here.

## Purge-log questions: decisions

- **A (storage): accepted for now.** Purge evidence stays in a local store per instance. To be revisited when
  clustered mode needs shared purge evidence.
- **B (subject IDs): accepted with a change.** The metadata row carries a keyed hash of the subject ID, not the
  subject ID. The key is an HMAC-SHA256 key, held as a named secret (see C). A plain, unkeyed hash is not used:
  subject IDs are often guessable (sequential numbers, emails), so an unkeyed hash can be reversed by trying
  candidates. Purge by subject computes the same keyed hash from the subject it is given. Rotating the key
  breaks that lookup, so rotation is a separate decision.
- **C (S3 credentials): accepted, recommended option (a).** An environment variable names a secret in the
  instance's secret domain, read through the secret provider, as the management API reads its token.

## Purge-log: findings before implementation

Checking the code for the decided design found three gaps that need decisions first.

1. **The S3 export has never uploaded anything.** `PurgeLogReaper.exportBatch` builds the JSONL, logs it, and
   returns nil ("in production, would use S3 adapter here"). The M2.6.2 commit describes the export as
   implemented, but nothing is sent to S3.
2. **Expired purge evidence is not deleted.** The reaper's expiry step queries the expired rows and logs a count.
   Nothing removes them, so the 365-day retention in the example is not enforced.
3. **Lineage metadata rows have no deletion path.** `RecordLineage` sets `expires_at` to 30 days from write, and
   no reaper runs for lineage. Recording subject-linked metadata with no deletion would keep it indefinitely.
   The retention reaper (`internal/lineage/reaper.go`) is never started, and nothing configures the retention
   durations it needs.

Questions (none of these is decided yet):

- **Q-R (retention).** How long do lineage metadata rows and purge evidence live? My recommendation: one duration
  per kind, set by environment variables (`DIM_LINEAGE_RETENTION_DAYS`, default 30; `DIM_PURGE_LOG_RETENTION_DAYS`,
  default 365, as in the example). A route's `retention_policy` name would not change the duration yet.
- **Q-S (S3 credentials).** The secret named by `DIM_PURGE_LOG_S3_SECRET` holds a JSON object with
  `access_key_id` and `secret_access_key`, read through the secret provider in `DIM_PURGE_LOG_DOMAIN`. The alternative
  is the default AWS credential chain (instance role), which needs no secret. My recommendation: the secret, since
  you chose the secret provider for C.
- **Q-D (deletion).** Implement deletion of expired purge evidence, as the reaper's comment says it should?
  My recommendation: yes, with the Q-R durations.
