package factory

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/broker"
	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/secrets"
)

// startBridgedSink builds a bridged output sink from config and runs it on its input channel.
func startBridgedSink(t *testing.T, ctx context.Context, spec config.SinkSpec, in *engine.Channel, dl *deadLetters, resolver *secrets.Resolver) {
	t.Helper()
	sink, err := buildSinkAdapter(ctx, "output", spec, in, "", "orders", resolver, dl)
	if err != nil {
		t.Fatalf("buildSinkAdapter: %v", err)
	}
	go func() { _ = sink.Start(ctx) }()
	t.Cleanup(func() { _ = sink.Stop() })
}

func failingEndpoint(t *testing.T, code int) (*httptest.Server, *int32) {
	t.Helper()
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&n, 1)
		io.Copy(io.Discard, r.Body)
		w.WriteHeader(code)
	}))
	t.Cleanup(srv.Close)
	return srv, &n
}

// A message whose output delivery has failed after every attempt goes to its route's error
// path as a dead-letter envelope. It is not logged and dropped.
func TestFailedOutputDeliveryGoesToErrorPath(t *testing.T) {
	srv, hits := failingEndpoint(t, http.StatusServiceUnavailable)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	dl := newDeadLetters()
	errCh := engine.NewChannel("orders-errors", 10)
	dl.register("orders", errCh)

	in := engine.NewChannel("executor-to-output", 10)
	defer in.Close()
	spec := config.SinkSpec{Type: "http", URL: srv.URL, Extra: map[string]interface{}{
		"max_attempts": 3, "initial_backoff_ms": 1, "max_backoff_ms": 5,
	}}
	startBridgedSink(t, ctx, spec, in, dl, secrets.NewResolver(secrets.NewInMemoryStore()))

	msg := &engine.Message{Body: map[string]interface{}{"id": 7}, Metadata: engine.Metadata{
		CorrelationID: "order-7", ExecutedBy: "orders",
	}}
	if err := in.Send(ctx, msg); err != nil {
		t.Fatal(err)
	}

	recvCtx, cancelRecv := context.WithTimeout(ctx, 5*time.Second)
	defer cancelRecv()
	got, err := errCh.Recv(recvCtx)
	if err != nil || got == nil {
		t.Fatalf("no dead letter arrived on the error path: %v", err)
	}
	if got.Metadata.Stage != "error_path" {
		t.Errorf("stage = %q, want error_path", got.Metadata.Stage)
	}
	env, ok := got.Body.(*engine.DeadLetterEnvelope)
	if !ok {
		t.Fatalf("error path body is %T, want *engine.DeadLetterEnvelope", got.Body)
	}
	if env.OriginalMessage == nil || env.OriginalMessage.Metadata.CorrelationID != "order-7" {
		t.Errorf("envelope does not carry the original message: %+v", env.OriginalMessage)
	}
	if !strings.Contains(env.Error, "gave up after 3 attempts") {
		t.Errorf("envelope error = %q, want it to say the attempts ran out", env.Error)
	}
	if env.FailedStepType != "sink:output" {
		t.Errorf("failed step type = %q, want sink:output", env.FailedStepType)
	}
	if env.RetryAttempt != 3 {
		t.Errorf("retry attempt = %d, want 3", env.RetryAttempt)
	}
	if n := atomic.LoadInt32(hits); n != 3 {
		t.Errorf("endpoint saw %d attempts, want 3", n)
	}
}

// A message that lands is never sent to the error path.
func TestDeliveredOutputDoesNotReachErrorPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	dl := newDeadLetters()
	errCh := engine.NewChannel("orders-errors", 10)
	dl.register("orders", errCh)

	in := engine.NewChannel("executor-to-output", 10)
	defer in.Close()
	startBridgedSink(t, ctx, config.SinkSpec{Type: "http", URL: srv.URL}, in, dl, secrets.NewResolver(secrets.NewInMemoryStore()))

	in.Send(ctx, &engine.Message{Body: map[string]interface{}{"ok": true}, Metadata: engine.Metadata{CorrelationID: "c", ExecutedBy: "orders"}})

	recvCtx, cancelRecv := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancelRecv()
	if got, err := errCh.Recv(recvCtx); err == nil && got != nil {
		t.Fatalf("a delivered message reached the error path: %+v", got.Body)
	}
}

