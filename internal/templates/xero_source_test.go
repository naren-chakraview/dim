package templates

import (
	"testing"
	"time"
)

// TestXeroSourcesReadEveryPageInOrder: every Xero template's source sends the modified-since value
// as If-Modified-Since (not a query parameter), reads Microsoft JSON dates, pages with page=N until
// a page is empty, orders by UpdatedDateUTC, and has a start_from and an overlap window.
//
// Without page paging a poll reads only the first page and the cursor moves past the rest, so the
// rest are lost without an error. Without order the cursor can move past a record moved between
// pages during the read. Both are the failure modes this test pins.
func TestXeroSourcesReadEveryPageInOrder(t *testing.T) {
	for _, key := range []string{"xero/invoice", "xero/payment", "xero/customer"} {
		key := key
		t.Run(key, func(t *testing.T) {
			src := loadTemplate(t, key).Source

			if _, ok := src["modified_param"]; ok {
				t.Error("modified_param is set; Xero reads the modified-since value from the If-Modified-Since header")
			}
			wantStr := map[string]string{
				"modified_field":  "UpdatedDateUTC",
				"modified_header": "If-Modified-Since",
				"modified_format": "ms_date",
			}
			for k, want := range wantStr {
				if got, _ := src[k].(string); got != want {
					t.Errorf("%s = %q, want %q", k, got, want)
				}
			}

			pag, _ := src["pagination"].(map[string]interface{})
			if pag == nil || pag["mode"] != "page" || pag["page_param"] != "page" {
				t.Errorf("pagination = %v, want mode page with page_param page", pag)
			}

			q, _ := src["query"].(map[string]interface{})
			if order, _ := q["order"].(string); order != "UpdatedDateUTC ASC" {
				t.Errorf("query.order = %q, want %q", order, "UpdatedDateUTC ASC")
			}

			start, _ := src["start_from"].(string)
			if _, err := time.Parse(time.RFC3339Nano, start); err != nil {
				t.Errorf("start_from %q is not an RFC 3339 timestamp: %v", start, err)
			}

			overlap, ok := src["modified_overlap_ms"].(int)
			if !ok || overlap < 1000 {
				t.Errorf("modified_overlap_ms = %v, want at least 1000 (a whole second)", src["modified_overlap_ms"])
			}
		})
	}
}
