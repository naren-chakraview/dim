package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	dimhttp "github.com/naren-chakraview/dim/internal/adapters/http"
)

// xeroStub stands in for Xero's GET /Invoices. Records carry UpdatedDateUTC in Xero's Microsoft
// JSON date form, and the stub records each If-Modified-Since header and query it receives. It
// answers page 1 with every record and page 2 empty, which is enough for a page-mode poll to stop.
type xeroStub struct {
	mu      sync.Mutex
	srv     *httptest.Server
	records []map[string]interface{}
	headers []string
	queries []url.Values
}

func newXeroStub(t *testing.T) *xeroStub {
	t.Helper()
	s := &xeroStub{}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.srv.Close)
	return s
}

func xeroDate(t time.Time) string {
	return fmt.Sprintf("/Date(%d+0000)/", t.UnixMilli())
}

func (s *xeroStub) add(id string, modified time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = append(s.records, map[string]interface{}{
		"InvoiceID": id, "UpdatedDateUTC": xeroDate(modified),
	})
}

func (s *xeroStub) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.headers = append(s.headers, r.Header.Get("If-Modified-Since"))
	s.queries = append(s.queries, r.URL.Query())
	batch := []map[string]interface{}{}
	if r.URL.Query().Get("page") == "1" {
		batch = s.records
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprintf(w, `{"Invoices": %s}`, mustJSON(batch))
}

func (s *xeroStub) requests() ([]string, []url.Values) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.headers...), append([]url.Values(nil), s.queries...)
}

