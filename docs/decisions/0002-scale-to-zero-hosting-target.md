# 0002: Hosting target for the scale-to-zero acceptance test

- **Status:** Pending
- **Date recorded:** 2026-12-03
- **Owner of the decision:** the repository owner (gundu)
- **Milestone:** Phase 8, M8.5 (scale to zero)
- **Related:** PR #117 (in-repo part, merged); `docs/FOOTPRINT_BASELINE.md`

## Context

M8.5's acceptance criteria include one item that cannot be proven from the repository alone:

> The harness can wake a scaled-to-zero instance with a webhook or a scheduled tick, proven by
> actually scaling an instance to zero and sending it a real webhook.

The in-repo part is merged (PR #117): broker and database connections are lazy, the metrics
startup sleep is gone, and the REST checkpoint is in the instance database. Idle footprint with an
AMQP output is measured (about 28.8 MB RSS, zero broker connections while idle). Cold start is
unchanged at roughly 120 to 140 ms.

The plan does not name a hosting target. The live proof needs one: a platform where an instance can
be scaled to zero and then woken by a real request or a scheduled tick. Until one is chosen, that
acceptance item is **not met**, and M8.5 should not be marked done.

## Question to decide

1. **Which platform** the scale-to-zero proof runs on. Candidates, with the trade-off each brings:
   - *Container platform with scale-to-zero* (managed serverless containers, or an autoscaler that
     supports zero replicas on Kubernetes). Closest to a hosted pilot; most setup; the wake path is
     the platform's (request-triggered), so the harness owns only the webhook.
   - *Socket activation on a single host* (systemd socket activation or a similar supervisor that
     starts the process on the first connection). Cheapest to prove locally; it does not exercise a
     hosted network path, so it proves the wake mechanism but not the hosting model.
   - *Scheduled wake only* (a timer or cron starts the instance for a tick, then it exits when idle).
     Proves the tick path; does not cover webhooks.
2. **Which wake trigger is primary**: a webhook (needs the platform to route requests to a stopped
   instance) or a scheduled tick (needs only a timer). The plan allows either. Pick one for the proof;
   the other can follow.
3. **Who owns the wake path**: dim, or the harness that calls it. The plan implies the harness, but
   the decision also decides what dim must expose (for example a readiness endpoint that the
   platform checks before routing traffic).
4. **Whether to split the milestone**: prove the tick path now on the cheapest target, and defer the
   webhook proof to the hosted pilot. This is the option to choose if the hosted platform is not
   chosen yet.

## Consequences of each answer

- A managed or Kubernetes target means the readiness endpoint (`/ready` on the probe listener,
  decision 0001) must report not-ready until the instance has loaded its routes. That behaviour
  already exists; the proof would confirm it under a real platform's health checks.
- A socket-activation or timer target does not need a platform account, so the proof could run in
  this repository's CI. It would not show that the hosted pilot works.
- Until this is decided, the M8.5 acceptance item stays open and the milestone is not closed. Work on
  the other items can continue.

## Not decided here

- Which cloud or hosting vendor the pilot uses. This record asks only for the proof target.
- The wake-up latency budget. It should be set after the first measurement on the chosen target.

## Pending action

When the platform is chosen, record the choice in this file, set the status to Accepted, and open an
M8.5 follow-up PR that adds the proof. Its evidence should include the scale-to-zero state before and
after the request, the real webhook or tick that woke the instance, and the time to first handled
message.
