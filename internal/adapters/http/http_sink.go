package http

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"github.com/naren-chakraview/dim/internal/adapters"
	"github.com/naren-chakraview/dim/internal/broker"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/obo"
)

// maxRetryAfter bounds how long a Retry-After header can hold a sink. A vendor asking for
// more than this is treated as asking for this.
const maxRetryAfter = 5 * time.Minute

// maxRetryAfterSeconds is the largest seconds count that converts to a Duration without wrapping.
const maxRetryAfterSeconds = int64(math.MaxInt64 / int64(time.Second))

// tokenExchanger exchanges a caller's token for one scoped to the downstream service.
// *obo.TokenExchanger satisfies it; tests substitute a scripted exchanger.
type tokenExchanger interface {
	Exchange(ctx context.Context, req *obo.ExchangeRequest) (*obo.ExchangeResponse, error)
}

// TokenSource supplies an access token for an outbound request. fresh is true on a retry: the
// source must not return a token an earlier attempt used.
type TokenSource interface {
	Token(ctx context.Context, fresh bool) (string, error)
}

// HTTPSink implements the Sink interface for HTTP endpoints with OBO support (M1.3.3)
// and with retries for transient failures (M7.1).
type HTTPSink struct {
	url            string
	method         string
	headers        map[string]string
	bearerToken    string
	tokens         TokenSource
	retry          RetryPolicy
	client         *http.Client
	timeout        time.Duration
	tokenExchanger tokenExchanger // For OBO (M1.3.3)
	oboScope       string         // OBO scope (e.g., "read:orders")
	oboAudience    string         // OBO audience (e.g., "api.internal")
	oboTTL         int            // OBO token TTL in seconds
	routeVersion   string         // Current route version for OBO token claims
}

// RetryPolicy controls how a failed delivery is retried. A message is attempted at most
// MaxAttempts times. The delay before attempt n+1 is a random value between zero and
// InitialBackoff*2^(n-1), capped at MaxBackoff (full jitter). A Retry-After header from
// the endpoint replaces the computed delay.
type RetryPolicy struct {
	MaxAttempts    int
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
}

// DefaultRetryPolicy is used when a config does not set one.
var DefaultRetryPolicy = RetryPolicy{MaxAttempts: 5, InitialBackoff: 200 * time.Millisecond, MaxBackoff: 10 * time.Second}

// HTTPSinkConfig defines HTTP sink configuration
type HTTPSinkConfig struct {
	URL     string // Target HTTP endpoint
	Timeout int    // Request timeout in milliseconds (default: 5000)
	OBO     *OBOConfig

	// Method is the request method: POST (default), PUT or PATCH.
	Method string
	// Headers are sent with every request. Content-Type may be overridden.
	Headers map[string]string
	// BearerToken is sent as Authorization when the message carries no caller token.
	// A caller's token (OBO or principal) takes precedence.
	BearerToken string
	// Tokens supplies a token from the broker (M7.3), sent as Authorization in place of
	// BearerToken. Set one or the other, not both.
	Tokens TokenSource
	// Retry overrides DefaultRetryPolicy. Zero fields take the default.
	Retry RetryPolicy
}

// OBOConfig defines On-Behalf-Of token exchange configuration (M1.3.3)
type OBOConfig struct {
	Scope    string // Requested scope (e.g., "read:orders")
	Audience string // Intended recipient service
	TTL      int    // Token lifetime in seconds (default: 3600)
}

// NewHTTPSink creates a new HTTP sink adapter
func NewHTTPSink(config *HTTPSinkConfig) (*HTTPSink, error) {
	if config == nil {
		return nil, fmt.Errorf("HTTP sink config cannot be nil")
	}
	if config.URL == "" {
		return nil, fmt.Errorf("HTTP URL required")
	}

	if config.Tokens != nil && config.BearerToken != "" {
		return nil, fmt.Errorf("HTTP sink takes a broker connection or a static bearer token, not both")
	}

	method := strings.ToUpper(config.Method)
	if method == "" {
		method = http.MethodPost
	}
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch:
	default:
		return nil, fmt.Errorf("HTTP sink method %q is not POST, PUT or PATCH", config.Method)
	}

	retry := config.Retry
	if retry.MaxAttempts == 0 {
		retry.MaxAttempts = DefaultRetryPolicy.MaxAttempts
	}
	if retry.InitialBackoff == 0 {
		retry.InitialBackoff = DefaultRetryPolicy.InitialBackoff
	}
	if retry.MaxBackoff == 0 {
		retry.MaxBackoff = DefaultRetryPolicy.MaxBackoff
	}
	if retry.MaxAttempts < 1 {
		return nil, fmt.Errorf("HTTP sink max_attempts must be at least 1")
	}

	timeout := time.Duration(config.Timeout) * time.Millisecond
	if timeout == 0 {
		timeout = 5 * time.Second
	}

	sink := &HTTPSink{
		url:         config.URL,
		method:      method,
		headers:     config.Headers,
		bearerToken: config.BearerToken,
		tokens:      config.Tokens,
		retry:       retry,
		timeout:     timeout,
		client: &http.Client{
			Timeout: timeout,
		},
	}

	// Configure OBO if provided (M1.3.3)
	if config.OBO != nil {
		if config.OBO.Scope != "" {
			sink.tokenExchanger = obo.NewTokenExchanger("") // Secret set via SetOBOSecret
			sink.oboScope = config.OBO.Scope
			sink.oboAudience = config.OBO.Audience
			sink.oboTTL = config.OBO.TTL
			if sink.oboTTL == 0 {
				sink.oboTTL = 3600 // Default 1 hour
			}
		}
	}

	return sink, nil
}

