package engine

import (
	"context"
	"testing"
	"time"
)

// slowStep takes a fixed time per message, so messages queue behind it.
type slowStep struct{ d time.Duration }

func (s slowStep) Execute(ctx context.Context, msg *Message) (*Message, error) {
	time.Sleep(s.d)
	return msg, nil
}

// A generation's drain waits for the messages queued for its executor, not only the ones being
// processed. Shutdown cancels after the drain; a message still queued at that point is lost.
func TestDrainWaitsForMessagesQueuedBehindTheExecutor(t *testing.T) {
	const n = 30
	in := NewChannel("drain-in", 100)
	out := NewChannel("drain-out", 100)
	ex := NewExecutorWithWorkers("drain", in, out, nil, []Step{slowStep{d: 20 * time.Millisecond}}, []string{"slow"}, 1)
	gm := NewGenerationManager("drain", ex, "v1", 3)

	runCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go ex.Run(runCtx)

	for i := 0; i < n; i++ {
		if err := gm.GetActiveInputChannel().Send(runCtx, NewMessage(map[string]interface{}{"i": i}, "drain", "")); err != nil {
			t.Fatal(err)
		}
	}

	drainCtx, drainCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer drainCancel()
	if err := gm.DrainAll(drainCtx, 10*time.Second); err != nil {
		t.Fatalf("drain: %v", err)
	}
	// Shutdown cancels only now, after the drain.
	cancel()

	got := 0
	for out.TryRecv() != nil {
		got++
	}
	if got != n {
		t.Fatalf("after drain and cancel, %d of %d messages were written; the rest were queued and lost", got, n)
	}
}
