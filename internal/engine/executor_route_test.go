package engine

import (
	"context"
	"testing"
	"time"
)

// The output of an executor names the route that produced it, separately from the route
// the message arrived with: ingest's Metadata.Route is preserved, and ExecutedBy is what
// an error path needs.
func TestExecutorStampsItsRouteOnOutput(t *testing.T) {
	inputCh := NewChannel("in", 10)
	defer inputCh.Close()
	outputCh := NewChannel("out", 10)
	defer outputCh.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	executor := NewExecutor("billing", inputCh, outputCh, []Step{})
	go executor.Run(ctx)

	msg := NewMessage(map[string]interface{}{"id": 1}, "", "v1")
	if err := inputCh.Send(ctx, msg); err != nil {
		t.Fatal(err)
	}
	got, err := outputCh.Recv(ctx)
	if err != nil {
		t.Fatalf("no output: %v", err)
	}
	if got.Metadata.ExecutedBy != "billing" {
		t.Errorf("output ExecutedBy = %q, want the executing route %q", got.Metadata.ExecutedBy, "billing")
	}
}
