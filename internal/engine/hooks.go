package engine

import (
	"context"
	"fmt"
	"log"
	"sync/atomic"
	"time"
)

// EmitFunc hands a message to the executor from outside Execute, for example from a timer. The message
// runs through the steps after the emitting step, then to the output. A non-nil err means the step could
// not build the message: msg (a summary for the error path) is dead-lettered with err instead.
type EmitFunc func(ctx context.Context, msg *Message, err error)

// Emitter is implemented by a step that produces messages outside Execute. The executor calls SetEmit
// once, when the route is built, before any message is processed.
type Emitter interface {
	SetEmit(EmitFunc)
}

// Drainer is implemented by a step that holds messages (such as aggregate groups) and can flush them.
// The executor calls Drain when it stops, so held messages reach the output before the route ends.
type Drainer interface {
	Drain(ctx context.Context, timeout time.Duration) error
}

// stepDrainTimeout bounds how long shutdown waits for a step to flush the messages it holds.
const stepDrainTimeout = 30 * time.Second

// wireStepHooks gives every Emitter step in the route its emit function.
func (e *Executor) wireStepHooks() {
	for i, st := range e.steps {
		if em, ok := st.(Emitter); ok {
			index := i
			em.SetEmit(func(ctx context.Context, msg *Message, err error) {
				e.emitFrom(ctx, index, msg, err)
			})
		}
	}
}

// emitFrom runs a message produced outside Execute by the step at index i through the steps after it,
// then delivers the outcomes. It counts as in flight while it runs, so shutdown waits for it.
func (e *Executor) emitFrom(ctx context.Context, i int, msg *Message, err error) {
	atomic.AddInt32(&e.inFlightCount, 1)
	defer atomic.AddInt32(&e.inFlightCount, -1)

	var outcomes []stepOutcome
	if err != nil {
		outcomes = []stepOutcome{{input: msg, err: fmt.Errorf("step %d in executor %q failed: %w", i, e.name, err), failedStep: i}}
	} else {
		outcomes = e.runSteps(ctx, msg, i+1)
	}
	e.deliver(ctx, 0, outcomes)
}

// drainSteps flushes what each Drainer step holds, so it reaches the output before the executor stops.
// It uses its own context, because the run's context is already cancelled when shutdown starts.
func (e *Executor) drainSteps() {
	for _, st := range e.steps {
		d, ok := st.(Drainer)
		if !ok {
			continue
		}
		if err := d.Drain(context.Background(), stepDrainTimeout); err != nil {
			log.Printf("[WARN] Executor %q: a step did not drain: %v", e.name, err)
		}
	}
}

// deliver sends each outcome: failures to the error path as dead letters, delivered messages to the output.
func (e *Executor) deliver(ctx context.Context, workerID int, outcomes []stepOutcome) {
	for _, o := range outcomes {
		if o.err != nil {
			e.sendDeadLetter(ctx, workerID, o)
			continue
		}
		// A dropped message (e.g., a filter rejection) is not sent to output
		if o.result == nil {
			continue
		}
		// Send successful result to output. ExecutedBy names this route, so a sink that
		// cannot deliver it can send it to this route's error path (M7.1).
		o.result.Metadata.ExecutedBy = e.name
		if err := e.outputCh.Send(ctx, o.result); err != nil {
			log.Printf("[DEBUG] Executor %q worker %d output send failed: %v", e.name, workerID, err)
		}
	}
}
