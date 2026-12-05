# Engine: split fan-out and aggregate output

**Status:** Draft for review. No code yet.
**Covers:** the executor changes needed before the split and aggregate steps can be wired into the route spec.

## Why this is needed

Both steps were written against an engine contract that does not exist:

- `SplitStep.Execute` returns `[]*engine.Message`. The `engine.Step` interface returns one `*engine.Message`
  (`internal/engine/executor.go:18`). A split cannot reach the next step.
- `AggregateStep` completes groups from timers, outside `Execute`. `flushGroup` builds the output and discards
  it (`internal/steps/aggregate.go`, `_, _ = as.buildAggregateOutput(...)`). Every aggregated message is lost today.

## Facts the design depends on

- The executor runs a message through the route's steps in order, then sends the result to `outputCh`
  (`executor.go`, `processMessageIteration`). A step returning `nil` drops the message; that is how filters work.
- Records are keyed by `CorrelationID` (`internal/factory/records.go:83`, `RecordID`). Two messages with the same
  correlation ID overwrite each other in the record store. Any split child must have its own ID.
- Retries happen per step (`executeStepWithRetry`). A retry re-runs that step on that message, not the whole route.
- The aggregate `count` strategy defaults to a 60-second timeout when none is given (`aggregate.go`, in `NewAggregateStep`).
  It does not refuse the route.

## 1. Split fan-out

**Recommended design.** A step may return several messages. The executor then runs the steps after the split once
for each child, in array order, inside the same worker.

- `engine` gets an optional interface: `FanOutStep { ExecuteFanOut(ctx, *Message) ([]*Message, error) }`.
  `SplitStep` implements it. Its existing `Execute` stays, so the current unit tests keep working.
- **Child identity.** Child `i` of message `M` gets `CorrelationID = M.CorrelationID + "#" + i` (zero-based).
  A new `Metadata.ParentCorrelationID` carries `M.CorrelationID`. The `SplitterFacet` already records the total and the index.
- **Failure of one child** sends only that child to the error path, as its own dead-letter envelope. Other children
  continue. Retrying the whole parent would re-send children that already succeeded, so it is not done.
- **Empty array** drops the parent with no output and no error. The observer counts it as a success, as a filter does.
- **Non-array input** follows `on_non_array` (`error_path` by default, or `skip`).
- **Ordering.** Children of one message reach the output in array order. Across messages there is no order, as today.
- **Nested splits** work by the same rule: a child can split again, and its children get `#`-suffixed IDs.

**Questions for review**

1. Child ID format `<parent>#<index>`: accept, or prefer a separate `child_id` field and keep `CorrelationID` as the parent's?
2. Cap on children per message (`max_children`, recommended default 1000)? Without a cap, one large array can hold a worker
   and a lot of memory. A message over the cap goes to the error path.
3. Recommended: a child that fails goes to the error path only. Accept?

## 2. Aggregate output

**Recommended design.** The executor gives an aggregate step an emit function when the route is built. A completed
group is emitted into the steps after the aggregate, then to the output, exactly like a fan-out child.

- The aggregate's `Execute` returns `nil` (the message is held). That is not a failure, so no retry and no error path.
- `Emit` is set by the executor on any step that implements `Emitter { SetEmit(func(ctx, *Message) error) }`.
  The factory does not need to know about the executor.
- **Emitted message** identity: `CorrelationID` of the group, which the step derives from the correlation key and the
  flush time. Its `AggregatorFacet` lists the member correlation IDs.
- **Triggers:** `count` reached, `timeout_ms` elapsed, `max_messages` reached (for time windows), and shutdown drain.
- **Shutdown.** The executor must call the aggregate's `Drain` when the route stops, so held groups are flushed.
  This is not wired today; the implementation must add it and test it.
- **Failure of an emitted group** (its later steps fail, or the output send fails): the group goes to the error path
  as one envelope listing its members. Its members are not retried one by one.
- **Restart.** Groups held in memory are lost on restart (accepted in the wiring design, D2.1). The loss is stated in the spec.

**Questions for review**

4. Emitted groups go through the steps after the aggregate (recommended), not straight to the output? The alternative
   means a translate after an aggregate would not run, which is surprising.
5. Shutdown drains held groups (recommended), or drops them with a log line? Draining can delay shutdown by up to one timeout.
6. Accept the 60-second default for `count` with no timeout, or require the author to state a timeout?

## Test plan

- Split: fan-out to N children reaches output in order; each child has a unique ID; a failing child goes to the error path alone; an empty array drops; `max_children` refuses over-cap.
- Aggregate: count completes and emits; timeout emits a partial group; shutdown drain emits held groups; an emitted group runs the steps after it;
  a failing emitted group goes to the error path once.
- Existing `split_test.go` and `aggregate_test.go` still pass against `Execute`.
- An end-to-end route with split then aggregate, run through `dimctl run`.

## Order of work

1. Engine: `FanOutStep` and `Emitter` interfaces, executor support, `ParentCorrelationID`. Tests with stub steps.
2. Aggregate: emit path, drain on stop, fix the discarded output. Tests.
3. Split: implement `FanOutStep`. Tests.
4. Schema, config and factory for both steps, then examples move out of `examples/pending/`.

Each step is a separate PR, so the executor change can be reviewed on its own.
