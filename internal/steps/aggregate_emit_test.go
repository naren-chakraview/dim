package steps

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/engine"
)

// markStep adds "after": true to a map body, so a test can see that a step after the aggregate ran.
type markStep struct{}

func (markStep) Execute(ctx context.Context, msg *engine.Message) (*engine.Message, error) {
	if m, ok := msg.Body.(map[string]interface{}); ok {
		m["after"] = true
	}
	return msg, nil
}

func orderMsg(key string) *engine.Message {
	return engine.NewMessage(map[string]interface{}{"order_id": key}, "r", "v1")
}

// A group that completes on its timeout goes through the steps after the aggregate, then to the output.
func TestTimeoutFlushedGroupRunsTheStepsAfterTheAggregate(t *testing.T) {
	agg, err := NewAggregateStep(&AggregateSpec{
		CorrelationKey: "order_id", CompletionStrategy: "count", Count: 5, TimeoutMs: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	inCh := engine.NewChannel("in", 10)
	outCh := engine.NewChannel("out", 10)
	errCh := engine.NewChannel("err", 10)
	e := engine.NewExecutorWithErrorChannel("agg-timeout", inCh, outCh, errCh, []engine.Step{agg, markStep{}})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	go func() { _ = e.Run(ctx) }()

	for i := 0; i < 2; i++ {
		if err := inCh.Send(ctx, orderMsg("A")); err != nil {
			t.Fatal(err)
		}
	}

	out, err := outCh.Recv(ctx)
	if err != nil {
		t.Fatalf("no output for a group that completed on its timeout: %v", err)
	}
	body := out.Body.(map[string]interface{})
	if body["after"] != true {
		t.Errorf("the step after the aggregate did not run: body = %v", body)
	}
	if body["completion_trigger"] != "timeout" || body["count"] != 2 {
		t.Errorf("body = %v, want completion_trigger timeout and count 2", body)
	}
	if out.Metadata.CorrelationID == "" || out.Metadata.CorrelationID == "A" {
		t.Errorf("output correlation ID = %q, want one derived from the key and flush time", out.Metadata.CorrelationID)
	}
}

// Closing the input flushes the groups still held, as "drained", before the route stops.
func TestShutdownDrainsHeldGroups(t *testing.T) {
	agg, err := NewAggregateStep(&AggregateSpec{
		CorrelationKey: "order_id", CompletionStrategy: "count", Count: 5, TimeoutMs: 60000,
	})
	if err != nil {
		t.Fatal(err)
	}
	inCh := engine.NewChannel("in", 10)
	outCh := engine.NewChannel("out", 10)
	errCh := engine.NewChannel("err", 10)
	e := engine.NewExecutorWithErrorChannel("agg-drain", inCh, outCh, errCh, []engine.Step{agg, markStep{}})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for i := 0; i < 3; i++ {
		if err := inCh.Send(ctx, orderMsg("B")); err != nil {
			t.Fatal(err)
		}
	}
	inCh.Close()

	if err := e.Run(ctx); err != nil {
		t.Fatalf("Run: %v", err)
	}

	out, err := outCh.Recv(ctx)
	if err != nil {
		t.Fatalf("held group was not drained to the output: %v", err)
	}
	body := out.Body.(map[string]interface{})
	if body["completion_trigger"] != "drained" || body["count"] != 3 {
		t.Errorf("body = %v, want completion_trigger drained and count 3", body)
	}
}

// A group whose output cannot be built goes to the error path once, as a summary that names its members.
func TestGroupWithFailingOutputGoesToTheErrorPathWithItsMembers(t *testing.T) {
	agg, err := NewAggregateStep(&AggregateSpec{
		CorrelationKey: "order_id", CompletionStrategy: "count", Count: 5, TimeoutMs: 100,
		OutputExpr: "$assert(false, \"output refused\")",
	})
	if err != nil {
		t.Fatal(err)
	}
	inCh := engine.NewChannel("in", 10)
	outCh := engine.NewChannel("out", 10)
	errCh := engine.NewChannel("err", 10)
	e := engine.NewExecutorWithErrorChannel("agg-fail", inCh, outCh, errCh, []engine.Step{agg})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	go func() { _ = e.Run(ctx) }()

	for i := 0; i < 2; i++ {
		if err := inCh.Send(ctx, orderMsg("C")); err != nil {
			t.Fatal(err)
		}
	}

	dead, err := errCh.Recv(ctx)
	if err != nil {
		t.Fatalf("no dead letter for a group whose output failed: %v", err)
	}
	env, ok := dead.Body.(*engine.DeadLetterEnvelope)
	if !ok {
		t.Fatalf("error path body is %T, want a dead-letter envelope", dead.Body)
	}
	summary, ok := env.OriginalMessage.Body.(map[string]interface{})
	if !ok {
		t.Fatalf("summary body is %T, want a map", env.OriginalMessage.Body)
	}
	ids, ok := summary["member_correlation_ids"].([]string)
	if !ok || len(ids) != 2 {
		t.Errorf("member_correlation_ids = %v, want the two member IDs", summary["member_correlation_ids"])
	}
}

// The members' data can decide what output_expr gives, so a group whose output is not an object is an error of
// that group. The route keeps running: the next group is delivered.
func TestAnOutputThatIsNotAnObjectGoesToTheErrorPath(t *testing.T) {
	for _, c := range []struct {
		name  string
		count int // of messages that complete a group; a group of one with a count of 2 completes on its timeout
	}{{"by count", 1}, {"by timeout", 2}} {
		for kind, bad := range map[string]interface{}{"text": "x", "a number": 1.0, "a list": []interface{}{1.0, 2.0}, "null": "none"} {
			t.Run(c.name+", "+kind, func(t *testing.T) {
				agg, err := NewAggregateStep(&AggregateSpec{CorrelationKey: "order_id", CompletionStrategy: "count",
					Count: c.count, TimeoutMs: 100, OutputExpr: `messages[0].body.v = "none" ? null : messages[0].body.v`})
				if err != nil {
					t.Fatal(err)
				}
				inCh, outCh, errCh := engine.NewChannel("in", 10), engine.NewChannel("out", 10), engine.NewChannel("err", 10)
				e := engine.NewExecutorWithErrorChannel("agg-not-object", inCh, outCh, errCh, []engine.Step{agg})
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				go func() { _ = e.Run(ctx) }()

				send := func(key string, v interface{}) {
					if err := inCh.Send(ctx, engine.NewMessage(map[string]interface{}{"order_id": key, "v": v}, "r", "v1")); err != nil {
						t.Fatal(err)
					}
				}
				send("bad", bad)
				failed, err := errCh.Recv(ctx)
				if err != nil {
					t.Fatalf("nothing on the error path: %v", err)
				}
				if text := fmt.Sprintf("%+v", failed.Body); !strings.Contains(text, "output_expr must give an object") {
					t.Errorf("the error path has %s, want the reason", text)
				}
				send("good", map[string]interface{}{"id": "next"})
				out, err := outCh.Recv(ctx)
				if err != nil {
					t.Fatalf("the next group was not delivered: %v", err)
				}
				if body, ok := out.Body.(map[string]interface{}); !ok || body["id"] != "next" {
					t.Errorf("delivered %v, want the next group", out.Body)
				}
			})
		}
	}
}
