package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/obo"
)

// scriptedExchanger fails the first `fails` exchanges with the given error, then succeeds.
type scriptedExchanger struct {
	fails int
	err   error
	calls int
}

func (s *scriptedExchanger) Exchange(_ context.Context, _ *obo.ExchangeRequest) (*obo.ExchangeResponse, error) {
	s.calls++
	if s.calls <= s.fails {
		return nil, s.err
	}
	return &obo.ExchangeResponse{AccessToken: fmt.Sprintf("exchanged-%d", s.calls)}, nil
}

// A transient token-exchange failure uses the retry budget, and each attempt re-exchanges.
func TestOBOTransientExchangeFailureIsRetried(t *testing.T) {
	var seenAuth atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuth.Store(r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	sink, err := NewHTTPSink(&HTTPSinkConfig{URL: srv.URL, Retry: fastRetry})
	if err != nil {
		t.Fatal(err)
	}
	ex := &scriptedExchanger{fails: 2, err: fmt.Errorf("token service busy: %w", obo.ErrTransient)}
	sink.tokenExchanger = ex

	msg := &engine.Message{Body: map[string]interface{}{"a": 1}, Metadata: engine.Metadata{
		CorrelationID: "c", Principal: &engine.Principal{Token: "caller-token"},
	}}
	res := sink.Write(context.Background(), []*engine.Message{msg})[0]
	if !res.Success {
		t.Fatalf("transient exchange failures were not retried to success: %v", res.Error)
	}
	if res.Attempts != 3 || ex.calls != 3 {
		t.Errorf("attempts = %d, exchanges = %d; want 3 and 3", res.Attempts, ex.calls)
	}
	if got := seenAuth.Load(); got != "Bearer exchanged-3" {
		t.Errorf("Authorization = %v, want the token from the final exchange", got)
	}
}

// A failed exchange that is not transient (for example, a bad token) will fail the same way
// every time, so it is not retried.
func TestOBOPermanentExchangeFailureIsNotRetried(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	sink, err := NewHTTPSink(&HTTPSinkConfig{URL: srv.URL, Retry: fastRetry})
	if err != nil {
		t.Fatal(err)
	}
	ex := &scriptedExchanger{fails: 99, err: errors.New("invalid JWT format")}
	sink.tokenExchanger = ex

	msg := &engine.Message{Body: map[string]interface{}{"a": 1}, Metadata: engine.Metadata{
		CorrelationID: "c", Principal: &engine.Principal{Token: "bad"},
	}}
	res := sink.Write(context.Background(), []*engine.Message{msg})[0]
	if res.Success {
		t.Fatal("a failed exchange reported success")
	}
	if res.Attempts != 1 || ex.calls != 1 {
		t.Errorf("attempts = %d, exchanges = %d; a permanent exchange failure must not be retried", res.Attempts, ex.calls)
	}
}
