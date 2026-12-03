package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	dimhttp "github.com/naren-chakraview/dim/internal/adapters/http"
	"github.com/naren-chakraview/dim/internal/engine"
)

// vendor is a stub accounting API. Records carry an ID and an RFC 3339 modified time.
// It honors updated_since (records modified at or after it) and pages them.
type vendor struct {
	mu        sync.Mutex
	records   []map[string]interface{}
	style     string // cursor | page | link | none
	pageSize  int
	since     []string // every updated_since value received, in order
	failPage  int      // when > 0, requests for this page number fail with 500
	throttle  bool     // when true, the first request answers 429 with Retry-After: 1
	throttled bool
	srv       *httptest.Server
}

func newVendor(t *testing.T, style string) *vendor {
	t.Helper()
	v := &vendor{style: style, pageSize: 2}
	v.srv = httptest.NewServer(http.HandlerFunc(v.serve))
	t.Cleanup(v.srv.Close)
	return v
}

func (v *vendor) add(id string, modified time.Time) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.records = append(v.records, map[string]interface{}{
		"id": id, "updated_at": modified.UTC().Format(time.RFC3339Nano), "amount": 10,
	})
}

func (v *vendor) serve(w http.ResponseWriter, r *http.Request) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.throttle && !v.throttled {
		v.throttled = true
		w.Header().Set("Retry-After", "1")
		w.WriteHeader(http.StatusTooManyRequests)
		return
	}
	q := r.URL.Query()
	since := q.Get("updated_since")
	v.since = append(v.since, since)

	var matched []map[string]interface{}
	for _, rec := range v.records {
		if since == "" || rec["updated_at"].(string) >= since {
			matched = append(matched, rec)
		}
	}
	// Records are ordered by modified time, so a string comparison of RFC 3339 UTC is safe here.

	page := 1
	var start int
	switch v.style {
	case "cursor":
		start, _ = strconv.Atoi(defaultStr(q.Get("cursor"), "0"))
	case "page":
		page, _ = strconv.Atoi(defaultStr(q.Get("page"), "1"))
		start = (page - 1) * v.pageSize
	case "link":
		start, _ = strconv.Atoi(defaultStr(q.Get("offset"), "0"))
	}
	if v.failPage > 0 && page == v.failPage {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	end := start + v.pageSize
	if end > len(matched) {
		end = len(matched)
	}
	var batch []map[string]interface{}
	if start < len(matched) {
		batch = matched[start:end]
	}
	body := map[string]interface{}{"data": batch}
	switch v.style {
	case "cursor":
		if end < len(matched) {
			body["meta"] = map[string]interface{}{"next_cursor": strconv.Itoa(end)}
		} else {
			body["meta"] = map[string]interface{}{"next_cursor": nil}
		}
	case "link":
		if end < len(matched) {
			w.Header().Set("Link", fmt.Sprintf(`<%s?offset=%d&updated_since=%s>; rel="next"`, v.srv.URL, end, since))
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

func defaultStr(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

func (v *vendor) sinceValues() []string {
	v.mu.Lock()
	defer v.mu.Unlock()
	return append([]string(nil), v.since...)
}

// config returns a source config against the stub with the given pagination.
func config(v *vendor, st State, p Pagination) Config {
	return Config{
		URL:           v.srv.URL + "/invoices",
		RecordsPath:   "data",
		IDField:       "id",
		ModifiedField: "updated_at",
		ModifiedParam: "updated_since",
		StartFrom:     "2026-01-01T00:00:00Z",
		Pagination:    p,
		Interval:      20 * time.Millisecond,
		Timeout:       2 * time.Second,
		State:         st,
		Retry:         dimhttp.RetryPolicy{MaxAttempts: 3, InitialBackoff: time.Millisecond, MaxBackoff: 5 * time.Millisecond},
	}
}

// run starts a source, collects emitted record IDs, and returns when the test is done.
type run struct {
	src    *Source
	out    *engine.Channel
	cancel context.CancelFunc
	mu     sync.Mutex
	ids    []string
}

func startRun(t *testing.T, name string, cfg Config) *run {
	t.Helper()
	out := engine.NewChannel("rest-out", 1000)
	src, err := NewSource(name, cfg, out)
	if err != nil {
		t.Fatalf("NewSource: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	r := &run{src: src, out: out, cancel: cancel}
	go func() { _ = src.Start(ctx) }()
	go func() {
		for {
			msg, err := out.Recv(ctx)
			if err != nil {
				return
			}
			r.mu.Lock()
			r.ids = append(r.ids, msg.Headers["rest_record_id"].(string))
			r.mu.Unlock()
		}
	}()
	t.Cleanup(func() { r.stop() })
	return r
}

func (r *run) stop() {
	r.cancel()
	_ = r.src.Close()
}

func (r *run) emitted() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.ids...)
}

// waitFor polls until the source has emitted at least n records, or fails the test.
func (r *run) waitFor(t *testing.T, n int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for len(r.emitted()) < n {
		if time.Now().After(deadline) {
			t.Fatalf("emitted %d records, want %d: %v", len(r.emitted()), n, r.emitted())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func seed(v *vendor, n int, base time.Time) {
	for i := 0; i < n; i++ {
		v.add(fmt.Sprintf("inv-%02d", i+1), base.Add(time.Duration(i+1)*time.Minute))
	}
}

func uniqueCount(ids []string) map[string]int {
	m := map[string]int{}
	for _, id := range ids {
		m[id]++
	}
	return m
}

var base = time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

func TestCursorPaginationReadsEveryPage(t *testing.T) {
	v := newVendor(t, "cursor")
	seed(v, 5, base)
	p := Pagination{Mode: "cursor", NextField: "meta.next_cursor", CursorParam: "cursor"}
	r := startRun(t, "xero", config(v, newMemState(), p))
	r.waitFor(t, 5)
	got := uniqueCount(r.emitted())
	if len(got) != 5 {
		t.Fatalf("unique records = %d, want 5: %v", len(got), r.emitted())
	}
	for id, n := range got {
		if n != 1 {
			t.Errorf("record %s emitted %d times", id, n)
		}
	}
}

func TestPagePaginationReadsEveryPage(t *testing.T) {
	v := newVendor(t, "page")
	seed(v, 5, base)
	p := Pagination{Mode: "page", PageParam: "page"}
	r := startRun(t, "qbo", config(v, newMemState(), p))
	r.waitFor(t, 5)
	if got := uniqueCount(r.emitted()); len(got) != 5 {
		t.Fatalf("unique records = %d, want 5", len(got))
	}
}

func TestLinkPaginationReadsEveryPage(t *testing.T) {
	v := newVendor(t, "link")
	seed(v, 5, base)
	p := Pagination{Mode: "link"}
	r := startRun(t, "stripe", config(v, newMemState(), p))
	r.waitFor(t, 5)
	if got := uniqueCount(r.emitted()); len(got) != 5 {
		t.Fatalf("unique records = %d, want 5", len(got))
	}
}

// A clean restart resumes from the checkpoint: the second instance emits only what is new,
// and the record at the checkpoint boundary is not emitted twice.
func TestRestartResumesWithoutSkippingOrDuplicating(t *testing.T) {
	v := newVendor(t, "cursor")
	seed(v, 4, base)
	st := newMemState()
	p := Pagination{Mode: "cursor", NextField: "meta.next_cursor", CursorParam: "cursor"}

	a := startRun(t, "xero", config(v, st, p))
	a.waitFor(t, 4)
	a.stop()

	seed2 := []string{"inv-05", "inv-06"}
	for i, id := range seed2 {
		v.add(id, base.Add(time.Duration(10+i)*time.Minute))
	}
	b := startRun(t, "xero", config(v, st, p))
	b.waitFor(t, 2)
	time.Sleep(100 * time.Millisecond)

	for id, n := range uniqueCount(b.emitted()) {
		if n != 1 {
			t.Errorf("after restart %s emitted %d times", id, n)
		}
	}
	got := uniqueCount(b.emitted())
	for _, id := range seed2 {
		if got[id] != 1 {
			t.Errorf("new record %s not emitted exactly once after restart", id)
		}
	}
	if len(got) != 2 {
		t.Errorf("after restart emitted %v, want only the two new records", b.emitted())
	}
}

// A poll that fails partway (page 2 errors) must not advance the checkpoint: the next poll
// re-reads from the old cursor, emits what was missed, and does not duplicate page 1.
func TestMidRunFailureDoesNotSkipRecords(t *testing.T) {
	v := newVendor(t, "page")
	seed(v, 5, base)
	v.failPage = 2
	st := newMemState()
	r := startRun(t, "qbo", config(v, st, Pagination{Mode: "page", PageParam: "page"}))

	// Let at least one poll fail on page 2 with page 1 already emitted.
	time.Sleep(150 * time.Millisecond)
	if n := len(r.emitted()); n > 2 {
		t.Fatalf("emitted %d records while page 2 was failing, want at most page 1", n)
	}

	v.mu.Lock()
	v.failPage = 0
	v.mu.Unlock()
	r.waitFor(t, 5)
	time.Sleep(100 * time.Millisecond)
	got := uniqueCount(r.emitted())
	if len(got) != 5 {
		t.Fatalf("unique records = %d, want 5 (none skipped)", len(got))
	}
	for id, n := range got {
		if n != 1 {
			t.Errorf("record %s emitted %d times after recovery", id, n)
		}
	}
}

// requestedFrom reports whether any poll read from the given modified-since value.
func requestedFrom(v *vendor, since string) bool {
	for _, s := range v.sinceValues() {
		if s == since {
			return true
		}
	}
	return false
}

// Release gate: losing the checkpoint under a running instance must not make it skip forward.
// Losing only the cursor, the source re-reads from start_from. Records it already emitted are
// not emitted again, and the record that arrives meanwhile is emitted: nothing is skipped and
// nothing is duplicated.
func TestCursorLostUnderRunningInstanceRereadsWithoutSkippingOrDuplicating(t *testing.T) {
	v := newVendor(t, "cursor")
	seed(v, 3, base)
	st := newMemState()
	r := startRun(t, "xero", config(v, st, Pagination{Mode: "cursor", NextField: "meta.next_cursor", CursorParam: "cursor"}))
	r.waitFor(t, 3)

	st.forgetCursor()
	v.add("inv-04", base.Add(10*time.Minute))
	r.waitFor(t, 4)
	r.stop()

	if !requestedFrom(v, "2026-01-01T00:00:00Z") {
		t.Fatalf("after the cursor was lost, no request used start_from; updated_since values: %v", v.sinceValues())
	}
	got := r.emitted()
	if len(got) != 4 || len(uniqueCount(got)) != 4 {
		t.Errorf("emitted %v: want 4 records, each exactly once", got)
	}
}

// Release gate, full loss: if the cursor and every dedupe record are gone, the source re-reads
// everything from start_from and re-emits it. That is the safe failure: slow, never a skip.
func TestAllStateLostUnderRunningInstanceRereadsFromStart(t *testing.T) {
	v := newVendor(t, "cursor")
	seed(v, 3, base)
	st := newMemState()
	r := startRun(t, "xero", config(v, st, Pagination{Mode: "cursor", NextField: "meta.next_cursor", CursorParam: "cursor"}))
	r.waitFor(t, 3)

	st.forgetAll()
	r.waitFor(t, 6)
	r.stop()

	if !requestedFrom(v, "2026-01-01T00:00:00Z") {
		t.Fatalf("after all state was lost, no request used start_from; updated_since values: %v", v.sinceValues())
	}
	if got := uniqueCount(r.emitted()); len(got) != 3 {
		t.Errorf("unique records = %d, want 3 (all re-read, none skipped)", len(got))
	}
}

// A 429 with Retry-After: 1 must wait about a second before the retry, then succeed.
func TestRateLimitedRequestHonorsRetryAfter(t *testing.T) {
	v := newVendor(t, "cursor")
	seed(v, 2, base)
	v.throttle = true
	cfg := config(v, newMemState(), Pagination{Mode: "cursor", NextField: "meta.next_cursor", CursorParam: "cursor"})
	start := time.Now()
	r := startRun(t, "xero", cfg)
	r.waitFor(t, 2)
	if elapsed := time.Since(start); elapsed < time.Second {
		t.Errorf("retried after %v; Retry-After: 1 requires at least 1s", elapsed)
	}
}

func TestStartFromIsRequiredAndNotNow(t *testing.T) {
	v := newVendor(t, "cursor")
	out := engine.NewChannel("o", 1)
	for _, sf := range []string{"", "now", "yesterday"} {
		cfg := config(v, newMemState(), Pagination{Mode: "cursor", NextField: "x"})
		cfg.StartFrom = sf
		if _, err := NewSource("x", cfg, out); err == nil {
			t.Errorf("start_from %q accepted; a missing or non-timestamp start must be rejected, never treated as now", sf)
		}
	}
}
