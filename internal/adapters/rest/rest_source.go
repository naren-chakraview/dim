// Package rest is a pull-based source: it polls a vendor REST API on a schedule and emits
// each new or changed record as a message. Progress is a "modified since" cursor kept in the
// instance database (M7.2; moved from a SQLite checkpoint in M8.1, so a scale-to-zero or
// reschedule cannot lose it).
package rest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	dimhttp "github.com/naren-chakraview/dim/internal/adapters/http"
	"github.com/naren-chakraview/dim/internal/broker"
	"github.com/naren-chakraview/dim/internal/engine"
)

// maxRetryAfter caps how long a Retry-After can hold the poll, as the HTTP sink does.
const maxRetryAfter = 5 * time.Minute

// maxBodyBytes bounds one response, so a vendor cannot exhaust memory with one page.
const maxBodyBytes = 10 << 20

// Pagination says how the next page is requested.
//
//	none:   one request per poll
//	cursor: the response carries the next cursor at NextField (a dot path); it is sent as CursorParam
//	page:   page numbers from 1, sent as PageParam; a poll ends at the first empty page
//	link:   the response's Link header with rel="next" gives the next URL
type Pagination struct {
	Mode          string
	NextField     string
	CursorParam   string
	PageParam     string
	PageSize      int
	PageSizeParam string
}

// Config is one REST source. Values that may hold secrets are already resolved.
type Config struct {
	URL         string
	Headers     map[string]string
	BearerToken string
	// Tokens supplies a broker token per request (M7.3), in place of BearerToken. A retry
	// asks for a fresh token.
	Tokens dimhttp.TokenSource
	Query  map[string]string

	// Interval is the time between polls (default 5m).
	Interval time.Duration
	// Timeout is per request (default 10s).
	Timeout time.Duration
	// RecordsPath is the dot path to the array of records in each response ("" = the body).
	RecordsPath string
	// IDField is the record's vendor ID; records are deduplicated on it.
	IDField string
	// ModifiedField is the record's last-modified time, RFC 3339.
	ModifiedField string
	// ModifiedParam is the query parameter that asks for records modified since a time.
	ModifiedParam string
	// ModifiedHeader, when set, carries the modified-since value as this request header, as an
	// HTTP date (for example If-Modified-Since). Exactly one of ModifiedParam and ModifiedHeader is set.
	ModifiedHeader string
	// ModifiedFormat is how ModifiedField is encoded: "rfc3339" (the default) or "ms_date", the
	// Microsoft JSON date /Date(ms+0000)/ that Xero and other .NET APIs send.
	ModifiedFormat string
	// ModifiedOverlap re-reads this far before the cursor. Dedupe skips records already emitted,
	// so the overlap costs repeated reads; it covers a record whose modified time is set just
	// before a poll reads the window.
	ModifiedOverlap time.Duration
	// StartFrom is the first "modified since" value, used on the first poll and again whenever
	// the checkpoint is missing. It is required and must be a timestamp: a missing checkpoint
	// must never mean "from now", because that silently skips everything changed in between.
	StartFrom string

	Pagination Pagination
	// MaxPages bounds one poll (default 1000).
	MaxPages int

	// State holds the cursor and the dedupe record. It is required: the instance database
	// provides it, so no pull source keeps state on local disk.
	State State

	// Retry governs transient failures (429, 5xx, dropped connections) of one request.
	Retry dimhttp.RetryPolicy
}

// State is a pull source's durable state: its cursor, and the records already emitted. A
// missing cursor means "read from start_from"; a record is already emitted only when that same
// version (id and modified time) was emitted.
type State interface {
	Cursor(ctx context.Context) (string, bool, error)
	SetCursor(ctx context.Context, cursor string) error
	AlreadyEmitted(ctx context.Context, id, modified string) (bool, error)
	MarkEmitted(ctx context.Context, id, modified string) error
}

// Source polls a REST API and emits records.
type Source struct {
	name   string
	cfg    Config
	out    *engine.Channel
	client *http.Client
	state  State

	startFrom time.Time
	// checkpointed is set once the source has had a cursor; a cursor that later disappears is
	// logged, because the source then re-reads from start_from.
	checkpointed bool

	mu     sync.Mutex
	cancel context.CancelFunc
	done   chan struct{}
}

