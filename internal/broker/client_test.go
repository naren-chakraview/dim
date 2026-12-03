package broker

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeBroker answers token requests. It checks the instance credential and records calls.
type fakeBroker struct {
	mu        sync.Mutex
	calls     int32
	auth      []string
	paths     []string
	status    int
	expiresIn int
}

func (f *fakeBroker) serve(w http.ResponseWriter, r *http.Request) {
	atomic.AddInt32(&f.calls, 1)
	f.mu.Lock()
	f.auth = append(f.auth, r.Header.Get("Authorization"))
	f.paths = append(f.paths, r.URL.Path)
	status, exp := f.status, f.expiresIn
	f.mu.Unlock()
	if status != 0 && status != http.StatusOK {
		w.WriteHeader(status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"access_token":"tok-%d","expires_in":%d}`, atomic.LoadInt32(&f.calls), exp)
}

func newTestClient(t *testing.T, f *fakeBroker, now *time.Time) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(srv.Close)
	c, err := NewClient(Options{
		BaseURL:    srv.URL,
		Credential: func(context.Context) (string, error) { return "instance-cred-42", nil },
		Now:        func() time.Time { return *now },
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// The token is requested by connection name, authenticated with the per-instance credential
// and nothing else. No Nango secret key or other credential is sent.
func TestTokenRequestedByConnectionNameWithInstanceCredential(t *testing.T) {
	f := &fakeBroker{expiresIn: 3600}
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	c := newTestClient(t, f, &now)

	tok, err := c.Token(context.Background(), "xero", false)
	if err != nil {
		t.Fatalf("Token: %v", err)
	}
	if tok == "" {
		t.Fatal("empty token")
	}
	if got := f.paths[0]; got != "/v1/connections/xero/token" {
		t.Errorf("request path = %q, want /v1/connections/xero/token", got)
	}
	if got := f.auth[0]; got != "Bearer instance-cred-42" {
		t.Errorf("Authorization = %q, want the instance credential only", got)
	}
}

// A connection the owner must reconnect is a typed error naming the connection, so the caller
// can route it to the error path and the harness can prompt the owner.
func TestReauthRequiredIsTypedAndNamesTheConnection(t *testing.T) {
	f := &fakeBroker{status: http.StatusConflict}
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	c := newTestClient(t, f, &now)

	_, err := c.Token(context.Background(), "xero", false)
	if !errors.Is(err, ErrReauthRequired) {
		t.Fatalf("err = %v, want ErrReauthRequired", err)
	}
	var re *ReauthRequiredError
	if !errors.As(err, &re) || re.Connection != "xero" {
		t.Fatalf("err = %v, want a ReauthRequiredError for connection xero", err)
	}
	if errors.Is(err, ErrTransient) {
		t.Error("a reauth-required failure must not be transient: retrying cannot fix it")
	}
}

// A 401 means the instance credential was rejected. That is permanent, and not a transient
// failure that a retry could recover from.
func TestRejectedInstanceCredentialIsNotTransient(t *testing.T) {
	f := &fakeBroker{status: http.StatusUnauthorized}
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	c := newTestClient(t, f, &now)

	_, err := c.Token(context.Background(), "xero", false)
	if err == nil {
		t.Fatal("a rejected credential returned a token")
	}
	if errors.Is(err, ErrTransient) || errors.Is(err, ErrReauthRequired) {
		t.Errorf("err = %v; a rejected instance credential is neither transient nor a reconnect", err)
	}
}

// A 5xx or a dropped connection is transient: the caller may retry.
func TestServerErrorIsTransient(t *testing.T) {
	f := &fakeBroker{status: http.StatusServiceUnavailable}
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	c := newTestClient(t, f, &now)

	_, err := c.Token(context.Background(), "xero", false)
	if !errors.Is(err, ErrTransient) {
		t.Fatalf("err = %v, want ErrTransient", err)
	}
}

// A token is cached only until it expires, bounded by MaxCache. It is never kept past that,
// and it is never written to disk.
func TestTokenIsCachedOnlyWithinItsExpiry(t *testing.T) {
	f := &fakeBroker{expiresIn: 3600}
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	c := newTestClient(t, f, &now)
	ctx := context.Background()

	c.Token(ctx, "xero", false)
	now = now.Add(30 * time.Second)
	c.Token(ctx, "xero", false)
	if n := atomic.LoadInt32(&f.calls); n != 1 {
		t.Fatalf("broker calls within the cache window = %d, want 1", n)
	}

	now = now.Add(31 * time.Second) // 61s after the first call: past MaxCache (60s)
	c.Token(ctx, "xero", false)
	if n := atomic.LoadInt32(&f.calls); n != 2 {
		t.Fatalf("broker calls after MaxCache = %d, want 2", n)
	}
}

// MaxCache is configurable: a longer ceiling keeps a token past the default 60s.
func TestMaxCacheIsConfigurable(t *testing.T) {
	f := &fakeBroker{expiresIn: 3600}
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	srv := httptest.NewServer(http.HandlerFunc(f.serve))
	defer srv.Close()
	c, err := NewClient(Options{
		BaseURL:    srv.URL,
		Credential: func(context.Context) (string, error) { return "cred", nil },
		Now:        func() time.Time { return now },
		MaxCache:   5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	c.Token(context.Background(), "xero", false)
	now = now.Add(10 * time.Second)
	c.Token(context.Background(), "xero", false)
	if n := atomic.LoadInt32(&f.calls); n != 2 {
		t.Fatalf("broker calls = %d, want 2: a 5s MaxCache must expire after 10s", n)
	}
}

// fresh=true bypasses the cache. A retry uses it, so a retry never reuses an earlier token.
func TestFreshBypassesCache(t *testing.T) {
	f := &fakeBroker{expiresIn: 3600}
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	c := newTestClient(t, f, &now)
	ctx := context.Background()

	c.Token(ctx, "xero", false)
	c.Token(ctx, "xero", true)
	if n := atomic.LoadInt32(&f.calls); n != 2 {
		t.Fatalf("broker calls = %d, want 2: fresh must go to the broker", n)
	}
}

// A token that expires within the skew margin is not cached at all.
func TestTokenNearExpiryIsNotCached(t *testing.T) {
	f := &fakeBroker{expiresIn: 20}
	now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	c := newTestClient(t, f, &now)
	ctx := context.Background()

	c.Token(ctx, "xero", false)
	c.Token(ctx, "xero", false)
	if n := atomic.LoadInt32(&f.calls); n != 2 {
		t.Fatalf("broker calls = %d, want 2: a token inside the expiry margin must not be cached", n)
	}
}
