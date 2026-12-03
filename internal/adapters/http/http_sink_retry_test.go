package http

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/engine"
)

// recorder is a real HTTP server that answers each request with the next scripted
// status, and records what it received.
type recorder struct {
	mu       sync.Mutex
	script   []func(w http.ResponseWriter, r *http.Request)
	requests []*http.Request
	bodies   []string
}

func (rec *recorder) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rec.mu.Lock()
	body, _ := io.ReadAll(r.Body)
	rec.requests = append(rec.requests, r)
	rec.bodies = append(rec.bodies, string(body))
	n := len(rec.requests) - 1
	rec.mu.Unlock()
	if n < len(rec.script) {
		rec.script[n](w, r)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

func status(code int) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(code) }
}

func (rec *recorder) count() int {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	return len(rec.requests)
}

func newRecorder(t *testing.T, script ...func(http.ResponseWriter, *http.Request)) (*httptest.Server, *recorder) {
	t.Helper()
	rec := &recorder{script: script}
	srv := httptest.NewServer(rec)
	t.Cleanup(srv.Close)
	return srv, rec
}

// fastRetry keeps backoff short so tests stay quick; the schedule itself is tested in retry_test.go.
var fastRetry = RetryPolicy{MaxAttempts: 3, InitialBackoff: time.Millisecond, MaxBackoff: 5 * time.Millisecond}

func sinkFor(t *testing.T, url string, mutate func(*HTTPSinkConfig)) *HTTPSink {
	t.Helper()
	cfg := &HTTPSinkConfig{URL: url, Retry: fastRetry}
	if mutate != nil {
		mutate(cfg)
	}
	s, err := NewHTTPSink(cfg)
	if err != nil {
		t.Fatalf("NewHTTPSink: %v", err)
	}
	return s
}

func msgWithCorrelation(id, body string) *engine.Message {
	return &engine.Message{Body: map[string]interface{}{"v": body}, Metadata: engine.Metadata{CorrelationID: id}}
}

func TestHTTPSinkRetriesTransientFailureThenSucceeds(t *testing.T) {
	srv, rec := newRecorder(t, status(503), status(503))
	res := sinkFor(t, srv.URL, nil).Write(context.Background(), []*engine.Message{msgWithCorrelation("c1", "a")})
	if !res[0].Success {
		t.Fatalf("want success after transient 503s, got error %v", res[0].Error)
	}
	if rec.count() != 3 {
		t.Errorf("server saw %d requests, want 3 (two 503s then 202)", rec.count())
	}
	if res[0].Attempts != 3 {
		t.Errorf("Attempts = %d, want 3", res[0].Attempts)
	}
}

func TestHTTPSinkGivesUpAfterMaxAttempts(t *testing.T) {
	srv, rec := newRecorder(t, status(503), status(503), status(503), status(503))
	res := sinkFor(t, srv.URL, nil).Write(context.Background(), []*engine.Message{msgWithCorrelation("c1", "a")})
	if res[0].Success {
		t.Fatal("a message that never landed was reported as success")
	}
	if rec.count() != fastRetry.MaxAttempts {
		t.Errorf("server saw %d requests, want exactly MaxAttempts=%d", rec.count(), fastRetry.MaxAttempts)
	}
	if res[0].Attempts != fastRetry.MaxAttempts {
		t.Errorf("Attempts = %d, want %d", res[0].Attempts, fastRetry.MaxAttempts)
	}
	if res[0].Error == nil || !strings.Contains(res[0].Error.Error(), "503") {
		t.Errorf("error %v should carry the final status", res[0].Error)
	}
}

func TestHTTPSinkDoesNotRetryPermanentStatus(t *testing.T) {
	srv, rec := newRecorder(t, status(400))
	res := sinkFor(t, srv.URL, nil).Write(context.Background(), []*engine.Message{msgWithCorrelation("c1", "a")})
	if res[0].Success {
		t.Fatal("a 400 was reported as success")
	}
	if rec.count() != 1 {
		t.Errorf("a 400 was retried: server saw %d requests, want 1", rec.count())
	}
}

