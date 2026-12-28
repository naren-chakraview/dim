package daemon

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/schemas"
)

// xeroServer answers as Xero does, but ignores the filter, so that the mapping has something to refuse. Two
// records are on a page, and an empty page ends the list.
type xeroServer struct {
	*httptest.Server
	mu      sync.Mutex
	records []doc
	since   time.Time // the last If-Modified-Since
	where   string
}

func newXeroServer(t *testing.T, list string) *xeroServer {
	s := &xeroServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		since, err := http.ParseTime(r.Header.Get("If-Modified-Since"))
		if err != nil {
			t.Errorf("If-Modified-Since: %v", err)
		}
		s.since, s.where = since, r.URL.Query().Get("where")
		var changed []doc
		for _, rec := range s.records {
			var ms int64
			_, _ = fmt.Sscanf(rec["UpdatedDateUTC"].(string), "/Date(%d", &ms)
			if !time.UnixMilli(ms).Before(since) {
				changed = append(changed, rec)
			}
		}
		var page int
		_, _ = fmt.Sscan(r.URL.Query().Get("page"), &page)
		from := min(2*(page-1), len(changed))
		_ = json.NewEncoder(w).Encode(doc{list: append([]doc{}, changed[from:min(from+2, len(changed))]...)})
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *xeroServer) add(rec doc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.records = append(s.records, rec)
}

func (s *xeroServer) asked() (time.Time, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.since, s.where
}

// A record that the mapping refuses goes to the error path once, and the feed goes on: the records after it
// are delivered, on its page, on the next page and on a later poll, and the cursor moves past it, also when
// it is the newest one. The daemon runs the shipped templates against a stand-in for Xero.
func TestARefusedXeroRecordDoesNotStopTheFeed(t *testing.T) {
	for _, c := range []struct{ resource, id, field, sales, supplier, refusal string }{
		{"invoice", "InvoiceID", "Type", "ACCREC", "ACCPAY", "not a customer invoice"},
		{"payment", "PaymentID", "PaymentType", "ACCRECPAYMENT", "ACCPAYPAYMENT", "not a payment of a customer invoice"},
	} {
		t.Run(c.resource, func(t *testing.T) {
			dir := filepath.Join("..", "..", "templates", "xero")
			raw, err := os.ReadFile(filepath.Join(dir, c.resource+".template.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			var tpl struct {
				Canonical, Mapping string
				Source             doc
			}
			if err := yaml.Unmarshal(raw, &tpl); err != nil {
				t.Fatal(err)
			}
			captured, err := os.ReadFile(filepath.Join(dir, "testdata", c.resource+".input.json"))
			if err != nil {
				t.Fatal(err)
			}
			start := time.Date(2026, 1, 20, 0, 0, 0, 0, time.UTC)
			record := func(id, kind string, hour int) doc {
				var rec doc
				if err := json.Unmarshal(captured, &rec); err != nil {
					t.Fatal(err)
				}
				rec[c.id], rec[c.field] = id, kind
				rec["UpdatedDateUTC"] = fmt.Sprintf("/Date(%d+0000)/", start.Add(time.Duration(hour)*time.Hour).UnixMilli())
				return rec
			}

			list := tpl.Source["records_path"].(string)
			xero := newXeroServer(t, list)
			xero.add(record("refused-1", c.supplier, 1))
			xero.add(record("sales-1", c.sales, 2))
			xero.add(record("refused-2", c.supplier, 3))
			xero.add(record("sales-2", c.sales, 4))
			xero.add(record("refused-3", c.supplier, 5))

			// The template's own source and mapping. The factory reads the list's name from "records", which
			// the template calls records_path.
			source := tpl.Source
			source["url"], source["records"], source["interval_ms"] = xero.URL, list, 50
			source["auth"] = doc{"bearer": "xero-token"}
			schemaJSON, _ := schemas.CanonicalSchema(tpl.Canonical)
			var schema doc
			if err := json.Unmarshal(schemaJSON, &schema); err != nil {
				t.Fatal(err)
			}
			in := newInstance(t, "0")
			file := doc{"version": 1,
				"sources": doc{"in": doc{"type": "http", "auth": "none", "url": "http://localhost/ingest"}, "xero": source},
				"sinks":   doc{"output": doc{"type": "file", "path": in.out}, "errors": doc{"type": "file", "path": in.errs}},
				"routes": doc{
					"keeper": doc{"from": "in", "sinks": []string{"errors"}, "error_path": doc{"target": "errors"}, "steps": []doc{{"filter": doc{"expr": "true"}}}},
					"sales": doc{"from": "xero", "sinks": []string{"output"},
						"error_path": doc{"target": "errors", "retry": doc{"max_attempts": 3, "backoff_ms": 10}},
						"contracts":  []doc{{"id": tpl.Canonical, "version": "1.0.0", "strict": true, "schema": schema}},
						"steps":      []doc{{"translate": doc{"expr": tpl.Mapping}}, {"contract": doc{"id": tpl.Canonical}}}}}}
			b, err := yaml.Marshal(file)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(in.cfgPath, b, 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := config.LoadRouteConfig(in.cfgPath); err != nil {
				t.Fatal(err)
			}
			in.start()

			// Each line of a sink's file names its record once in the headers that the source sets.
			times := func(path, id string) int { return countContaining(path, `"rest_record_id":"`+id) }
			once := func(path, id string) bool { return times(path, id) == 1 }
			waitFor(t, 15*time.Second, "both sales records and all three refusals", func() bool {
				return once(in.out, "sales-1") && once(in.out, "sales-2") &&
					once(in.errs, "refused-1") && once(in.errs, "refused-2") && once(in.errs, "refused-3")
			})
			// The newest record is a refused one. The cursor is at it, less the template's one minute of overlap.
			waitFor(t, 10*time.Second, "the cursor to pass the refused record", func() bool {
				since, _ := xero.asked()
				return since.Equal(start.Add(5*time.Hour - time.Minute))
			})
			xero.add(record("sales-3", c.sales, 6))
			waitFor(t, 10*time.Second, "a later sales record", func() bool { return once(in.out, "sales-3") })
			waitFor(t, 10*time.Second, "the cursor to pass it", func() bool {
				since, _ := xero.asked()
				return since.Equal(start.Add(6*time.Hour - time.Minute))
			})
			in.stop()

			if n := times(in.out, "refused-"); n != 0 {
				t.Errorf("%d refused records were delivered", n)
			}
			for _, id := range []string{"refused-1", "refused-2", "refused-3"} {
				if !once(in.errs, id) {
					t.Errorf("%s is on the error path %d times, want once", id, times(in.errs, id))
				}
			}
			errs, _ := os.ReadFile(in.errs)
			lines := strings.Split(strings.TrimSpace(string(errs)), "\n")
			if len(lines) != 3 {
				t.Errorf("%d messages on the error path, want 3", len(lines))
			}
			for _, line := range lines {
				if !strings.Contains(line, c.refusal) || !strings.Contains(line, `"retry_attempt":0`) {
					t.Errorf("want the reason %q and no retry: %s", c.refusal, line)
				}
			}
			if _, where := xero.asked(); where != c.field+`=="`+c.sales+`"` {
				t.Errorf("Xero was asked for %q, want only %s", where, c.sales)
			}
		})
	}
}
