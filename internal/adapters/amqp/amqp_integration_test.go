package amqp

import (
	"context"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/naren-chakraview/dim/internal/engine"
)

// TestAMQPSourceBasic tests basic AMQP source consumption
// NOTE: Requires a running AMQP broker (RabbitMQ) at localhost:5672
// Skipped if broker is not available
func TestAMQPSourceBasic(t *testing.T) {
	requireBroker(t, "amqp://guest:guest@localhost:5672/")
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	url := "amqp://guest:guest@localhost:5672/"
	queueName := "test-queue-" + time.Now().Format("20060102150405")
	const exchange = "test-exchange"

	// The source binds its queue to the exchange, so the exchange must exist first. The sink
	// connects and declares it on first write, not at construction, so declare it here with the
	// sink's settings (topic, durable). The source and sink must share the exchange, or the broker
	// returns the published message as unroutable.
	sink, err := NewAMQPSink(url, exchange)
	if err != nil {
		t.Skipf("AMQP broker not available: %v", err)
	}
	defer sink.Close()

	declConn, err := amqp.Dial(url)
	if err != nil {
		t.Skipf("AMQP broker not available: %v", err)
	}
	declCh, err := declConn.Channel()
	if err != nil {
		declConn.Close()
		t.Fatalf("open channel to declare exchange: %v", err)
	}
	if err := declCh.ExchangeDeclare(exchange, "topic", true, false, false, false, nil); err != nil {
		declConn.Close()
		t.Fatalf("declare exchange: %v", err)
	}
	declCh.Close()
	declConn.Close()

	outChan := engine.NewChannel("amqp-test", 10)
	source, err := NewAMQPSourceWithConfig(SourceConfig{
		URL:            url,
		QueueName:      queueName,
		ExchangeName:   exchange,
		RoutingKey:     "",
		Durable:        true,
		AutoDelete:     false,
		AutoAck:        false,
		PrefetchCount:  10,
		ReconnectDelay: 5 * time.Second,
		ConnectionName: "dim-amqp-source",
	}, outChan)
	if err != nil {
		t.Skipf("AMQP broker not available: %v", err)
	}
	defer source.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Start source in goroutine
	errChan := make(chan error, 1)
	go func() {
		errChan <- source.Start(ctx)
	}()

	// The queue is declared and bound when the source connects (in Start), so wait for that: a
	// message published before the binding is unroutable and the broker drops it.
	for source.HealthCheck(ctx) != nil {
		if ctx.Err() != nil {
			t.Fatal("source did not connect before the test deadline")
		}
		time.Sleep(20 * time.Millisecond)
	}

	// Publish a test message
	testMsg := engine.NewMessage(`{"test": "data"}`, "test", "v1")
	// Write returns one result per message, not an error.
	results := sink.Write(ctx, testMsg)
	if len(results) != 1 || !results[0].Success {
		t.Fatalf("failed to publish message: %+v", results)
	}

	// Consume message from source
	receivedMsg, err := outChan.Recv(ctx)
	if err != nil {
		t.Fatalf("failed to receive message: %v", err)
	}

	if receivedMsg == nil {
		t.Fatal("received nil message")
	}

	// Verify message content
	// The source decodes a JSON body, so the received body is the parsed object.
	body, ok := receivedMsg.Body.(map[string]interface{})
	if !ok || body["test"] != "data" {
		t.Errorf("message body mismatch: got %#v, want {test: data}", receivedMsg.Body)
	}

	cancel()
	<-errChan
}

// TestAMQPSinkMetrics tests sink metrics collection
func TestAMQPSinkMetrics(t *testing.T) {
	requireBroker(t, "amqp://guest:guest@localhost:5672/")
	sink, err := NewAMQPSinkWithConfig(SinkConfig{
		URL:          "amqp://guest:guest@localhost:5672/",
		ExchangeName: "metrics-test-exchange",
		ExchangeType: "direct",
	})
	if err != nil {
		t.Skipf("AMQP broker not available: %v", err)
	}
	defer sink.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Try to write a message
	msg := engine.NewMessage(`{"key": "value"}`, "test", "v1")
	sink.Write(ctx, msg)

	// Get metrics
	metrics := sink.GetMetrics()
	if metrics == nil {
		t.Fatal("metrics are nil")
	}

	// Verify metric fields exist
	if _, ok := metrics["messages_published"]; !ok {
		t.Errorf("messages_published metric missing")
	}
	if _, ok := metrics["messages_failed"]; !ok {
		t.Errorf("messages_failed metric missing")
	}

	cancel()
}

// TestAMQPSourceClose tests graceful shutdown
func TestAMQPSourceClose(t *testing.T) {
	requireBroker(t, "amqp://guest:guest@localhost:5672/")
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	url := "amqp://guest:guest@localhost:5672/"
	queueName := "close-test-queue-" + time.Now().Format("20060102150405")

	outChan := engine.NewChannel("amqp-close-test", 10)
	source, err := NewAMQPSource(url, queueName, outChan)
	if err != nil {
		t.Skipf("AMQP broker not available: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	// Start source
	errChan := make(chan error, 1)
	go func() {
		errChan <- source.Start(ctx)
	}()

	// Give it time to start
	time.Sleep(100 * time.Millisecond)

	// Cancel context to trigger shutdown
	cancel()

	// Wait for source to finish
	select {
	case err := <-errChan:
		if err != context.Canceled {
			t.Logf("source stopped with: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("source did not stop after context cancellation")
	}

	// Close should not panic
	if err := source.Close(); err != nil {
		t.Logf("close error (may be expected): %v", err)
	}
}

// BenchmarkAMQPMessageConversion benchmarks message conversion performance
func BenchmarkAMQPMessageConversion(b *testing.B) {
	requireBroker(b, "amqp://guest:guest@localhost:5672/")
	sink, err := NewAMQPSink("amqp://guest:guest@localhost:5672/", "bench-exchange")
	if err != nil {
		b.Skipf("AMQP broker not available: %v", err)
	}
	defer sink.Close()

	msg := engine.NewMessage(`{"id": "test-123", "data": "benchmark"}`, "bench", "v1")
	msg.Headers["amqp_routing_key"] = "bench.key"
	msg.Headers["custom_header"] = "value"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = sink.Write(context.Background(), msg)
	}
}

// requireBroker skips the test when no broker answers at url. The adapters connect lazily now, so
// a missing broker no longer fails construction; these tests must skip explicitly to stay skipped.
func requireBroker(tb testing.TB, url string) {
	tb.Helper()
	conn, err := amqp.DialConfig(url, amqp.Config{Dial: amqp.DefaultDial(2 * time.Second)})
	if err != nil {
		tb.Skipf("AMQP broker not available: %v", err)
	}
	conn.Close()
}