// ValidateConfig checks a config without opening anything. It fills in defaults in cfg.
func ValidateConfig(cfg *Config) error { return validate(cfg) }

// NewSource validates cfg, opens the checkpoint, and returns a source that emits to out.
func NewSource(name string, cfg Config, out *engine.Channel) (*Source, error) {
	if err := validate(&cfg); err != nil {
		return nil, fmt.Errorf("rest source %q: %w", name, err)
	}
	if cfg.State == nil {
		return nil, fmt.Errorf("rest source %q: no state: the cursor is kept in the instance database (DIM_DATABASE_URL)", name)
	}
	startFrom, _ := time.Parse(time.RFC3339Nano, cfg.StartFrom)
	return &Source{
		name:      name,
		cfg:       cfg,
		out:       out,
		client:    &http.Client{Timeout: cfg.Timeout},
		state:     cfg.State,
		startFrom: startFrom,
	}, nil
}

func validate(cfg *Config) error {
	u, err := url.Parse(cfg.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("url must be an absolute http or https URL")
	}
	if cfg.IDField == "" {
		return fmt.Errorf("id_field is required")
	}
	if cfg.ModifiedField == "" {
		return fmt.Errorf("modified_field is required: the source reads records changed since a cursor")
	}
	if (cfg.ModifiedParam == "") == (cfg.ModifiedHeader == "") {
		return fmt.Errorf("exactly one of modified_param (query) or modified_header (request header) is required")
	}
	switch cfg.ModifiedFormat {
	case "":
		cfg.ModifiedFormat = "rfc3339"
	case "rfc3339", "ms_date":
	default:
		return fmt.Errorf("modified_format %q is not rfc3339 or ms_date", cfg.ModifiedFormat)
	}
	if cfg.ModifiedOverlap < 0 {
		return fmt.Errorf("modified_overlap must not be negative")
	}
	if cfg.StartFrom == "" {
		return fmt.Errorf("start_from is required: a timestamp (RFC 3339) to read from when there is no checkpoint")
	}
	if _, err := time.Parse(time.RFC3339Nano, cfg.StartFrom); err != nil {
		return fmt.Errorf("start_from %q is not an RFC 3339 timestamp (\"now\" is not allowed: it would skip records)", cfg.StartFrom)
	}
	switch cfg.Pagination.Mode {
	case "", "none":
		cfg.Pagination.Mode = "none"
	case "cursor":
		if cfg.Pagination.NextField == "" {
			return fmt.Errorf("cursor pagination needs next_field")
		}
		if cfg.Pagination.CursorParam == "" {
			cfg.Pagination.CursorParam = "cursor"
		}
	case "page":
		if cfg.Pagination.PageParam == "" {
			cfg.Pagination.PageParam = "page"
		}
	case "link":
	default:
		return fmt.Errorf("pagination mode %q is not none, cursor, page or link", cfg.Pagination.Mode)
	}
	if cfg.Interval == 0 {
		cfg.Interval = 5 * time.Minute
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 10 * time.Second
	}
	if cfg.MaxPages == 0 {
		cfg.MaxPages = 1000
	}
	if cfg.Retry.MaxAttempts == 0 {
		cfg.Retry.MaxAttempts = dimhttp.DefaultRetryPolicy.MaxAttempts
	}
	if cfg.Retry.InitialBackoff == 0 {
		cfg.Retry.InitialBackoff = dimhttp.DefaultRetryPolicy.InitialBackoff
	}
	if cfg.Retry.MaxBackoff == 0 {
		cfg.Retry.MaxBackoff = dimhttp.DefaultRetryPolicy.MaxBackoff
	}
	return nil
}

// Start polls on the configured interval until ctx ends. A failed poll is logged and
// retried at the next interval; the checkpoint has not moved, so nothing is skipped.
func (s *Source) Start(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	s.mu.Lock()
	s.cancel = cancel
	s.done = make(chan struct{})
	done := s.done
	s.mu.Unlock()
	defer close(done)

	for {
		if err := s.poll(ctx); err != nil && ctx.Err() == nil {
			if errors.Is(err, broker.ErrReauthRequired) {
				log.Printf("[ERROR] rest source %q: %v; polling stops until the owner reconnects it (retrying at next interval)", s.name, err)
			} else {
				log.Printf("[WARN] rest source %q: poll failed, retrying at next interval: %v", s.name, err)
			}
		}
		t := time.NewTimer(s.cfg.Interval)
		select {
		case <-ctx.Done():
			t.Stop()
			return nil
		case <-t.C:
		}
	}
}

