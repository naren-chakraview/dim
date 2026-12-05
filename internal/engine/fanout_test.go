package engine

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// fanStub is a FanOutStep whose children come from a function of the input.
type fanStub struct {
	children func(*Message) ([]*Message, error)
}

func (f fanStub) Execute(ctx context.Context, msg *Message) (*Message, error) {
	return nil, errors.New("the executor must call ExecuteFanOut on a fan-out step, not Execute")
}

func (f fanStub) ExecuteFanOut(ctx context.Context, msg *Message) ([]*Message, error) {
	return f.children(msg)
}

// childrenOf returns n messages whose bodies are 0..n-1, each on the same route as the parent.
func childrenOf(n int) func(*Message) ([]*Message, error) {
	return func(parent *Message) ([]*Message, error) {
		out := make([]*Message, 0, n)
		for i := 0; i < n; i++ {
			out = append(out, NewMessage(i, parent.Metadata.Route, parent.Metadata.RouteVersion))
		}
		return out, nil
	}
}

func TestFanOutDeliversEachChildThroughTheRemainingSteps(t *testing.T) {
	parent := NewMessage(nil, "r", "v1")
	steps := []Step{
		fanStub{children: childrenOf(3)},
		&mockStep{transformFn: func(m *Message) *Message {
			m.Body = m.Body.(int) * 10
			return m
		}},
	}
	e := NewExecutor("fan", NewChannel("in", 1), NewChannel("out", 1), steps)

	outs, err := e.ProcessMessageAll(context.Background(), parent)
	if err != nil {
		t.Fatalf("ProcessMessageAll: %v", err)
	}
	if len(outs) != 3 {
		t.Fatalf("got %d outputs, want 3", len(outs))
	}
	for i, o := range outs {
		if o.Body != i*10 {
			t.Errorf("child %d body = %v, want %d: the step after the fan-out did not run, or order changed", i, o.Body, i*10)
		}
		wantID := fmt.Sprintf("%s#%d", parent.Metadata.CorrelationID, i)
		if o.Metadata.CorrelationID != wantID {
			t.Errorf("child %d CorrelationID = %q, want %q", i, o.Metadata.CorrelationID, wantID)
		}
		if o.Metadata.ParentCorrelationID != parent.Metadata.CorrelationID {
			t.Errorf("child %d ParentCorrelationID = %q, want the parent's", i, o.Metadata.ParentCorrelationID)
		}
	}
}

func TestFanOutNestedChildrenGetNestedIDs(t *testing.T) {
	parent := NewMessage(nil, "r", "v1")
	steps := []Step{
		fanStub{children: childrenOf(2)},
		fanStub{children: childrenOf(2)},
	}
	e := NewExecutor("nested", NewChannel("in", 1), NewChannel("out", 1), steps)

	outs, err := e.ProcessMessageAll(context.Background(), parent)
	if err != nil {
		t.Fatalf("ProcessMessageAll: %v", err)
	}
	want := []string{"#0#0", "#0#1", "#1#0", "#1#1"}
	if len(outs) != len(want) {
		t.Fatalf("got %d outputs, want %d", len(outs), len(want))
	}
	for i, o := range outs {
		if got := o.Metadata.CorrelationID; got != parent.Metadata.CorrelationID+want[i] {
			t.Errorf("output %d CorrelationID = %q, want suffix %q", i, got, want[i])
		}
	}
}

func TestFanOutEmptyArrayDropsTheMessage(t *testing.T) {
	steps := []Step{fanStub{children: childrenOf(0)}}
	e := NewExecutor("empty", NewChannel("in", 1), NewChannel("out", 1), steps)

	outs, err := e.ProcessMessageAll(context.Background(), NewMessage(nil, "r", "v1"))
	if err != nil {
		t.Fatalf("an empty fan-out is not an error: %v", err)
	}
	if len(outs) != 0 {
		t.Fatalf("got %d outputs, want none", len(outs))
	}
}

func TestProcessMessageRefusesAFanOutWithSeveralOutputs(t *testing.T) {
	steps := []Step{fanStub{children: childrenOf(2)}}
	e := NewExecutor("single", NewChannel("in", 1), NewChannel("out", 1), steps)

	if _, err := e.ProcessMessage(context.Background(), NewMessage(nil, "r", "v1")); err == nil {
		t.Fatal("ProcessMessage returned a result for a message with two outputs")
	}
}

// A failing child goes to the error path on its own. Its siblings still reach the output.
func TestFailedFanOutChildGoesToTheErrorPathAlone(t *testing.T) {
	inCh := NewChannel("in", 4)
	outCh := NewChannel("out", 4)
	errCh := NewChannel("err", 4)
	steps := []Step{
		fanStub{children: childrenOf(3)},
		failOnBody{body: 1},
	}

	e := NewExecutorWithErrorChannel("err-alone", inCh, outCh, errCh, steps)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	go func() { _ = e.Run(ctx) }()

	if err := inCh.Send(ctx, NewMessage(nil, "r", "v1")); err != nil {
		t.Fatal(err)
	}

	// One reader per channel, so no receive is abandoned with a message in hand.
	outs := make(chan *Message, 10)
	dead := make(chan *Message, 10)
	go readAll(ctx, outCh, outs)
	go readAll(ctx, errCh, dead)

	var outputs, deadCount int
	for outputs+deadCount < 3 {
		select {
		case <-outs:
			outputs++
		case <-dead:
			deadCount++
		case <-ctx.Done():
			t.Fatalf("timed out: %d outputs, %d dead letters", outputs, deadCount)
		}
	}
	if outputs != 2 || deadCount != 1 {
		t.Fatalf("outputs=%d dead=%d, want 2 and 1", outputs, deadCount)
	}
}

// failOnBody fails the message whose body is the given int, and passes the others through.
type failOnBody struct{ body int }

func (f failOnBody) Execute(ctx context.Context, msg *Message) (*Message, error) {
	if msg.Body == f.body {
		return nil, errors.New("child refused")
	}
	return msg, nil
}

// readAll forwards every message from ch to out until the context ends.
func readAll(ctx context.Context, ch *Channel, out chan<- *Message) {
	for {
		m, err := ch.Recv(ctx)
		if err != nil {
			return
		}
		out <- m
	}
}
