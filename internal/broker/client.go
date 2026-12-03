// Package broker is dim's client for the harness's token broker (M7.3). It exchanges an
// instance's credential for a short-lived access token for a named connection. dim never
// holds a Nango secret key: the broker and Nango belong to the harness.
package broker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// ErrReauthRequired means the connection's authorization has failed or expired, and its owner
// must reconnect it. Retrying cannot fix it. Use errors.As with *ReauthRequiredError to get the
// connection name.
var ErrReauthRequired = errors.New("connection requires reauthorization")

// ErrTransient marks a broker failure a retry may fix: a 5xx, a 429, or a dropped connection.
var ErrTransient = errors.New("transient token broker failure")

// ReauthRequiredError names the connection the owner must reconnect.
type ReauthRequiredError struct {
	Connection string
}

func (e *ReauthRequiredError) Error() string {
	return fmt.Sprintf("connection %q requires reauthorization by its owner", e.Connection)
}

// Is makes errors.Is(err, ErrReauthRequired) true.
func (e *ReauthRequiredError) Is(target error) bool { return target == ErrReauthRequired }

const (
	defaultMaxCache = 60 * time.Second
	defaultSkew     = 30 * time.Second
	maxBodyBytes    = 64 << 10
)

// Options configure a Client.
type Options struct {
	// BaseURL is the broker's address, for example https://broker.harness.internal.
	BaseURL string
	// Credential returns this instance's credential, read from its secret provider. It is
	// consulted on every request, so a rotated credential takes effect without a restart.
	Credential func(ctx context.Context) (string, error)
	// HTTPClient defaults to a client with a 10s timeout.
	HTTPClient *http.Client
	// Now defaults to time.Now. Tests inject a clock.
	Now func() time.Time
	// MaxCache bounds how long a token is reused (default 60s). Tokens are never persisted.
	MaxCache time.Duration
	// Skew is the margin before a token's expiry after which it is not reused (default 30s).
	Skew time.Duration
}

// Client fetches access tokens by connection name. Tokens live in memory only.
type Client struct {
	opts  Options
	mu    sync.Mutex
	cache map[string]cachedToken
}

type cachedToken struct {
	token string
	until time.Time
}

// NewClient validates opts and returns a client.
func NewClient(opts Options) (*Client, error) {
	u, err := url.Parse(opts.BaseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("broker URL must be an absolute http or https URL")
	}
	if opts.Credential == nil {
		return nil, fmt.Errorf("broker client needs the instance credential")
	}
	if opts.HTTPClient == nil {
		opts.HTTPClient = &http.Client{Timeout: 10 * time.Second}
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.MaxCache == 0 {
		opts.MaxCache = defaultMaxCache
	}
	if opts.Skew == 0 {
		opts.Skew = defaultSkew
	}
	return &Client{opts: opts, cache: make(map[string]cachedToken)}, nil
}

// Token returns an access token for connection. A cached token is reused while it is inside
// its cache window. fresh=true skips the cache: a retry passes it, so a retry never reuses a
// token an earlier attempt used.
func (c *Client) Token(ctx context.Context, connection string, fresh bool) (string, error) {
	now := c.opts.Now()
	if !fresh {
		c.mu.Lock()
		hit, ok := c.cache[connection]
		c.mu.Unlock()
		if ok && now.Before(hit.until) {
			return hit.token, nil
		}
	}

	cred, err := c.opts.Credential(ctx)
	if err != nil {
		return "", fmt.Errorf("instance credential: %w", err)
	}
	tok, expiresIn, err := c.fetch(ctx, connection, cred)
	if err != nil {
		c.mu.Lock()
		delete(c.cache, connection)
		c.mu.Unlock()
		return "", err
	}

	// Cache for the shorter of MaxCache and the token's life minus the skew. A token too
	// close to expiry is not cached at all.
	until := now.Add(c.opts.MaxCache)
	if expiry := now.Add(expiresIn - c.opts.Skew); expiry.Before(until) {
		until = expiry
	}
	c.mu.Lock()
	if now.Before(until) {
		c.cache[connection] = cachedToken{token: tok, until: until}
	} else {
		delete(c.cache, connection)
	}
	c.mu.Unlock()
	return tok, nil
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

func (c *Client) fetch(ctx context.Context, connection, cred string) (string, time.Duration, error) {
	endpoint := c.opts.BaseURL + "/v1/connections/" + url.PathEscape(connection) + "/token"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, nil)
	if err != nil {
		return "", 0, fmt.Errorf("build broker request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+cred)
	req.Header.Set("Accept", "application/json")

	resp, err := c.opts.HTTPClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", 0, ctx.Err()
		}
		return "", 0, fmt.Errorf("%w: broker unreachable: %v", ErrTransient, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))

	switch {
	case resp.StatusCode == http.StatusOK:
		var tr tokenResponse
		if err := json.Unmarshal(body, &tr); err != nil || tr.AccessToken == "" || tr.ExpiresIn <= 0 {
			return "", 0, fmt.Errorf("broker returned an unusable token response")
		}
		return tr.AccessToken, time.Duration(tr.ExpiresIn) * time.Second, nil
	case resp.StatusCode == http.StatusConflict:
		return "", 0, &ReauthRequiredError{Connection: connection}
	case resp.StatusCode == http.StatusNotFound:
		return "", 0, fmt.Errorf("broker has no connection %q", connection)
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return "", 0, fmt.Errorf("broker rejected the instance credential (HTTP %d)", resp.StatusCode)
	case resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500:
		return "", 0, fmt.Errorf("%w: broker returned HTTP %d", ErrTransient, resp.StatusCode)
	default:
		return "", 0, fmt.Errorf("broker returned HTTP %d", resp.StatusCode)
	}
}

// MaxCacheForTest reports the cache ceiling in effect. Factory tests use it to confirm a
// configured value reaches the client.
func (c *Client) MaxCacheForTest() time.Duration { return c.opts.MaxCache }