// poll reads every page of changes since the checkpoint, emits what is new, and only then
// advances the checkpoint to the newest modified time it read.
func (s *Source) poll(ctx context.Context) error {
	cursor, have, err := s.state.Cursor(ctx)
	if err != nil {
		return err
	}
	if !have && s.checkpointed {
		log.Printf("[WARN] rest source %q: checkpoint is gone; re-reading from start_from %s",
			s.name, s.cfg.StartFrom)
	}
	if have {
		s.checkpointed = true
	}
	since := s.startFrom
	if have {
		since = parseOrZero(cursor).Add(-s.cfg.ModifiedOverlap)
	}

	var newest string
	var newestAt time.Time
	err = s.fetchAll(ctx, since, func(rec map[string]interface{}) error {
		id, err := idOf(rec, s.cfg.IDField)
		if err != nil {
			return err
		}
		modified, at, err := modifiedOf(rec, s.cfg.ModifiedField, s.cfg.ModifiedFormat)
		if err != nil {
			return fmt.Errorf("record %s: %w", id, err)
		}
		if newest == "" || at.After(newestAt) {
			newest, newestAt = modified, at
		}
		done, err := s.state.AlreadyEmitted(ctx, id, modified)
		if err != nil {
			return err
		}
		if done {
			return nil
		}
		msg := engine.NewMessage(rec, s.name, "")
		msg.Headers["rest_record_id"] = id
		// Stable per version of the record: a re-read gets the same key, a changed record does not.
		msg.Metadata.CorrelationID = s.name + ":" + id + "@" + modified
		if err := s.out.Send(ctx, msg); err != nil {
			return fmt.Errorf("emit record %s: %w", id, err)
		}
		return s.state.MarkEmitted(ctx, id, modified)
	})
	if err != nil {
		return err
	}
	if newest != "" {
		if !have || newestAt.After(parseOrZero(cursor)) {
			if err := s.state.SetCursor(ctx, newest); err != nil {
				return err
			}
			s.checkpointed = true
		}
	}
	return nil
}

// fetchAll requests every page of records modified since `since` and calls fn for each.
func (s *Source) fetchAll(ctx context.Context, since time.Time, fn func(map[string]interface{}) error) error {
	p := s.cfg.Pagination
	page := 1
	cursor := ""
	next := ""
	hdr := s.sinceHeaders(since)
	for i := 0; i < s.cfg.MaxPages; i++ {
		target := next
		if target == "" {
			target = s.pageURL(since, page, cursor)
		}
		body, header, err := s.get(ctx, target, hdr)
		if err != nil {
			return err
		}
		root, err := decode(body)
		if err != nil {
			return err
		}
		records, err := recordsAt(root, s.cfg.RecordsPath)
		if err != nil {
			return err
		}
		for _, rec := range records {
			if err := fn(rec); err != nil {
				return err
			}
		}

		switch p.Mode {
		case "none":
			return nil
		case "cursor":
			v, ok := navigate(root, p.NextField)
			if !ok {
				return fmt.Errorf("next cursor %q missing from response", p.NextField)
			}
			c, _ := v.(string)
			if c == "" || len(records) == 0 {
				return nil
			}
			cursor = c
		case "page":
			if len(records) == 0 {
				return nil
			}
			page++
		case "link":
			n := nextLink(header.Get("Link"), target)
			if n == "" {
				return nil
			}
			next = n
		}
	}
	return fmt.Errorf("stopped after max_pages=%d; raise max_pages or narrow the request", s.cfg.MaxPages)
}

