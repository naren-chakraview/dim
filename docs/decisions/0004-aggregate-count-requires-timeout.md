# 0004: An aggregate with the count strategy must set a timeout

- **Status:** Accepted
- **Date recorded:** 2026-12-05
- **Date accepted:** 2026-12-05
- **Decided by:** the repository owner (gundu)
- **Related:** `design/WIRE_SPLIT_AGGREGATE_PURGELOG.md` (decision D2.2); `design/ENGINE_FANOUT_AND_AGGREGATE_OUTPUT.md`

## Context

An aggregate step with the `count` strategy completes a group when it has `count` messages. A group that
never fills would wait forever, and its messages would be held without any output.

The code gave such a group a 60-second timeout by default, so the route started and the author was never
told. The owner decided the timeout should be required.

## Decision

A `count` aggregate must set `timeout_ms`, of at least 100. A route that does not is refused when it loads.
When the timeout passes, the group completes with the messages it holds, and its trigger is `timeout`.

The default of 60 seconds is removed.

## Consequences

- Authors must state how long a group may wait. The route spec will say so when the aggregate step is wired in (a later PR).
- Today no route can reach the aggregate step, so no existing route is affected. The step's own constructor enforces the rule.

## Reconsider if

Authors find the requirement too strict, for example if a route should wait indefinitely by design. The
alternative to weigh then is a `max_messages` bound alone, which is the time-window strategy's safety valve,
not a time limit. Either change would be a new decision, recorded in this folder.
