# 0005: Lineage retention names and write failures

- **Status:** Accepted
- **Date recorded:** 2026-12-06
- **Date accepted:** 2026-12-06
- **Decided by:** the repository owner (gundu)
- **Related:** `docs/lineage-and-purge-log.md`; `internal/daemon/lineage.go` (`retentionTable`, `newLineageWriter`); `internal/factory/records.go` (`retentionOf`); PR #161

## Context

Lineage rows now expire by a retention policy. A route names its policy with `retention_policy`, or
computes the name per message with `retention_policy_expr`. The daemon maps a name to a window:
`default` is `DIM_LINEAGE_RETENTION_DAYS` (30 unless set), and other names come from
`DIM_LINEAGE_RETENTION_POLICIES`.

Three cases had no decided behaviour: a name that is not configured, an expression that does not give
a name, and a lineage write that fails.

## Decision

1. **A lineage write that fails is logged, not retried.** The message is still delivered. Its row is
   missing, and the log line reads "record not kept", the same message used for records. A write failure
   never fails delivery.

2. **A policy name that is not configured keeps its rows for the `default` window.** The daemon logs a
   warning once for each such name. A name is not an error at load, because the windows are set in the
   daemon's environment and not in the route file.

3. **A `retention_policy_expr` that does not yield a string keeps nothing for that message.** The write
   is logged as not kept. A row under a window the message was not meant for is worse than no row.

*(2026-12-27: [0008](0008-kept-records-are-checked.md) narrows point 2. The management API knows the instance's
settings, so it refuses such a name at the write. Files are as above.)*

## Consequences

- A typo in a policy name shortens that route's retention to the default window. The warning names the
  name, so it can be found in the logs. Refusing it at load was considered and not chosen, because the
  daemon does not see the route file's names.
- A failed lineage write loses that row. The trade-off is that delivery never waits on or fails because
  of lineage. This is the behaviour the rest of the lineage path already had.
- `internal/lineage/retention.go` (`RetentionResolver`) is not used by the daemon. Removing it is a
  follow-up.