func TestHTTPSinkRetryAfterIsRespected(t *testing.T) {
	throttle := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "1")
		w.WriteHeader(http.StatusTooManyRequests)
	}
	srv, rec := newRecorder(t, throttle)
	start := time.Now()
	res := sinkFor(t, srv.URL, nil).Write(context.Background(), []*engine.Message{msgWithCorrelation("c1", "a")})
	elapsed := time.Since(start)
	if !res[0].Success {
		t.Fatalf("429 then 202 should succeed, got %v", res[0].Error)
	}
	if rec.count() != 2 {
		t.Errorf("server saw %d requests, want 2", rec.count())
	}
	if elapsed < time.Second {
		t.Errorf("retried after %v; Retry-After: 1 requires at least 1s", elapsed)
	}
}

func TestHTTPSinkRetriesDroppedConnection(t *testing.T) {
	drop := func(w http.ResponseWriter, _ *http.Request) {
		conn, _, err := w.(http.Hijacker).Hijack()
		if err == nil {
			conn.Close()
		}
	}
	srv, rec := newRecorder(t, drop)
	res := sinkFor(t, srv.URL, nil).Write(context.Background(), []*engine.Message{msgWithCorrelation("c1", "a")})
	if !res[0].Success {
		t.Fatalf("a dropped connection should be retried and succeed, got %v", res[0].Error)
	}
	if rec.count() != 2 {
		t.Errorf("server saw %d requests, want 2", rec.count())
	}
}

// The key is derived from the message, so every attempt for the same message sends the
// same key, and a different message sends a different one. The receiver can dedupe on it.
func TestHTTPSinkIdempotencyKeyIsStableAcrossAttempts(t *testing.T) {
	srv, rec := newRecorder(t, status(503), status(503))
	s := sinkFor(t, srv.URL, nil)
	s.Write(context.Background(), []*engine.Message{msgWithCorrelation("order-42", "a")})
	s.Write(context.Background(), []*engine.Message{msgWithCorrelation("order-43", "b")})

	keys := make([]string, 0, len(rec.requests))
	for _, r := range rec.requests {
		k := r.Header.Get("Idempotency-Key")
		if k == "" {
			t.Fatal("request has no Idempotency-Key")
		}
		keys = append(keys, k)
	}
	if len(keys) != 4 {
		t.Fatalf("got %d requests, want 4 (3 for the first message, 1 for the second)", len(keys))
	}
	if keys[0] != keys[1] || keys[1] != keys[2] {
		t.Errorf("attempts for one message sent different keys: %v", keys[:3])
	}
	if keys[0] == keys[3] {
		t.Errorf("two different messages sent the same key %q", keys[0])
	}
}

func TestHTTPSinkConfiguredMethodHeadersAndBearer(t *testing.T) {
	srv, rec := newRecorder(t)
	s := sinkFor(t, srv.URL, func(c *HTTPSinkConfig) {
		c.Method = "PUT"
		c.Headers = map[string]string{"X-Tenant": "acme"}
		c.BearerToken = "static-token"
	})
	s.Write(context.Background(), []*engine.Message{msgWithCorrelation("c1", "a")})

	r := rec.requests[0]
	if r.Method != "PUT" {
		t.Errorf("method = %s, want PUT", r.Method)
	}
	if r.Header.Get("X-Tenant") != "acme" {
		t.Errorf("X-Tenant = %q, want acme", r.Header.Get("X-Tenant"))
	}
	if r.Header.Get("Authorization") != "Bearer static-token" {
		t.Errorf("Authorization = %q, want the configured bearer", r.Header.Get("Authorization"))
	}
}

// A message that carries a caller's token keeps its own Authorization: the configured
// token is only the default for messages without one.
func TestHTTPSinkPrincipalTokenTakesPrecedenceOverConfiguredBearer(t *testing.T) {
	srv, rec := newRecorder(t)
	s := sinkFor(t, srv.URL, func(c *HTTPSinkConfig) { c.BearerToken = "static-token" })
	msg := msgWithCorrelation("c1", "a")
	msg.Metadata.Principal = &engine.Principal{Subject: "u", Token: "caller-token"}
	s.Write(context.Background(), []*engine.Message{msg})
	if got := rec.requests[0].Header.Get("Authorization"); got != "Bearer caller-token" {
		t.Errorf("Authorization = %q, want the caller's token", got)
	}
}
