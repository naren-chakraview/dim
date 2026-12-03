package amqp

import (
	"context"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/engine"
)

// deadURL points at a port nothing listens on. Building an adapter against it must not dial.
func deadURL(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	return fmt.Sprintf("amqp://guest:guest@127.0.0.1:%d/", port)
}

// within fails the test if fn does not return in d: a hang here is the bug, not a slow run.
func within(t *testing.T, d time.Duration, what string, fn func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		fn()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("%s did not return within %s", what, d)
	}
}

func TestAMQPSourceBuildsWithoutConnecting(t *testing.T) {
	src, err := NewAMQPSourceWithConfig(SourceConfig{URL: deadURL(t), QueueName: "q", PrefetchCount: 1}, engine.NewChannel("out", 1))
	if err != nil {
		t.Fatalf("building a source against an unreachable broker failed; it must connect in Start: %v", err)
	}
	// Never started: Close must not wait for a Start that never ran.
	within(t, 2*time.Second, "Close on a source that was never started", func() { src.Close() })
}

func TestAMQPSourceStartReturnsWhenCancelledWhileBrokerDown(t *testing.T) {
	src, err := NewAMQPSourceWithConfig(SourceConfig{URL: deadURL(t), QueueName: "q", PrefetchCount: 1, ReconnectDelay: 20 * time.Millisecond}, engine.NewChannel("out", 1))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	within(t, 3*time.Second, "Start while the broker is down", func() {
		if err := src.Start(ctx); err == nil {
			t.Error("Start returned nil with no broker")
		}
	})
	within(t, 2*time.Second, "Close after Start gave up", func() { src.Close() })
}

func TestAMQPSinkBuildsWithoutConnecting(t *testing.T) {
	sink, err := NewAMQPSinkWithConfig(SinkConfig{URL: deadURL(t), ExchangeName: "x", ExchangeType: "topic"})
	if err != nil {
		t.Fatalf("building a sink against an unreachable broker failed; it must connect on first write: %v", err)
	}
	within(t, 2*time.Second, "Close on a sink that never wrote", func() { sink.Close() })
}

func TestAMQPSinkWriteToDownBrokerFailsEachMessage(t *testing.T) {
	sink, err := NewAMQPSinkWithConfig(SinkConfig{URL: deadURL(t), ExchangeName: "x", ExchangeType: "topic"})
	if err != nil {
		t.Fatal(err)
	}
	defer sink.Close()
	msgs := []*engine.Message{
		{Body: map[string]interface{}{"n": 1}},
		{Body: map[string]interface{}{"n": 2}},
	}
	res := sink.Write(context.Background(), msgs...)
	if len(res) != 2 {
		t.Fatalf("got %d results for 2 messages", len(res))
	}
	for i, r := range res {
		if r.Success || r.Error == nil {
			t.Fatalf("message %d reported success with no broker", i)
		}
	}
}

// A missing exchange type is a configuration error: the broker refuses it, so it must fail at
// build time, not on the first write. Checking it needs no dial, so laziness does not hide it.
func TestAMQPSinkRefusesMissingExchangeTypeAtBuild(t *testing.T) {
	_, err := NewAMQPSinkWithConfig(SinkConfig{URL: deadURL(t), ExchangeName: "x"})
	if err == nil {
		t.Fatal("a sink with no exchange type built; the broker would refuse it on first write")
	}
}
