# Model calls avoided: harness-reported, idempotent, tied to a successful call

**Status:** decided (answers received); implementation follows in a separate PR.
**Milestone:** M9.1 usage counters (`design/phase-6-10-implementation-plan.md`).

## Problem

The usage counter `model_calls_avoided` has no source, so it reads zero. dim cannot observe
whether a model call would have happened: the harness makes that decision, not dim. The harness
therefore reports the avoided calls, and dim accepts a report only when it matches a function call
that actually succeeded.

## Decisions

| # | Question | Decision |
| --- | --- | --- |
| 1 | Idempotency key | `correlation_id` (the message or run the decision was for). No harness-supplied report ID. |
| 2 | Verify before accepting? | Yes. A report is accepted only if a successful function call exists for `(module_hash, correlation_id)`. |
| 3 | Cap per report | None for now. Revisit if it becomes an issue. |

## Interface

A management tool, served over MCP and A2A like the others (`design` reuses the shared dispatcher):

`report_avoided_model_calls`

| Argument | Type | Rule |
| --- | --- | --- |
| `module_hash` | string | A stored version of the function. The harness sends the hash the pin resolved to. |
| `correlation_id` | string | The message or run the harness skipped a model call for. Must match the correlation ID the function ran under. |
| `count` | integer | At least 1. No upper bound (decision 3). |

Result: `{"module_hash", "correlation_id", "count", "status": "recorded" | "already_recorded"}`.

## Behaviour

1. **Role.** Requires `usage:report` (new), checked before the database is read. `functions:read`
   does not grant it.
2. **Precondition.** A row exists in `function_successes` for `(module_hash, correlation_id)`. If not:
   refused, `no successful call of this module for this correlation_id`. The harness should report
   after the message has completed.
3. **Idempotency.** `model_call_reports` is keyed by `(module_hash, correlation_id)`.
   - No existing row: insert and add `count` to `function_usage.model_calls_avoided`, in one
     transaction. Status `recorded`.
   - Existing row with the same `count`: no change. Status `already_recorded`.
   - Existing row with a different `count`: refused with `a different count is already recorded for
     this correlation_id`. The first report stands.
4. **Module must be stored.** Enforced by the foreign key to `function_modules`.

## Data

Migration `0007_model_calls.sql`:

- `function_successes(module_hash, correlation_id, succeeded_at, PRIMARY KEY(module_hash, correlation_id))`
  with a foreign key to `function_modules(hash)`. Written by the function step on each successful call,
  `ON CONFLICT DO NOTHING`.
- `model_call_reports(module_hash, correlation_id, count, reported_at, PRIMARY KEY(module_hash, correlation_id))`
  with the same foreign key.

Both tables go into the migration test's sorted `wantTables` list.

**Retention (default, flagged for review):** `function_successes` rows older than 7 days are purged by
the existing purge loop. A report older than that is refused, which is the window the harness has to
report in. `model_call_reports` is kept, since it is the record of the claim.

## Cost

The function step gains one insert per successful call. This adds to the per-message cost measured in
PR #137 (about 1 ms). The benchmark is re-run after this change and the number reported.

## Out of scope

- Counting calls that succeeded but whose message later failed downstream. The report claims the function
  worked, not that the message was delivered.
- A cap or rate limit on reports (decision 3).
- Source-side verification of `count` against harness logs.

## Acceptance

1. A report for a successful call increments `model_calls_avoided` by `count`.
2. A repeat with the same count does not change the total.
3. A repeat with a different count is refused, and the total is unchanged.
4. A report with no successful call for that correlation ID is refused, and nothing changes.
5. A report for a module that is not stored is refused.
6. A credential without `usage:report` is refused before the database is read.
7. The MCP and A2A paths give the same result (the shared dispatcher).
8. A successful function call writes a `function_successes` row; a failed call does not.
9. Per-message overhead re-measured and reported.