// pageURL builds the request for one page from the static query, the modified-since
// cursor, and the pagination state.
func (s *Source) pageURL(since time.Time, page int, cursor string) string {
	u, _ := url.Parse(s.cfg.URL)
	q := u.Query()
	for k, v := range s.cfg.Query {
		q.Set(k, v)
	}
	if s.cfg.ModifiedParam != "" {
		q.Set(s.cfg.ModifiedParam, since.UTC().Format(time.RFC3339Nano))
	}
	switch s.cfg.Pagination.Mode {
	case "cursor":
		if cursor != "" {
			q.Set(s.cfg.Pagination.CursorParam, cursor)
		}
	case "page":
		q.Set(s.cfg.Pagination.PageParam, strconv.Itoa(page))
	}
	if p := s.cfg.Pagination; p.PageSize > 0 && p.PageSizeParam != "" {
		q.Set(p.PageSizeParam, strconv.Itoa(p.PageSize))
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// sinceHeaders carries the modified-since value as an HTTP date when the source sends it in a
// header. HTTP dates have whole-second precision, so the window floors to the second; the overlap
// and dedupe already absorb that.
func (s *Source) sinceHeaders(since time.Time) map[string]string {
	if s.cfg.ModifiedHeader == "" {
		return nil
	}
	return map[string]string{s.cfg.ModifiedHeader: since.UTC().Truncate(time.Second).Format(http.TimeFormat)}
}

// get performs one GET, retrying transient failures under the retry policy.
// A Retry-After header from the vendor sets the wait, capped.
func (s *Source) get(ctx context.Context, target string, extra map[string]string) ([]byte, http.Header, error) {
	policy := s.cfg.Retry
	for attempt := 1; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return nil, nil, fmt.Errorf("build request: %w", err)
		}
		req.Header.Set("Accept", "application/json")
		for k, v := range s.cfg.Headers {
			req.Header.Set(k, v)
		}
		for k, v := range extra {
			req.Header.Set(k, v)
		}
		if s.cfg.Tokens != nil {
			tok, err := s.cfg.Tokens.Token(ctx, attempt > 1)
			if err != nil {
				// A transient broker failure is retried like a 5xx; a reconnect-required one is not.
				if errors.Is(err, broker.ErrTransient) && attempt < policy.MaxAttempts {
					if err := dimhttp.SleepCtx(ctx, dimhttp.BackoffDelay(policy, attempt, rand.Float64())); err != nil {
						return nil, nil, err
					}
					continue
				}
				return nil, nil, fmt.Errorf("broker token: %w", err)
			}
			req.Header.Set("Authorization", "Bearer "+tok)
		} else if s.cfg.BearerToken != "" {
			req.Header.Set("Authorization", "Bearer "+s.cfg.BearerToken)
		}

		resp, err := s.client.Do(req)
		if err != nil {
			if ctx.Err() != nil || attempt >= policy.MaxAttempts {
				return nil, nil, fmt.Errorf("GET failed after %d attempt(s): %w", attempt, err)
			}
			if err := dimhttp.SleepCtx(ctx, dimhttp.BackoffDelay(policy, attempt, rand.Float64())); err != nil {
				return nil, nil, err
			}
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
		resp.Body.Close()
		if readErr == nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return body, resp.Header, nil
		}
		if readErr != nil {
			err = fmt.Errorf("read response: %w", readErr)
		} else {
			err = fmt.Errorf("HTTP %d: %s", resp.StatusCode, truncate(body, 512))
		}
		if readErr != nil || !dimhttp.RetryableStatus(resp.StatusCode) || attempt >= policy.MaxAttempts {
			return nil, nil, fmt.Errorf("GET failed after %d attempt(s): %w", attempt, err)
		}
		wait := dimhttp.BackoffDelay(policy, attempt, rand.Float64())
		if ra, ok := dimhttp.ParseRetryAfter(resp.Header.Get("Retry-After"), time.Now()); ok {
			if ra > maxRetryAfter {
				ra = maxRetryAfter
			}
			wait = ra
		}
		if err := dimhttp.SleepCtx(ctx, wait); err != nil {
			return nil, nil, err
		}
	}
}

// Checkpoint returns the modified-since cursor the next poll starts from.
func (s *Source) Checkpoint() (interface{}, error) {
	c, have, err := s.state.Cursor(context.Background())
	if err != nil {
		return nil, err
	}
	if !have {
		return s.cfg.StartFrom, nil
	}
	return c, nil
}

// HealthCheck is a no-op: a pull source's connectivity is tested by each poll, and a failed
// poll is logged and retried at the next interval.
func (s *Source) HealthCheck(context.Context) error { return nil }