// SetOBOSecret configures the shared secret for OBO token signing (M1.3.3)
func (s *HTTPSink) SetOBOSecret(secret string) {
	if s.tokenExchanger == nil {
		s.tokenExchanger = obo.NewTokenExchanger(secret)
	}
}

// SetRouteVersion sets the current route version for OBO token claims (M1.3.3)
func (s *HTTPSink) SetRouteVersion(version string) {
	s.routeVersion = version
}

// Write delivers each message, retrying transient failures under the retry policy. A
// message that still has not landed after the last attempt is reported as failed, with
// the number of attempts made, so the caller can send it to the error path.
func (s *HTTPSink) Write(ctx context.Context, msgs []*engine.Message) []adapters.Result {
	results := make([]adapters.Result, len(msgs))
	for i, msg := range msgs {
		results[i] = s.deliver(ctx, msg)
	}
	return results
}

// deliver makes up to MaxAttempts attempts for one message.
func (s *HTTPSink) deliver(ctx context.Context, msg *engine.Message) adapters.Result {
	body, err := json.Marshal(msg.Body)
	if err != nil {
		return adapters.Result{Message: msg, Error: fmt.Errorf("failed to marshal message body: %w", err), Attempts: 0}
	}
	key := idempotencyKey(msg, body)

	var last error
	for attempt := 1; attempt <= s.retry.MaxAttempts; attempt++ {
		out := s.attempt(ctx, msg, body, key, attempt)
		if out.err == nil {
			return adapters.Result{Message: msg, Success: true, Attempts: attempt}
		}
		last = out.err
		if !out.retryable || ctx.Err() != nil {
			return adapters.Result{Message: msg, Error: last, Attempts: attempt}
		}
		if attempt == s.retry.MaxAttempts {
			break
		}
		wait := out.retryAfter
		if !out.hasRetryAfter {
			wait = BackoffDelay(s.retry, attempt, rand.Float64())
		}
		if err := SleepCtx(ctx, wait); err != nil {
			return adapters.Result{Message: msg, Error: last, Attempts: attempt}
		}
	}
	return adapters.Result{
		Message:  msg,
		Error:    fmt.Errorf("gave up after %d attempts: %w", s.retry.MaxAttempts, last),
		Attempts: s.retry.MaxAttempts,
	}
}

type attemptOutcome struct {
	err           error
	retryable     bool
	retryAfter    time.Duration
	hasRetryAfter bool
}