func mustJSON(v interface{}) string {
	if v == nil {
		return "[]"
	}
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// xeroConfig is the Xero invoice source as the template describes it: Microsoft JSON dates, the
// modified-since value in the If-Modified-Since header, and page-mode pagination.
func xeroConfig(srvURL string, st State) Config {
	return Config{
		URL:            srvURL + "/Invoices",
		RecordsPath:    "Invoices",
		IDField:        "InvoiceID",
		ModifiedField:  "UpdatedDateUTC",
		ModifiedFormat: "ms_date",
		ModifiedHeader: "If-Modified-Since",
		StartFrom:      "2018-01-01T00:00:00Z",
		Pagination:     Pagination{Mode: "page", PageParam: "page"},
		Interval:       20 * time.Millisecond,
		Timeout:        2 * time.Second,
		State:          st,
		Retry:          dimhttp.RetryPolicy{MaxAttempts: 1},
	}
}

func waitCursor(t *testing.T, st *memState) time.Time {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		cur, ok, _ := st.Cursor(context.Background())
		if ok {
			got, err := time.Parse(time.RFC3339Nano, cur)
			if err != nil {
				t.Fatalf("cursor %q is not RFC 3339: %v", cur, err)
			}
			return got
		}
		if time.Now().After(deadline) {
			t.Fatal("no cursor was stored")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestMsDateCursorIsReadAndStoredAsRFC3339: a Xero record's Microsoft JSON date parses, and the
// cursor is stored in RFC 3339 so the checkpoint and dedupe keys have one form.
func TestMsDateCursorIsReadAndStoredAsRFC3339(t *testing.T) {
	stub := newXeroStub(t)
	modified := time.Date(2018, 11, 2, 16, 31, 30, 160_000_000, time.UTC)
	stub.add("inv-1", modified)
	st := newMemState()
	r := startRun(t, "xero-invoices", xeroConfig(stub.srv.URL, st))
	r.waitFor(t, 1)

	if got := waitCursor(t, st); !got.Equal(modified) {
		t.Fatalf("cursor = %v, want %v", got, modified)
	}
	if ids := r.emitted(); len(ids) != 1 || ids[0] != "inv-1" {
		t.Fatalf("emitted %v, want [inv-1]", ids)
	}
}

// TestModifiedHeaderCarriesHTTPDateNotQuery: with a stored cursor, the since value goes in the
// If-Modified-Since header as an HTTP date, and no query parameter carries it.
func TestModifiedHeaderCarriesHTTPDateNotQuery(t *testing.T) {
	stub := newXeroStub(t)
	st := newMemState()
	if err := st.SetCursor(context.Background(), "2018-11-02T16:31:30.16Z"); err != nil {
		t.Fatal(err)
	}
	startRun(t, "xero-invoices", xeroConfig(stub.srv.URL, st))

	deadline := time.Now().Add(5 * time.Second)
	for {
		headers, _ := stub.requests()
		if len(headers) > 0 {
			if headers[0] != "Fri, 02 Nov 2018 16:31:30 GMT" {
				t.Fatalf("If-Modified-Since = %q, want the cursor as an HTTP date", headers[0])
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no request reached the stub")
		}
		time.Sleep(5 * time.Millisecond)
	}
	_, queries := stub.requests()
	for k := range queries[0] {
		if k != "page" {
			t.Fatalf("query carries %q; only page belongs in the query for a header-based modified-since", k)
		}
	}
}

// TestOverlapWidensTheModifiedSinceWindow: the window starts modified_overlap before the cursor,
// truncated to whole seconds because an HTTP date cannot carry more precision.
func TestOverlapWidensTheModifiedSinceWindow(t *testing.T) {
	stub := newXeroStub(t)
	st := newMemState()
	_ = st.SetCursor(context.Background(), "2018-11-02T16:31:30.16Z")
	cfg := xeroConfig(stub.srv.URL, st)
	cfg.ModifiedOverlap = 90 * time.Second
	startRun(t, "xero-invoices", cfg)

	deadline := time.Now().Add(5 * time.Second)
	for {
		headers, _ := stub.requests()
		if len(headers) > 0 {
			if headers[0] != "Fri, 02 Nov 2018 16:30:00 GMT" {
				t.Fatalf("If-Modified-Since = %q, want 16:30:00 (cursor minus 90s)", headers[0])
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("no request reached the stub")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestOverlapDoesNotReemitRecords: a record inside the overlap that was already emitted is not
// emitted again; a record after the cursor is.
func TestOverlapDoesNotReemitRecords(t *testing.T) {
	stub := newXeroStub(t)
	cursor := time.Date(2018, 11, 2, 16, 31, 30, 160_000_000, time.UTC)
	stub.add("old", cursor.Add(-30*time.Second))
	stub.add("new", cursor.Add(time.Second))
	st := newMemState()
	ctx := context.Background()
	_ = st.SetCursor(ctx, cursor.Format(time.RFC3339Nano))
	_ = st.MarkEmitted(ctx, "old", cursor.Add(-30*time.Second).Format(time.RFC3339Nano))
	cfg := xeroConfig(stub.srv.URL, st)
	cfg.ModifiedOverlap = 90 * time.Second
	r := startRun(t, "xero-invoices", cfg)
	r.waitFor(t, 1)
	time.Sleep(50 * time.Millisecond)

	if ids := r.emitted(); len(ids) != 1 || ids[0] != "new" {
		t.Fatalf("emitted %v, want only [new]", ids)
	}
}

// TestCursorFormatAndOverlapAreValidated: unknown formats, an ambiguous or missing modified-since
// transport, and a negative overlap are refused before anything runs.
func TestCursorFormatAndOverlapAreValidated(t *testing.T) {
	base := func() Config {
		return Config{
			URL:           "https://api.example.test/invoices",
			IDField:       "id",
			ModifiedField: "updated",
			ModifiedParam: "since",
			StartFrom:     "2026-01-01T00:00:00Z",
		}
	}
	cases := map[string]func(*Config){
		"unknown format":        func(c *Config) { c.ModifiedFormat = "unix" },
		"param and header both": func(c *Config) { c.ModifiedHeader = "If-Modified-Since" },
		"neither param nor hdr": func(c *Config) { c.ModifiedParam = "" },
		"negative overlap":      func(c *Config) { c.ModifiedOverlap = -time.Second },
	}
	for name, mutate := range cases {
		c := base()
		mutate(&c)
		if err := ValidateConfig(&c); err == nil {
			t.Errorf("%s: ValidateConfig accepted it", name)
		}
	}
	ok := base()
	ok.ModifiedParam = ""
	ok.ModifiedHeader = "If-Modified-Since"
	ok.ModifiedFormat = "ms_date"
	ok.ModifiedOverlap = time.Minute
	if err := ValidateConfig(&ok); err != nil {
		t.Errorf("valid Xero-shaped config refused: %v", err)
	}
}