// A message from a route with no error_path has nowhere to go. That is reported loudly
// with its correlation ID, and dl.route says it was not placed.
func TestDeadLetterWithoutErrorPathIsReported(t *testing.T) {
	dl := newDeadLetters()
	dl.register("orders", engine.NewChannel("e", 1))
	ok := dl.route(context.Background(), "output", &engine.Message{Metadata: engine.Metadata{ExecutedBy: "billing"}}, nil, 1)
	if ok {
		t.Error("a route with no error path reported the message as placed")
	}
}

// The HTTP sink's bearer token comes from a secret reference in the route's domain.
func TestHTTPSinkBearerFromSecretReference(t *testing.T) {
	var got atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.Store(r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	store := secrets.NewInMemoryStore()
	if err := store.Register(secrets.SecretEntry{Name: "api-token", Value: "tok-from-store", Domain: "orders"}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	in := engine.NewChannel("in", 10)
	defer in.Close()
	spec := config.SinkSpec{Type: "http", URL: srv.URL, Extra: map[string]interface{}{
		"auth":    map[string]interface{}{"bearer": "${SECRET:api-token}"},
		"headers": map[string]interface{}{"X-Tenant": "acme"},
		"method":  "PUT",
	}}
	startBridgedSink(t, ctx, spec, in, newDeadLetters(), secrets.NewResolver(store))
	in.Send(ctx, &engine.Message{Body: map[string]interface{}{"a": 1}, Metadata: engine.Metadata{CorrelationID: "c"}})

	deadline := time.Now().Add(3 * time.Second)
	for got.Load() == nil && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if got.Load() == nil {
		t.Fatal("the sink never delivered")
	}
	if v := got.Load().(string); v != "Bearer tok-from-store" {
		t.Errorf("Authorization = %q, want the secret-store token", v)
	}
}

// A sink that does not retry (Kafka, S3, AMQP, database) still made one attempt. The
// dead-letter envelope must say so, not report zero attempts.
func TestNonRetryingSinkFailureRecordsOneAttempt(t *testing.T) {
	dl := newDeadLetters()
	errCh := engine.NewChannel("orders-errors", 10)
	dl.register("orders", errCh)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	in := engine.NewChannel("executor-to-output", 10)
	defer in.Close()
	sink := &channelSink{name: "output", in: in, dl: dl, write: func(context.Context, *engine.Message) error {
		return errors.New("broker unavailable")
	}}
	go func() { _ = sink.Start(ctx) }()

	in.Send(ctx, &engine.Message{Body: map[string]interface{}{"a": 1}, Metadata: engine.Metadata{
		CorrelationID: "c", ExecutedBy: "orders",
	}})
	recvCtx, cancelRecv := context.WithTimeout(ctx, 5*time.Second)
	defer cancelRecv()
	got, err := errCh.Recv(recvCtx)
	if err != nil || got == nil {
		t.Fatalf("no dead letter arrived: %v", err)
	}
	env, ok := got.Body.(*engine.DeadLetterEnvelope)
	if !ok {
		t.Fatalf("body is %T", got.Body)
	}
	if env.RetryAttempt != 1 {
		t.Errorf("retry attempt = %d, want 1 (the sink made one attempt)", env.RetryAttempt)
	}
}

// A reconnect-required failure reaches the error path with a machine-readable code, so the
// harness can prompt the owner to reconnect. The text alone is not enough.
func TestReauthFailureEnvelopeCarriesCode(t *testing.T) {
	dl := newDeadLetters()
	errCh := engine.NewChannel("orders-errors", 10)
	dl.register("orders", errCh)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	in := engine.NewChannel("executor-to-output", 10)
	defer in.Close()
	sink := &channelSink{name: "output", in: in, dl: dl, write: func(context.Context, *engine.Message) error {
		return &deliveryError{attempts: 1, err: fmt.Errorf("broker token: %w", &broker.ReauthRequiredError{Connection: "xero"})}
	}}
	go func() { _ = sink.Start(ctx) }()

	in.Send(ctx, &engine.Message{Body: map[string]interface{}{"a": 1}, Metadata: engine.Metadata{
		CorrelationID: "c", ExecutedBy: "orders",
	}})
	recvCtx, cancelRecv := context.WithTimeout(ctx, 5*time.Second)
	defer cancelRecv()
	got, err := errCh.Recv(recvCtx)
	if err != nil || got == nil {
		t.Fatalf("no dead letter arrived: %v", err)
	}
	env := got.Body.(*engine.DeadLetterEnvelope)
	if env.ErrorCode != "reauth_required" {
		t.Errorf("error_code = %q, want reauth_required", env.ErrorCode)
	}
	if !strings.Contains(env.Error, `connection "xero"`) {
		t.Errorf("error = %q, want it to name the connection", env.Error)
	}
}
