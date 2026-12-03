package amqp

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/engine"
	amqp "github.com/rabbitmq/amqp091-go"
)

// The source is started before the broker exists and must connect once it appears, then consume.
// Needs DIM_TEST_AMQP_URL. The test waits for the broker itself, so it can be started first and the
// broker brought up while it waits.
func TestLiveAMQPSourceWaitsForBrokerThenConsumes(t *testing.T) {
	url := os.Getenv("DIM_TEST_AMQP_URL")
	if url == "" {
		t.Skip("DIM_TEST_AMQP_URL not set: live broker wait test skipped")
	}
	queue := "wait-" + time.Now().Format("150405.000000")
	out := engine.NewChannel("wait-out", 10)
	src, err := NewAMQPSourceWithConfig(SourceConfig{URL: url, QueueName: queue, PrefetchCount: 1, ReconnectDelay: 200 * time.Millisecond}, out)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan error, 1)
	go func() { started <- src.Start(ctx) }()

	deadline := time.Now().Add(90 * time.Second)
	for {
		if src.HealthCheck(ctx) == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("source did not connect once the broker was up")
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Log("source connected after the broker came up")

	conn, err := amqp.Dial(url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		t.Fatal(err)
	}
	if err := ch.PublishWithContext(ctx, "", queue, false, false, amqp.Publishing{ContentType: "application/json", Body: []byte(`{"n":1}`)}); err != nil {
		t.Fatal(err)
	}
	recvCtx, recvCancel := context.WithTimeout(ctx, 15*time.Second)
	defer recvCancel()
	msg, err := out.Recv(recvCtx)
	if err != nil || msg == nil {
		t.Fatalf("published message did not arrive on the output channel: msg=%v err=%v", msg, err)
	}
	cancel()
	if err := src.Close(); err != nil {
		t.Fatal(err)
	}
	<-started
}