// attempt sends one request. Any OBO exchange happens here, so every attempt
// re-fetches its token and a retry never reuses a token that was captured earlier.
func (s *HTTPSink) attempt(ctx context.Context, msg *engine.Message, body []byte, key string, attemptNo int) attemptOutcome {
	authHeader := ""
	if s.tokenExchanger != nil && msg.Metadata.Principal != nil && msg.Metadata.Principal.Token != "" {
		exchangeResp, err := s.tokenExchanger.Exchange(ctx, &obo.ExchangeRequest{
			OriginalToken: msg.Metadata.Principal.Token,
			Scope:         s.oboScope,
			Audience:      s.oboAudience,
			TTL:           s.oboTTL,
		})
		if err != nil {
			// Only a transient exchange failure is worth another attempt; the exchange is redone then.
			return attemptOutcome{err: fmt.Errorf("OBO token exchange failed: %w", err), retryable: errors.Is(err, obo.ErrTransient)}
		}
		authHeader = "Bearer " + exchangeResp.AccessToken
	} else if msg.Metadata.Principal != nil && msg.Metadata.Principal.Token != "" {
		authHeader = "Bearer " + msg.Metadata.Principal.Token
	} else if s.tokens != nil {
		// A retry asks for a fresh token: it never reuses the one an earlier attempt sent.
		tok, err := s.tokens.Token(ctx, attemptNo > 1)
		if err != nil {
			return attemptOutcome{err: fmt.Errorf("broker token: %w", err), retryable: errors.Is(err, broker.ErrTransient)}
		}
		authHeader = "Bearer " + tok
	} else if s.bearerToken != "" {
		authHeader = "Bearer " + s.bearerToken
	}

	req, err := http.NewRequestWithContext(ctx, s.method, s.url, bytes.NewReader(body))
	if err != nil {
		return attemptOutcome{err: fmt.Errorf("failed to create HTTP request: %w", err)}
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range s.headers {
		req.Header.Set(k, v)
	}
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	req.Header.Set("Idempotency-Key", key)
	if msg.Metadata.CorrelationID != "" {
		req.Header.Set("X-Correlation-ID", msg.Metadata.CorrelationID)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		// A connection that failed for a reason other than the caller giving up is transient.
		return attemptOutcome{err: fmt.Errorf("HTTP request failed: %w", err), retryable: ctx.Err() == nil}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		_, _ = io.Copy(io.Discard, resp.Body)
		return attemptOutcome{}
	}
	text, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	out := attemptOutcome{
		err:       fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(text)),
		retryable: RetryableStatus(resp.StatusCode),
	}
	if ra, ok := ParseRetryAfter(resp.Header.Get("Retry-After"), time.Now()); ok {
		if ra > maxRetryAfter {
			ra = maxRetryAfter
		}
		out.retryAfter, out.hasRetryAfter = ra, true
	}
	return out
}

// idempotencyKey is derived from the message, so retries of one message send one key.
// It is the correlation ID; a message without one gets a digest of its body.
func idempotencyKey(msg *engine.Message, body []byte) string {
	if msg.Metadata.CorrelationID != "" {
		return msg.Metadata.CorrelationID
	}
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// RetryableStatus reports whether a response status means "try again later": timeouts,
// throttling, and server-side failures. Other 4xx responses are permanent.
func RetryableStatus(code int) bool {
	switch code {
	case http.StatusRequestTimeout, http.StatusTooEarly, http.StatusTooManyRequests:
		return true
	}
	return code >= 500 && code <= 599
}

// BackoffDelay returns the wait before the next attempt. jitter is in [0,1); the delay is
// jitter times the capped exponential ceiling.
func BackoffDelay(p RetryPolicy, attempt int, jitter float64) time.Duration {
	ceiling := p.InitialBackoff
	for i := 1; i < attempt && ceiling < p.MaxBackoff; i++ {
		ceiling *= 2
	}
	if ceiling > p.MaxBackoff {
		ceiling = p.MaxBackoff
	}
	return time.Duration(jitter * float64(ceiling))
}

// ParseRetryAfter reads a Retry-After header: delay-seconds or an HTTP date.
func ParseRetryAfter(v string, now time.Time) (time.Duration, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, false
	}
	if secs, err := parseNonNegativeInt(v); err == nil {
		// Saturate before converting: a count too large for a Duration must not wrap.
		if secs > maxRetryAfterSeconds {
			return time.Duration(math.MaxInt64), true
		}
		return time.Duration(secs) * time.Second, true
	}
	if t, err := http.ParseTime(v); err == nil {
		d := t.Sub(now)
		if d < 0 {
			d = 0
		}
		return d, true
	}
	return 0, false
}

func parseNonNegativeInt(s string) (int64, error) {
	var n int64
	if s == "" {
		return 0, errors.New("empty")
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, errors.New("not a number")
		}
		if n > (math.MaxInt64-int64(r-'0'))/10 {
			return math.MaxInt64, nil
		}
		n = n*10 + int64(r-'0')
	}
	return n, nil
}

// SleepCtx waits for d, or returns early if ctx ends.
func SleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// HealthCheck verifies the HTTP endpoint is reachable
func (s *HTTPSink) HealthCheck(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", s.url, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return fmt.Errorf("health check returned %d", resp.StatusCode)
	}

	return nil
}

// Checkpoint returns adapter state (HTTP has no stateful offset)
func (s *HTTPSink) Checkpoint() map[string]int64 {
	return make(map[string]int64)
}

// Close closes the HTTP sink (no resources to close)
func (s *HTTPSink) Close() error {
	// HTTP client is stateless, nothing to close
	return nil
}
