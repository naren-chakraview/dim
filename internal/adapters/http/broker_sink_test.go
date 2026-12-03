package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/naren-chakraview/dim/internal/broker"
	"github.com/naren-chakraview/dim/internal/engine"
)

// scriptedTokens hands out a numbered token per call and records each call's fresh flag.
type scriptedTokens struct {
	mu    sync.Mutex
	n     int
	err   error
	fresh []bool
}

func (s *scriptedTokens) Token(_ context.Context, fresh bool) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fresh = append(s.fresh, fresh)
	if s.err != nil {
		return "", s.err
	}
	s.n++
	return fmt.Sprintf("tok-%d", s.n), nil
}

// A retry re-fetches the broker token (fresh=true) and sends the new one. It never reuses the
// token from the failed attempt.
func TestBrokerTokenIsRefetchedOnRetry(t *testing.T) {
	var seen []string
	var mu sync.Mutex
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Header.Get("Authorization"))
		mu.Unlock()
		if atomic.AddInt32(&calls, 1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	tokens := &scriptedTokens{}
	sink, err := NewHTTPSink(&HTTPSinkConfig{URL: srv.URL, Retry: fastRetry, Tokens: tokens})
	if err != nil {
		t.Fatal(err)
	}
	msg := &engine.Message{Body: map[string]interface{}{"a": 1}, Metadata: engine.Metadata{CorrelationID: "c"}}
	res := sink.Write(context.Background(), []*engine.Message{msg})[0]
	if !res.Success {
		t.Fatalf("delivery failed: %v", res.Error)
	}
	if len(seen) != 2 || seen[0] != "Bearer tok-1" || seen[1] != "Bearer tok-2" {
		t.Fatalf("Authorization per attempt = %v, want [Bearer tok-1, Bearer tok-2]", seen)
	}
	if len(tokens.fresh) != 2 || tokens.fresh[0] || !tokens.fresh[1] {
		t.Errorf("token fetches fresh = %v, want [false true]: the retry must bypass the cache", tokens.fresh)
	}
}

// A connection the owner must reconnect will fail the same way on every retry. It is not
// retried, and the typed error reaches the caller.
func TestReauthRequiredIsNotRetried(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	tokens := &scriptedTokens{err: &broker.ReauthRequiredError{Connection: "xero"}}
	sink, err := NewHTTPSink(&HTTPSinkConfig{URL: srv.URL, Retry: fastRetry, Tokens: tokens})
	if err != nil {
		t.Fatal(err)
	}
	msg := &engine.Message{Body: map[string]interface{}{"a": 1}, Metadata: engine.Metadata{CorrelationID: "c"}}
	res := sink.Write(context.Background(), []*engine.Message{msg})[0]
	if res.Success {
		t.Fatal("delivered without a token")
	}
	if res.Attempts != 1 || len(tokens.fresh) != 1 {
		t.Errorf("attempts = %d, token fetches = %d; reauth-required must not be retried", res.Attempts, len(tokens.fresh))
	}
	if atomic.LoadInt32(&hits) != 0 {
		t.Errorf("endpoint was called %d times without a token", hits)
	}
	if !errors.Is(res.Error, broker.ErrReauthRequired) {
		t.Errorf("error = %v, want ErrReauthRequired reachable through errors.Is", res.Error)
	}
}

// A broker token and a static bearer token are two ways to say the same thing. Setting both
// is ambiguous, so it is refused.
func TestBrokerAndStaticBearerConflict(t *testing.T) {
	_, err := NewHTTPSink(&HTTPSinkConfig{URL: "https://example.invalid", BearerToken: "x", Tokens: &scriptedTokens{}})
	if err == nil {
		t.Fatal("a sink with both a broker connection and a static bearer was accepted")
	}
}