// Close stops polling and waits for the loop to end. The state belongs to the instance database
// and is shared, so Close does not close it.
func (s *Source) Close() error {
	s.mu.Lock()
	if s.cancel != nil {
		s.cancel()
	}
	done := s.done
	s.mu.Unlock()
	if done != nil {
		<-done
	}
	return nil
}

func decode(body []byte) (interface{}, error) {
	var root interface{}
	if err := json.Unmarshal(body, &root); err != nil {
		return nil, fmt.Errorf("response is not JSON: %w", err)
	}
	return root, nil
}

// recordsAt returns the array at path in a decoded response, as objects.
func recordsAt(root interface{}, path string) ([]map[string]interface{}, error) {
	v := root
	if path != "" {
		var ok bool
		if v, ok = navigate(root, path); !ok {
			return nil, fmt.Errorf("records path %q missing from response", path)
		}
	}
	arr, ok := v.([]interface{})
	if !ok {
		return nil, fmt.Errorf("records at %q are not an array", path)
	}
	out := make([]map[string]interface{}, 0, len(arr))
	for i, item := range arr {
		m, ok := item.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("record %d is not an object", i)
		}
		out = append(out, m)
	}
	return out, nil
}

// navigate follows a dot path through decoded JSON.
func navigate(v interface{}, path string) (interface{}, bool) {
	for _, key := range strings.Split(path, ".") {
		m, ok := v.(map[string]interface{})
		if !ok {
			return nil, false
		}
		if v, ok = m[key]; !ok {
			return nil, false
		}
	}
	return v, true
}

func idOf(rec map[string]interface{}, field string) (string, error) {
	v, ok := rec[field]
	if !ok {
		return "", fmt.Errorf("record has no %q field", field)
	}
	switch id := v.(type) {
	case string:
		if id != "" {
			return id, nil
		}
	case float64:
		return strconv.FormatFloat(id, 'f', -1, 64), nil
	}
	return "", fmt.Errorf("record %q field is not a usable ID", field)
}

// msDate matches the Microsoft JSON date that Xero sends: /Date(ms+0000)/. The offset is
// informational; the milliseconds are always UTC.
var msDate = regexp.MustCompile(`^/Date\((-?\d+)(?:[+-]\d{4})?\)/$`)

// modifiedOf reads a record's modified time and returns it as a string (the dedupe key and the
// stored cursor) and as a time. An ms_date value is stored as RFC 3339 so every key has one form;
// an rfc3339 value is kept exactly as sent, as it always was.
func modifiedOf(rec map[string]interface{}, field, format string) (string, time.Time, error) {
	s, ok := rec[field].(string)
	if !ok {
		return "", time.Time{}, fmt.Errorf("%q is not a timestamp string", field)
	}
	if format == "ms_date" {
		m := msDate.FindStringSubmatch(s)
		if m == nil {
			return "", time.Time{}, fmt.Errorf("%q %q is not a Microsoft JSON date", field, s)
		}
		ms, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil {
			return "", time.Time{}, fmt.Errorf("%q %q: %w", field, s, err)
		}
		t := time.UnixMilli(ms).UTC()
		return t.Format(time.RFC3339Nano), t, nil
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("%q %q is not RFC 3339: %w", field, s, err)
	}
	return s, t, nil
}

func parseOrZero(s string) time.Time {
	t, _ := time.Parse(time.RFC3339Nano, s)
	return t
}

// nextLink returns the rel="next" target of a Link header, resolved against base.
func nextLink(header, base string) string {
	for _, part := range strings.Split(header, ",") {
		seg := strings.Split(strings.TrimSpace(part), ";")
		if len(seg) < 2 || !strings.Contains(strings.Join(seg[1:], ";"), `rel="next"`) {
			continue
		}
		raw := strings.Trim(strings.TrimSpace(seg[0]), "<>")
		b, err := url.Parse(base)
		if err != nil {
			return ""
		}
		r, err := url.Parse(raw)
		if err != nil {
			return ""
		}
		return b.ResolveReference(r).String()
	}
	return ""
}

func truncate(b []byte, n int) string {
	if len(b) > n {
		return string(b[:n]) + "…"
	}
	return string(b)
}
