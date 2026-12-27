package management

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/naren-chakraview/dim/internal/pgstore"
)

// aggregate_records and query_records, over the records M11.1 and M11.2 captured from the QuickBooks
// sandbox. Every rule is tested on every transport: REST, MCP and A2A.

const (
	aggregate = "aggregate_records"
	query     = "query_records"
	testRoute = "quickbooks-bills"
	testRV    = "9f2c41d07a3e"
)

var transports = []string{"rest", "mcp", "a2a"}

type obj = map[string]any

// ownStore opens the test database in a schema of its own, so the totals cover this test's records only.
func ownStore(t *testing.T) (*pgstore.Store, *sql.DB) {
	t.Helper()
	base := os.Getenv("DIM_TEST_DATABASE_URL")
	if base == "" {
		t.Skip("DIM_TEST_DATABASE_URL not set: live management tests skipped")
	}
	admin, err := sql.Open("postgres", base)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Close() })
	schema := fmt.Sprintf("mgq_%d", time.Now().UnixNano())
	if _, err := admin.Exec(`CREATE SCHEMA ` + schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = admin.Exec(`DROP SCHEMA ` + schema + ` CASCADE`) })
	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	st, err := pgstore.Open(context.Background(), u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	db, err := sql.Open("postgres", u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return st, db
}

func serve(t *testing.T, st *pgstore.Store, limits ReadLimits) *httptest.Server {
	t.Helper()
	svc := NewService(st).WithRoles([]string{RecordsReadRole}).WithReadLimits(limits)
	srv := httptest.NewServer(Handler(svc, static(testToken, nil)))
	t.Cleanup(srv.Close)
	return srv
}

// call runs one operation over one transport. It returns the answer, or the refusal's text.
func call(t *testing.T, srv *httptest.Server, transport, op string, request any) (obj, string) {
	t.Helper()
	b := string(mustJSON(t, request))
	var raw, text string
	switch transport {
	case "rest":
		var code int
		code, raw = do(t, srv, "POST", "/v1/records/"+strings.TrimSuffix(op, "_records"), "Bearer "+testToken, b)
		text = raw
		var out obj
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			t.Fatalf("%s: %v (%s)", op, err, raw)
		}
		if msg, failed := out["error"].(string); failed != (code >= 400) {
			t.Fatalf("%s: status %d with body %s", op, code, raw)
		} else if failed {
			return nil, msg
		}
		return out, ""
	case "mcp":
		var isErr bool
		text, isErr = callRead(t, srv, op, b)
		return decodeResult(t, text, isErr)
	default:
		var parts map[string]json.RawMessage // raw, so that a number is sent as it was written
		if err := json.Unmarshal([]byte(b), &parts); err != nil {
			t.Fatal(err)
		}
		req := obj{}
		for k, v := range parts {
			req[k] = v
		}
		out := sendMessage(t, srv.URL, testToken, op, req)
		var a struct {
			Result struct {
				Task struct {
					Status    struct{ State string }
					Artifacts []struct {
						Parts []struct {
							Data struct {
								Content []struct{ Text string }
								IsError bool
							}
						}
					}
				}
			}
			Error *struct{ Message string }
		}
		if err := json.Unmarshal(mustJSON(t, out), &a); err != nil {
			t.Fatal(err)
		}
		if a.Error != nil {
			return nil, a.Error.Message
		}
		data := a.Result.Task.Artifacts[0].Parts[0].Data
		if failed := a.Result.Task.Status.State == "TASK_STATE_FAILED"; failed != data.IsError {
			t.Fatalf("%s: state %s with isError %v", op, a.Result.Task.Status.State, data.IsError)
		}
		return decodeResult(t, data.Content[0].Text, data.IsError)
	}
}

func decodeResult(t *testing.T, text string, isErr bool) (obj, string) {
	t.Helper()
	var out obj
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatalf("%v (%s)", err, text)
	}
	if isErr {
		return nil, out["error"].(string)
	}
	return out, ""
}

// overEach runs f once per transport.
func overEach(t *testing.T, f func(t *testing.T, transport string)) {
	t.Helper()
	for _, tr := range transports {
		t.Run(tr, func(t *testing.T) { f(t, tr) })
	}
}

func answer(t *testing.T, srv *httptest.Server, transport, op string, request any) obj {
	t.Helper()
	out, refusal := call(t, srv, transport, op, request)
	if refusal != "" {
		t.Fatalf("%s %s was refused: %s", op, mustJSON(t, request), refusal)
	}
	return out
}

func refuse(t *testing.T, srv *httptest.Server, transport, op string, request any, want ...string) {
	t.Helper()
	out, refusal := call(t, srv, transport, op, request)
	if out != nil {
		t.Errorf("%s %s was answered: %v", op, mustJSON(t, request), out)
		return
	}
	for _, w := range want {
		if !strings.Contains(refusal, w) {
			t.Errorf("%s %s: refusal %q does not contain %q", op, mustJSON(t, request), refusal, w)
		}
	}
}

func wantRows(t *testing.T, out obj, want ...obj) {
	t.Helper()
	got := out["rows"]
	var w any
	if err := json.Unmarshal(mustJSON(t, append([]obj{}, want...)), &w); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, w) {
		t.Errorf("rows =\n%s\nwant\n%s", mustJSON(t, got), mustJSON(t, w))
	}
}

func golden(t *testing.T, name string) obj {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("../../templates/quickbooks-online/testdata", name+".golden.json"))
	if err != nil {
		t.Fatal(err)
	}
	var out obj
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func sourceID(body obj) string { return body["source"].(obj)["id"].(string) }

// put keeps one version of a record, read ago before now.
func put(t *testing.T, st *pgstore.Store, route, schema, version string, body any, ago time.Duration) {
	t.Helper()
	at := time.Now().UTC().Add(-ago)
	id := version
	if m, ok := body.(obj); ok {
		if src, ok := m["source"].(obj); ok {
			id = fmt.Sprintf("qbo:%v@%s", src["id"], version)
		}
	}
	err := st.PutRecord(context.Background(), pgstore.RecordRow{Route: route, Schema: schema, RecordID: id,
		RouteVersion: testRV, ContractVersion: "sha256:abc", Body: body, IngestedAt: at, ExpiresAt: at.Add(24 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
}

var billGoldens = []string{"bill.dim-1", "bill.dim-2", "bill.dim-3", "bill.dim-4", "bill.dim-6", "bill.dim-7",
	"bill.sub-account", "bill.items-only", "vendor_credit.dim-5"}

// sandbox keeps every captured bill and vendor credit once, and serves them.
func sandbox(t *testing.T) (*httptest.Server, *pgstore.Store, *sql.DB) {
	t.Helper()
	st, db := ownStore(t)
	for _, g := range billGoldens {
		put(t, st, testRoute, "bill.v1", "v1", golden(t, g), time.Hour)
	}
	return serve(t, st, ReadLimits{}), st, db
}

var (
	owedStatus = obj{"field": "status", "in": []string{"open", "partially_paid"}}
	usd        = obj{"field": "currency", "equals": "USD"}
	billsOnly  = obj{"field": "type", "equals": "invoice"}
	sumDue     = obj{"sum": "amount_due_minor"}
	countAll   = obj{"count": "*"}
)

// What is owed on open and partly paid bills is 2550.00, and the 50.00 left of credit DIM-5 is a figure
// of its own: never added (2600.00) and never taken off (2500.00).
func TestOwedKeepsCreditNotesApart(t *testing.T) {
	srv, _, _ := sandbox(t)
	overEach(t, func(t *testing.T, tr string) {
		out := answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "where": []obj{owedStatus},
			"group_by": []string{"type", "currency"}, "measures": []obj{sumDue, countAll}})
		wantRows(t, out,
			obj{"type": "credit_note", "currency": "USD", "sum_amount_due_minor": 5000, "count": 1},
			obj{"type": "invoice", "currency": "USD", "sum_amount_due_minor": 255000, "count": 6})
		out = answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "where": []obj{owedStatus, usd, billsOnly}, "measures": []obj{sumDue}})
		wantRows(t, out, obj{"sum_amount_due_minor": 255000})
	})
}

// The design note's example gives the answer the note shows, on the captured records.
func TestDesignNoteExample(t *testing.T) {
	b, err := os.ReadFile("../../design/records-read-api.md")
	if err != nil {
		t.Fatal(err)
	}
	blocks := strings.Split(string(b), "```json\n")
	if len(blocks) < 3 {
		t.Fatal("the design note has no example")
	}
	parse := func(s string) obj {
		var out obj
		if err := json.Unmarshal([]byte(strings.SplitN(s, "```", 2)[0]), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	request, want := parse(blocks[1]), parse(blocks[2])
	srv, _, _ := sandbox(t)
	overEach(t, func(t *testing.T, tr string) {
		got := answer(t, srv, tr, aggregate, request)
		asOf, err := time.Parse(time.RFC3339Nano, got["as_of"].(string))
		if err != nil || time.Since(asOf).Abs() > time.Minute {
			t.Errorf("as_of = %v (%v), want about now", got["as_of"], err)
		}
		got["as_of"] = want["as_of"]
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got\n%s\nwant\n%s", mustJSON(t, got), mustJSON(t, want))
		}
	})
}

// Money in two currencies is never one figure.
func TestMoneyNeedsOneCurrency(t *testing.T) {
	srv, st, _ := sandbox(t)
	eur := golden(t, "bill.dim-4")
	eur["source"].(obj)["id"], eur["currency"] = "900", "EUR"
	put(t, st, testRoute, "bill.v1", "v1", eur, time.Hour)
	overEach(t, func(t *testing.T, tr string) {
		for _, op := range []string{"sum", "min", "max", "avg"} {
			for _, field := range []string{"amount_due_minor", "lines.amount_minor"} {
				m := []obj{{op: field}}
				refuse(t, srv, tr, aggregate, obj{"record": "bill.v1", "where": []obj{billsOnly}, "measures": m}, "currency", field)
				two := obj{"field": "currency", "in": []string{"USD", "EUR"}}
				refuse(t, srv, tr, aggregate, obj{"record": "bill.v1", "where": []obj{billsOnly, two}, "measures": m}, "currency", field)
				not := obj{"field": "currency", "is_empty": false}
				refuse(t, srv, tr, aggregate, obj{"record": "bill.v1", "where": []obj{billsOnly, not}, "measures": m}, "currency", field)
				one := obj{"field": "currency", "in": []string{"USD"}}
				answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "where": []obj{billsOnly, one}, "measures": m})
			}
		}
		// The rule is about the record, not only about bills.
		refuse(t, srv, tr, aggregate, obj{"record": "bill_payment.v1", "measures": []obj{{"sum": "amount_minor"}}}, "currency")
		out := answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "where": []obj{billsOnly, owedStatus}, "group_by": []string{"currency"},
			"measures": []obj{sumDue, {"min": "amount_due_minor"}, {"max": "amount_due_minor"}, {"avg": "amount_due_minor"}}})
		wantRows(t, out,
			obj{"currency": "EUR", "sum_amount_due_minor": 37500, "min_amount_due_minor": 37500, "max_amount_due_minor": 37500, "avg_amount_due_minor": 37500},
			obj{"currency": "USD", "sum_amount_due_minor": 255000, "min_amount_due_minor": 15500, "max_amount_due_minor": 80000, "avg_amount_due_minor": 42500})
		// Counting needs no currency.
		out = answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "measures": []obj{countAll}})
		wantRows(t, out, obj{"count": 10})
	})
}

// Credit notes are never added to bills, in money or in quantities. A record with no type has no such rule.
func TestMeasuresNeedOneType(t *testing.T) {
	srv, st, _ := sandbox(t)
	put(t, st, "quickbooks-payments", "bill_payment.v1", "v1", golden(t, "bill_payment.two-bills"), time.Hour)
	overEach(t, func(t *testing.T, tr string) {
		for _, op := range []string{"sum", "min", "max", "avg"} {
			for _, field := range []string{"amount_due_minor", "lines.amount_minor", "lines.quantity"} {
				m := []obj{{op: field}}
				refuse(t, srv, tr, aggregate, obj{"record": "bill.v1", "where": []obj{usd}, "measures": m}, "type", field)
				both := obj{"field": "type", "in": []string{"invoice", "credit_note"}}
				refuse(t, srv, tr, aggregate, obj{"record": "bill.v1", "where": []obj{usd, both}, "measures": m}, "type", field)
				answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "where": []obj{usd, billsOnly}, "measures": m})
				answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "where": []obj{usd}, "group_by": []string{"type"}, "measures": m})
			}
		}
		out := answer(t, srv, tr, aggregate, obj{"record": "bill_payment.v1", "where": []obj{usd}, "measures": []obj{{"sum": "amount_minor"}}})
		wantRows(t, out, obj{"sum_amount_minor": 13500})
	})
}

// A limit leaves out whole groups and says so. The groups that are there have their whole totals.
func TestLimitNeverCutsATotal(t *testing.T) {
	srv, _, _ := sandbox(t)
	request := func(limit int) obj {
		return obj{"record": "bill.v1", "where": []obj{owedStatus, usd, billsOnly}, "group_by": []string{"vendor.id"},
			"measures": []obj{sumDue, countAll}, "limit": limit}
	}
	v35 := obj{"vendor.id": "35", "sum_amount_due_minor": 165500, "count": 3}
	v46 := obj{"vendor.id": "46", "sum_amount_due_minor": 20500, "count": 1}
	v49 := obj{"vendor.id": "49", "sum_amount_due_minor": 31500, "count": 1}
	v56 := obj{"vendor.id": "56", "sum_amount_due_minor": 37500, "count": 1}
	overEach(t, func(t *testing.T, tr string) {
		for _, c := range []struct {
			limit     int
			truncated bool
			rows      []obj
		}{{1, true, []obj{v35}}, {3, true, []obj{v35, v46, v49}}, {4, false, []obj{v35, v46, v49, v56}}, {5, false, []obj{v35, v46, v49, v56}}} {
			out := answer(t, srv, tr, aggregate, request(c.limit))
			wantRows(t, out, c.rows...)
			if out["truncated"] != c.truncated {
				t.Errorf("limit %d: truncated = %v, want %v", c.limit, out["truncated"], c.truncated)
			}
			if n := out["lineage"].(obj)["records"]; n != 6.0 {
				t.Errorf("limit %d: lineage covers %v records, want all 6", c.limit, n)
			}
		}
	})
}

// The configured row cap applies without a limit, and a request cannot go over it.
func TestRowCapIsConfigured(t *testing.T) {
	_, st, _ := sandbox(t)
	srv := serve(t, st, ReadLimits{MaxRows: 2})
	overEach(t, func(t *testing.T, tr string) {
		out := answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "group_by": []string{"vendor.id"}, "measures": []obj{countAll}})
		if len(out["rows"].([]any)) != 2 || out["truncated"] != true {
			t.Errorf("aggregate past the cap = %v", out)
		}
		out = answer(t, srv, tr, query, obj{"record": "bill.v1"})
		if len(out["records"].([]any)) != 2 || out["truncated"] != true || out["next_cursor"] == nil {
			t.Errorf("query past the cap = %v", out)
		}
		for _, limit := range []int{3, -1, 0} {
			refuse(t, srv, tr, aggregate, obj{"record": "bill.v1", "measures": []obj{countAll}, "limit": limit}, "limit", "2")
			refuse(t, srv, tr, query, obj{"record": "bill.v1", "limit": limit}, "limit", "2")
		}
	})
}

// When the time limit is reached the request fails, and gives no rows.
func TestTimeLimitFailsTheRequest(t *testing.T) {
	_, st, db := sandbox(t)
	srv := serve(t, st, ReadLimits{Timeout: 200 * time.Millisecond})
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`LOCK TABLE records IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}
	// If the limit did not work, the requests would wait for the lock: let them through after a while, so
	// that the test fails and does not hang.
	release := time.AfterFunc(5*time.Second, func() { _ = tx.Rollback() })
	defer release.Stop()
	overEach(t, func(t *testing.T, tr string) {
		refuse(t, srv, tr, aggregate, obj{"record": "bill.v1", "measures": []obj{countAll}}, "time limit")
		refuse(t, srv, tr, query, obj{"record": "bill.v1"}, "time limit")
	})
}

// Item lines have no account. They are a group of their own, with a null key, and so are lines with no
// class or no location.
func TestLinesWithoutAReferenceAreTheirOwnGroup(t *testing.T) {
	srv, _, _ := sandbox(t)
	overEach(t, func(t *testing.T, tr string) {
		by := func(field string, want ...obj) {
			t.Helper()
			var rows []obj
			for _, w := range want {
				rows = append(rows, obj{field: w["key"], "sum_lines.amount_minor": w["sum"], "count_lines": w["lines"], "count": w["bills"]})
			}
			out := answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "where": []obj{usd, billsOnly}, "group_by": []string{field},
				"measures": []obj{{"sum": "lines.amount_minor"}, {"count": "lines"}, countAll}})
			wantRows(t, out, rows...)
		}
		by("lines.account.id",
			obj{"key": nil, "sum": 60500, "lines": 3, "bills": 2},
			obj{"key": "13", "sum": 37500, "lines": 1, "bills": 1},
			obj{"key": "15", "sum": 117500, "lines": 3, "bills": 3},
			obj{"key": "23", "sum": 13500, "lines": 2, "bills": 2},
			obj{"key": "69", "sum": 31500, "lines": 1, "bills": 1},
			obj{"key": "7", "sum": 22500, "lines": 1, "bills": 1})
		by("lines.class.name",
			obj{"key": nil, "sum": 89500, "lines": 4, "bills": 3},
			obj{"key": "class-1", "sum": 157500, "lines": 4, "bills": 3},
			obj{"key": "class-2", "sum": 36000, "lines": 3, "bills": 3})
		by("lines.location.name",
			obj{"key": nil, "sum": 52000, "lines": 3, "bills": 2},
			obj{"key": "loc-1", "sum": 231000, "lines": 8, "bills": 6})
		// The null group is the first, so a limit does not leave it out.
		out := answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "group_by": []string{"lines.account.id"}, "measures": []obj{{"count": "lines"}}, "limit": 1})
		wantRows(t, out, obj{"lines.account.id": nil, "count_lines": 3})
		// They can be asked for alone.
		none := obj{"field": "lines.account.id", "is_empty": true}
		out = answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "where": []obj{none, usd, billsOnly}, "measures": []obj{{"sum": "lines.amount_minor"}}})
		wantRows(t, out, obj{"sum_lines.amount_minor": 60500})
	})
}

// A record counts once, at its latest version, whichever route delivered it and in whatever order it was
// written. A condition is tested on the latest version only.
func TestARecordCountsOnceAtItsLatestVersion(t *testing.T) {
	srv, st, _ := sandbox(t)
	// DIM-1 was 800.00 owed. A later version has 300.00 of it paid.
	paid := golden(t, "bill.dim-1")
	paid["status"], paid["amount_paid_minor"], paid["amount_due_minor"] = "partially_paid", 30000, 50000
	put(t, st, testRoute, "bill.v1", "v2", paid, 30*time.Minute)
	// An older version written after it changes nothing.
	old := golden(t, "bill.dim-1")
	old["amount_due_minor"] = 99900
	put(t, st, testRoute, "bill.v1", "v0", old, 2*time.Hour)
	// DIM-4 is delivered twice, the second time by another route.
	put(t, st, "quickbooks-bills-copy", "bill.v1", "again", golden(t, "bill.dim-4"), 10*time.Minute)
	// DIM-3 is paid now.
	done := golden(t, "bill.dim-3")
	done["status"], done["amount_paid_minor"], done["amount_due_minor"] = "paid", 70000, 0
	put(t, st, testRoute, "bill.v1", "v2", done, 5*time.Minute)

	overEach(t, func(t *testing.T, tr string) {
		out := answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "where": []obj{owedStatus, usd, billsOnly}, "group_by": []string{"vendor.id"},
			"measures": []obj{sumDue, countAll}})
		wantRows(t, out,
			obj{"vendor.id": "35", "sum_amount_due_minor": 65500, "count": 2},
			obj{"vendor.id": "46", "sum_amount_due_minor": 20500, "count": 1},
			obj{"vendor.id": "49", "sum_amount_due_minor": 31500, "count": 1},
			obj{"vendor.id": "56", "sum_amount_due_minor": 37500, "count": 1})
		lineage := out["lineage"].(obj)
		if want := []any{"quickbooks-bills-copy@" + testRV, testRoute + "@" + testRV}; lineage["records"] != 5.0 || !reflect.DeepEqual(lineage["routes"], want) {
			t.Errorf("lineage = %v, want 5 records from %v", lineage, want)
		}
		// The lines of an old version are not counted either.
		out = answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "measures": []obj{{"count": "lines"}, countAll}})
		wantRows(t, out, obj{"count_lines": 12, "count": 9})

		out = answer(t, srv, tr, query, obj{"record": "bill.v1", "where": []obj{{"field": "source.id", "equals": "145"}}})
		recs := out["records"].([]any)
		if len(recs) != 1 || recs[0].(obj)["record_id"] != "qbo:145@v2" || recs[0].(obj)["body"].(obj)["amount_due_minor"] != 50000.0 {
			t.Errorf("query for bill 145 = %s, want only its latest version", mustJSON(t, recs))
		}
	})
}

// A bill and a credit with the same id in the app are two records.
func TestABillAndACreditWithOneIDAreTwoRecords(t *testing.T) {
	st, _ := ownStore(t)
	credit := golden(t, "vendor_credit.dim-5")
	credit["source"].(obj)["id"] = "145"
	put(t, st, testRoute, "bill.v1", "bill", golden(t, "bill.dim-1"), time.Hour)
	put(t, st, testRoute, "bill.v1", "credit", credit, time.Minute)
	srv := serve(t, st, ReadLimits{})
	out := answer(t, srv, "mcp", aggregate, obj{"record": "bill.v1", "group_by": []string{"type"}, "measures": []obj{countAll}})
	wantRows(t, out, obj{"type": "credit_note", "count": 1}, obj{"type": "invoice", "count": 1})
	out = answer(t, srv, "mcp", query, obj{"record": "bill.v1", "limit": 1})
	out = answer(t, srv, "mcp", query, obj{"record": "bill.v1", "limit": 1, "cursor": out["next_cursor"]})
	if len(out["records"].([]any)) != 1 || out["truncated"] != false {
		t.Errorf("the second page = %v, want the other record", out)
	}
}

// Records past their retention, and records of another schema, are not covered.
func TestTotalsCoverUnexpiredRecordsOfTheSchema(t *testing.T) {
	srv, st, _ := sandbox(t)
	expired := golden(t, "bill.dim-1")
	expired["source"].(obj)["id"] = "901"
	put(t, st, testRoute, "bill.v1", "v1", expired, 25*time.Hour)
	other := golden(t, "bill.dim-1")
	other["source"].(obj)["id"] = "902"
	put(t, st, testRoute, "invoice.v1", "v1", other, time.Hour)
	overEach(t, func(t *testing.T, tr string) {
		out := answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "measures": []obj{countAll}})
		wantRows(t, out, obj{"count": 9})
	})
}

// No records: a count is 0 and a sum is null. With groups there are none.
func TestNothingToCover(t *testing.T) {
	st, _ := ownStore(t)
	srv := serve(t, st, ReadLimits{})
	overEach(t, func(t *testing.T, tr string) {
		out := answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "where": []obj{usd, billsOnly}, "measures": []obj{sumDue, countAll}})
		wantRows(t, out, obj{"sum_amount_due_minor": nil, "count": 0})
		if l := out["lineage"].(obj); !reflect.DeepEqual(l["routes"], []any{}) || l["records"] != 0.0 {
			t.Errorf("lineage = %v", l)
		}
		out = answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "group_by": []string{"status"}, "measures": []obj{countAll}})
		wantRows(t, out)
		out = answer(t, srv, tr, query, obj{"record": "bill.v1"})
		if !reflect.DeepEqual(out["records"], []any{}) || out["truncated"] != false || out["next_cursor"] != nil {
			t.Errorf("query = %v", out)
		}
	})
}

// Every operator, by the bills it finds.
func TestConditions(t *testing.T) {
	srv, _, _ := sandbox(t)
	cases := []struct {
		where []obj
		want  string
	}{
		{[]obj{{"field": "number", "equals": "DIM-1"}}, "145"},
		{[]obj{{"field": "number", "in": []string{"DIM-1", "DIM-5"}}}, "145 154"},
		{[]obj{{"field": "number", "is_empty": true}}, "108 126 150"},
		{[]obj{{"field": "number", "is_empty": false}, billsOnly}, "145 146 149 151 152"},
		{[]obj{{"field": "order_reference", "is_empty": false}}, "149"},
		{[]obj{{"field": "amount_due_minor", "less_than": 20500}}, "146 151 152 154"},
		{[]obj{{"field": "amount_due_minor", "less_than_or_equal": 20500}}, "126 146 151 152 154"},
		{[]obj{{"field": "amount_due_minor", "greater_than": 37500}}, "145 149"},
		{[]obj{{"field": "amount_due_minor", "greater_than_or_equal": 37500}}, "145 149 150"},
		{[]obj{{"field": "amount_due_minor", "equals": 5000}}, "154"},
		{[]obj{{"field": "amount_due_minor", "in": []int{5000, 80000}}}, "145 154"},
		{[]obj{{"field": "due_date", "before": "2026-12-25"}}, "108 126"},
		{[]obj{{"field": "due_date", "after": "2026-12-25"}}, "145 151"},
		{[]obj{{"field": "due_date", "equals": "2027-01-04"}}, "145"},
		{[]obj{{"field": "lines.account.id", "equals": "15"}}, "145 146 149"},
		{[]obj{{"field": "lines.account.id", "is_empty": true}}, "126 149"},
		// One line has to meet both: DIM-1 has account 15 and class-2, but on different lines.
		{[]obj{{"field": "lines.account.id", "equals": "15"}, {"field": "lines.class.name", "equals": "class-2"}}, ""},
		{[]obj{{"field": "lines.account.id", "equals": "15"}, {"field": "lines.class.name", "equals": "class-1"}}, "145 146 149"},
	}
	overEach(t, func(t *testing.T, tr string) {
		for _, c := range cases {
			out := answer(t, srv, tr, query, obj{"record": "bill.v1", "where": c.where})
			var ids []string
			for _, r := range out["records"].([]any) {
				ids = append(ids, sourceID(r.(obj)["body"].(obj)))
			}
			if got := strings.Join(ids, " "); got != c.want {
				t.Errorf("%s: bills %q, want %q", mustJSON(t, c.where), got, c.want)
			}
			if n := out["lineage"].(obj)["records"]; n != float64(len(ids)) {
				t.Errorf("%s: lineage covers %v records, want %d", mustJSON(t, c.where), n, len(ids))
			}
		}
	})
}

// A number in a condition is compared as it was written, also beyond what a float holds.
func TestConditionsOnLargeNumbersAreExact(t *testing.T) {
	st, _ := ownStore(t)
	b := golden(t, "bill.dim-1")
	b["total_minor"] = json.Number("9007199254740993")
	put(t, st, testRoute, "bill.v1", "v1", b, time.Hour)
	srv := serve(t, st, ReadLimits{})
	overEach(t, func(t *testing.T, tr string) {
		for n, want := range map[string]int{"9007199254740993": 1, "9007199254740992": 0} {
			out := answer(t, srv, tr, query, obj{"record": "bill.v1", "where": []obj{{"field": "total_minor", "equals": json.Number(n)}}})
			if got := len(out["records"].([]any)); got != want {
				t.Errorf("total %s: %d records, want %d", n, got, want)
			}
		}
	})
}

// An empty list is empty, and so is empty text.
func TestEmptyListAndTextAreEmpty(t *testing.T) {
	st, _ := ownStore(t)
	b := golden(t, "bill.dim-1")
	b["lines"] = []any{}
	put(t, st, testRoute, "bill.v1", "v1", b, time.Hour)
	b = golden(t, "bill.dim-3")
	b["lines"].([]any)[0].(obj)["description"] = ""
	put(t, st, testRoute, "bill.v1", "v1", b, time.Hour)
	srv := serve(t, st, ReadLimits{})
	overEach(t, func(t *testing.T, tr string) {
		for field, want := range map[string]string{"lines": "145", "lines.description": "149"} {
			out := answer(t, srv, tr, query, obj{"record": "bill.v1", "where": []obj{{"field": field, "is_empty": true}}, "fields": []string{"source.id"}})
			if got := fieldValues(out, "source.id"); got != want {
				t.Errorf("%s is empty on %q, want %q", field, got, want)
			}
		}
	})
}

// Boolean fields, on the captured accounts.
func TestConditionsOnABoolean(t *testing.T) {
	st, _ := ownStore(t)
	for _, a := range []string{"office-expenses", "accounting", "prepaid-expenses-inactive", "repair-maintenance-inactive"} {
		put(t, st, "quickbooks-accounts", "account.v1", "v1", golden(t, "account."+a), time.Hour)
	}
	srv := serve(t, st, ReadLimits{})
	overEach(t, func(t *testing.T, tr string) {
		out := answer(t, srv, tr, aggregate, obj{"record": "account.v1", "where": []obj{{"field": "active", "equals": false}},
			"group_by": []string{"active", "source_type"}, "measures": []obj{countAll}})
		wantRows(t, out, obj{"active": false, "source_type": "Expense", "count": 1}, obj{"active": false, "source_type": "Other Current Asset", "count": 1})
		out = answer(t, srv, tr, query, obj{"record": "account.v1", "fields": []string{"source.id"}, "sort": []obj{{"field": "active"}, {"field": "number"}}, "limit": 3})
		next := answer(t, srv, tr, query, obj{"record": "account.v1", "fields": []string{"source.id"}, "sort": []obj{{"field": "active"}, {"field": "number"}}, "cursor": out["next_cursor"]})
		if got := fieldValues(out, "source.id") + "|" + fieldValues(next, "source.id"); got != "18 3 15|69" {
			t.Errorf("sorted by active, then number, null last = %s", got)
		}
	})
}

func fieldValues(out obj, field string) string {
	var vals []string
	for _, r := range out["records"].([]any) {
		vals = append(vals, fmt.Sprint(r.(obj)["fields"].(obj)[field]))
	}
	return strings.Join(vals, " ")
}

// Pages in any order put every record on one page only, with null last, and get_lineage works on each.
func TestQueryPagesSortsAndProjects(t *testing.T) {
	srv, _, _ := sandbox(t)
	cases := []struct {
		sort []obj
		want string
	}{
		{nil, "108 126 145 146 149 150 151 152 154"},
		{[]obj{{"field": "amount_due_minor"}}, "151 152 154 146 126 108 150 149 145"},
		{[]obj{{"field": "amount_due_minor", "direction": "desc"}}, "145 149 150 108 126 146 154 151 152"},
		{[]obj{{"field": "due_date"}, {"field": "amount_due_minor", "direction": "desc"}}, "108 126 149 150 146 152 151 145 154"},
		{[]obj{{"field": "due_date", "direction": "desc"}}, "145 151 146 149 150 152 108 126 154"},
		{[]obj{{"field": "number", "direction": "asc"}, {"field": "vendor.id", "direction": "desc"}}, "145 146 149 154 152 151 150 108 126"},
	}
	overEach(t, func(t *testing.T, tr string) {
		for _, c := range cases {
			for _, limit := range []int{1, 2, 4, 9} {
				req := obj{"record": "bill.v1", "fields": []string{"source.id", "vendor", "lines", "due_date"}, "limit": limit}
				if c.sort != nil {
					req["sort"] = c.sort
				}
				var got []string
				for page := 0; ; page++ {
					out := answer(t, srv, tr, query, req)
					got = append(got, fieldValues(out, "source.id"))
					if more := out["next_cursor"] != nil; more != (out["truncated"] == true) {
						t.Fatalf("truncated %v with cursor %v", out["truncated"], out["next_cursor"])
					} else if !more || page > 10 {
						break
					}
					req["cursor"] = out["next_cursor"]
				}
				if s := strings.Join(got, " "); s != c.want {
					t.Errorf("sort %s by %d: %s, want %s", mustJSON(t, c.sort), limit, s, c.want)
				}
			}
		}
		out := answer(t, srv, tr, query, obj{"record": "bill.v1", "fields": []string{"source.id", "vendor", "due_date"}, "limit": 1})
		r := out["records"].([]any)[0].(obj)
		want := obj{"source.id": "108", "vendor": obj{"system": "quickbooks-online", "id": "49", "name": "Robertson & Associates"}, "due_date": "2026-11-29"}
		if !reflect.DeepEqual(r["fields"], want) || r["body"] != nil {
			t.Errorf("record = %s, want only the fields %s", mustJSON(t, r), mustJSON(t, want))
		}
		if r["route"] != testRoute || r["route_version"] != testRV || r["contract_version"] != "sha256:abc" || r["ingested_at"] == nil {
			t.Errorf("record does not say where it came from: %s", mustJSON(t, r))
		}
		text, isErr := callRead(t, srv, "get_lineage", string(mustJSON(t, obj{"record_id": r["record_id"]})))
		if isErr || !strings.Contains(text, testRV) {
			t.Errorf("get_lineage on %v = %s", r["record_id"], text)
		}
	})
}

// A cursor belongs to the request it came from.
func TestCursorIsRefusedForAnotherRequest(t *testing.T) {
	srv, _, _ := sandbox(t)
	overEach(t, func(t *testing.T, tr string) {
		cur := answer(t, srv, tr, query, obj{"record": "bill.v1", "limit": 1})["next_cursor"]
		answer(t, srv, tr, query, obj{"record": "bill.v1", "limit": 5, "cursor": cur})
		refuse(t, srv, tr, query, obj{"record": "bill.v1", "cursor": cur, "where": []obj{billsOnly}}, "cursor")
		refuse(t, srv, tr, query, obj{"record": "bill.v1", "cursor": cur, "sort": []obj{{"field": "due_date"}}}, "cursor")
		refuse(t, srv, tr, query, obj{"record": "bill_payment.v1", "cursor": cur}, "cursor")
		refuse(t, srv, tr, query, obj{"record": "bill.v1", "cursor": "not a cursor"}, "cursor")
	})
}

// refusedRequests are wrong in themselves. They are refused before the database is used, which the test
// shows by having none.
var refusedRequests = []struct {
	name, op string
	request  obj
	want     []string
}{
	{"no record", aggregate, obj{"measures": []obj{countAll}}, []string{"record"}},
	{"an unknown record", aggregate, obj{"record": "bill.v9", "measures": []obj{countAll}}, []string{"bill.v9"}},
	{"a record that is a path", query, obj{"record": "../route"}, []string{"../route"}},
	{"an unknown field to group by", aggregate, obj{"record": "bill.v1", "group_by": []string{"vendor.idd"}, "measures": []obj{countAll}}, []string{"vendor.idd"}},
	{"an unknown field to sum", aggregate, obj{"record": "bill.v1", "measures": []obj{{"sum": "owed"}}}, []string{"owed"}},
	{"an unknown field to filter", query, obj{"record": "bill.v1", "where": []obj{{"field": "nope", "equals": "x"}}}, []string{"nope"}},
	{"an unknown field to sort", query, obj{"record": "bill.v1", "sort": []obj{{"field": "nope"}}}, []string{"nope"}},
	{"an unknown field to return", query, obj{"record": "bill.v1", "fields": []string{"nope"}}, []string{"nope"}},
	{"a sum of text", aggregate, obj{"record": "bill.v1", "measures": []obj{{"sum": "vendor.name"}}}, []string{"vendor.name", "number"}},
	{"a sum of a date", aggregate, obj{"record": "bill.v1", "measures": []obj{{"max": "due_date"}}}, []string{"due_date", "number"}},
	{"a sum of an object", aggregate, obj{"record": "bill.v1", "measures": []obj{{"sum": "vendor"}}}, []string{"vendor", "number"}},
	{"SQL in a field to group by", aggregate, obj{"record": "bill.v1", "group_by": []string{"status'); DROP TABLE records; --"}, "measures": []obj{countAll}}, []string{"DROP TABLE"}},
	{"SQL in a field to sum", aggregate, obj{"record": "bill.v1", "measures": []obj{{"sum": "amount_due_minor}' OR '1'='1"}}}, []string{"OR"}},
	{"SQL in a field to filter", query, obj{"record": "bill.v1", "where": []obj{{"field": "status}'::text[] = '", "equals": "x"}}}, []string{"status}'"}},
	{"SQL in a field to sort", query, obj{"record": "bill.v1", "sort": []obj{{"field": "due_date; DELETE FROM records"}}}, []string{"DELETE"}},
	{"SQL in a direction", query, obj{"record": "bill.v1", "sort": []obj{{"field": "due_date", "direction": "desc; DELETE FROM records"}}}, []string{"direction"}},
	{"an object to group by", aggregate, obj{"record": "bill.v1", "group_by": []string{"vendor"}, "measures": []obj{countAll}}, []string{"vendor"}},
	{"a list to group by", aggregate, obj{"record": "bill.v1", "group_by": []string{"lines"}, "measures": []obj{countAll}}, []string{"lines"}},
	{"a field twice", aggregate, obj{"record": "bill.v1", "group_by": []string{"status", "status"}, "measures": []obj{countAll}}, []string{"status", "twice"}},
	{"a measure twice", aggregate, obj{"record": "bill.v1", "measures": []obj{countAll, countAll}}, []string{"count", "twice"}},
	{"no measures", aggregate, obj{"record": "bill.v1"}, []string{"measures"}},
	{"an unknown measure", aggregate, obj{"record": "bill.v1", "measures": []obj{{"median": "total_minor"}}}, []string{"median"}},
	{"a measure with two names", aggregate, obj{"record": "bill.v1", "measures": []obj{{"sum": "total_minor", "count": "*"}}}, []string{"measure"}},
	{"a count of a field", aggregate, obj{"record": "bill.v1", "measures": []obj{{"count": "status"}}}, []string{"status"}},
	{"a document sum by a line field", aggregate, obj{"record": "bill.v1", "where": []obj{usd, billsOnly}, "group_by": []string{"lines.account.id"}, "measures": []obj{sumDue}}, []string{"amount_due_minor", "lines"}},
	{"a document sum with a line condition", aggregate, obj{"record": "bill.v1", "where": []obj{usd, billsOnly, {"field": "lines.account.id", "equals": "15"}}, "measures": []obj{sumDue}}, []string{"amount_due_minor", "lines"}},
	{"a document sum beside a line sum", aggregate, obj{"record": "bill.v1", "where": []obj{usd, billsOnly}, "measures": []obj{{"sum": "lines.amount_minor"}, sumDue}}, []string{"amount_due_minor", "lines"}},
	{"two lists at once", aggregate, obj{"record": "bill_payment.v1", "group_by": []string{"applied_to.bill.id", "credits_applied.credit.id"}, "measures": []obj{countAll}}, []string{"applied_to", "credits_applied"}},
	{"a past time to aggregate", aggregate, obj{"record": "bill.v1", "measures": []obj{countAll}, "as_of": "2026-12-01T00:00:00Z"}, []string{"as_of", "history"}},
	{"a past time to query", query, obj{"record": "bill.v1", "as_of": "2026-12-01T00:00:00Z"}, []string{"as_of", "history"}},
	{"a misspelled part", aggregate, obj{"record": "bill.v1", "group_bye": []string{"status"}, "measures": []obj{countAll}}, []string{"group_bye"}},
	{"a misspelled part of a query", query, obj{"record": "bill.v1", "wher": []obj{}}, []string{"wher"}},
	{"an unknown operator", query, obj{"record": "bill.v1", "where": []obj{{"field": "status", "like": "o%"}}}, []string{"like"}},
	{"two operators", query, obj{"record": "bill.v1", "where": []obj{{"field": "total_minor", "less_than": 5, "greater_than": 1}}}, []string{"total_minor", "one operator"}},
	{"no operator", query, obj{"record": "bill.v1", "where": []obj{{"field": "status"}}}, []string{"status", "one operator"}},
	{"a status that does not exist", query, obj{"record": "bill.v1", "where": []obj{{"field": "status", "in": []string{"open", "unpaid"}}}}, []string{"status", "unpaid"}},
	{"a currency in lower case", query, obj{"record": "bill.v1", "where": []obj{{"field": "currency", "equals": "usd"}}}, []string{"currency", "usd"}},
	{"a day that does not exist", query, obj{"record": "bill.v1", "where": []obj{{"field": "due_date", "before": "2026-02-30"}}}, []string{"due_date", "2026-02-30"}},
	{"before on text", query, obj{"record": "bill.v1", "where": []obj{{"field": "status", "before": "2026-02-03"}}}, []string{"status", "date"}},
	{"less than on a date", query, obj{"record": "bill.v1", "where": []obj{{"field": "due_date", "less_than": 5}}}, []string{"due_date", "number"}},
	{"a number as text", query, obj{"record": "bill.v1", "where": []obj{{"field": "total_minor", "equals": "5"}}}, []string{"total_minor", "number"}},
	{"text as a number", query, obj{"record": "bill.v1", "where": []obj{{"field": "number", "equals": 5}}}, []string{"number", "text"}},
	{"a boolean as text", query, obj{"record": "account.v1", "where": []obj{{"field": "active", "equals": "true"}}}, []string{"active", "true or false"}},
	{"equal to null", query, obj{"record": "bill.v1", "where": []obj{{"field": "due_date", "equals": nil}}}, []string{"due_date", "is_empty"}},
	{"in nothing", query, obj{"record": "bill.v1", "where": []obj{{"field": "status", "in": []string{}}}}, []string{"status", "in"}},
	{"in with a null", query, obj{"record": "bill.v1", "where": []obj{{"field": "number", "in": []any{"A", nil}}}}, []string{"number", "is_empty"}},
	{"is_empty as text", query, obj{"record": "bill.v1", "where": []obj{{"field": "number", "is_empty": "yes"}}}, []string{"is_empty", "true or false"}},
	{"equals on an object", query, obj{"record": "bill.v1", "where": []obj{{"field": "vendor", "equals": "35"}}}, []string{"vendor"}},
	{"a zero byte", query, obj{"record": "bill.v1", "where": []obj{{"field": "number", "equals": "a\x00"}}}, []string{"number"}},
	{"a huge number", query, obj{"record": "bill.v1", "where": []obj{{"field": "total_minor", "equals": json.RawMessage("1e999999")}}}, []string{"total_minor", "number"}},
	{"sort by a line field", query, obj{"record": "bill.v1", "sort": []obj{{"field": "lines.amount_minor"}}}, []string{"lines.amount_minor"}},
	{"sort by an object", query, obj{"record": "bill.v1", "sort": []obj{{"field": "vendor"}}}, []string{"vendor"}},
	{"a line field to return", query, obj{"record": "bill.v1", "fields": []string{"lines.amount_minor"}}, []string{"lines.amount_minor", "lines"}},
}

func TestWrongRequestsAreRefusedBeforeTheDatabase(t *testing.T) {
	srv := serve(t, nil, ReadLimits{})
	overEach(t, func(t *testing.T, tr string) {
		for _, c := range refusedRequests {
			t.Run(c.name, func(t *testing.T) { refuse(t, srv, tr, c.op, c.request, c.want...) })
		}
		// A right request gets as far as the missing database.
		refuse(t, srv, tr, aggregate, obj{"record": "bill.v1", "measures": []obj{countAll}}, "instance database")
		refuse(t, srv, tr, query, obj{"record": "bill.v1", "as_of": nil}, "instance database")
	})
}

// Counting a list, or adding up a field of its entries, leaves out no record: one with an empty list
// counts as a record, with 0 entries. Of the four captured bill payments only one used a credit.
func TestRecordsWithAnEmptyListStillCount(t *testing.T) {
	st, _ := ownStore(t)
	payments := 0
	files, err := filepath.Glob("../../templates/quickbooks-online/testdata/bill_payment*.golden.json")
	if err != nil {
		t.Fatal(err)
	}
	vendors, credits := map[string]int{}, map[string]int{}
	for _, f := range files {
		b := golden(t, strings.TrimSuffix(filepath.Base(f), ".golden.json"))
		put(t, st, testRoute, "bill_payment.v1", "v1", b, time.Hour)
		payments++
		v := b["vendor"].(obj)["id"].(string)
		vendors[v]++
		credits[v] += len(b["credits_applied"].([]any))
	}
	noLines := golden(t, "bill.dim-1")
	noLines["lines"] = []any{}
	put(t, st, testRoute, "bill.v1", "v1", noLines, time.Hour)
	srv := serve(t, st, ReadLimits{})
	overEach(t, func(t *testing.T, tr string) {
		countCredits := obj{"count": "credits_applied"}
		total := 0
		var byVendor []obj
		for _, v := range slices.Sorted(maps.Keys(vendors)) {
			total += credits[v]
			byVendor = append(byVendor, obj{"vendor.id": v, "count": vendors[v], "count_credits_applied": credits[v]})
		}
		if total == 0 || total >= payments || len(vendors) < 2 {
			t.Fatalf("%d credits on %d payments of %d vendors do not show the difference", total, payments, len(vendors))
		}
		out := answer(t, srv, tr, aggregate, obj{"record": "bill_payment.v1", "measures": []obj{countAll, countCredits}})
		wantRows(t, out, obj{"count": payments, "count_credits_applied": total})
		out = answer(t, srv, tr, aggregate, obj{"record": "bill_payment.v1", "group_by": []string{"vendor.id"}, "measures": []obj{countAll, countCredits}})
		wantRows(t, out, byVendor...)

		// Grouped by a field of its lines, a bill with none is under the null key, with nothing to add.
		out = answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "where": []obj{usd, billsOnly}, "group_by": []string{"lines.account.id"},
			"measures": []obj{countAll, {"count": "lines"}, {"sum": "lines.amount_minor"}}})
		wantRows(t, out, obj{"lines.account.id": nil, "count": 1, "count_lines": 0, "sum_lines.amount_minor": nil})

		// A condition on a line asks for a line, so a bill with none does not meet it.
		out = answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "where": []obj{{"field": "lines.account.id", "is_empty": true}}, "measures": []obj{countAll}})
		wantRows(t, out, obj{"count": 0})
	})
}

// The limits of an instance that sets none, as docs/management-api.md gives them.
func TestDefaultReadLimits(t *testing.T) {
	if got, want := NewService(nil).readLimits(), (ReadLimits{MaxRows: 500, Timeout: 5 * time.Second}); got != want {
		t.Errorf("limits = %+v, want %+v", got, want)
	}
}

// With a database that cannot be used, a caller without the role is still told about the role.
func TestTheRoleIsCheckedBeforeTheDatabaseIsUsed(t *testing.T) {
	st, _ := ownStore(t)
	st.Close()
	srv := httptest.NewServer(Handler(NewService(st), static(testToken, nil)))
	defer srv.Close()
	overEach(t, func(t *testing.T, tr string) {
		refuse(t, srv, tr, aggregate, obj{"record": "bill.v1", "measures": []obj{countAll}}, "read denied", RecordsReadRole)
		refuse(t, srv, tr, query, obj{"record": "bill.v1"}, "read denied", RecordsReadRole)
	})
}

// Without records:read both operations are refused, by the policy and not by the missing database. Another
// role does not help.
func TestRecordQueriesNeedTheRole(t *testing.T) {
	for _, roles := range [][]string{nil, {FunctionsReadRole, ReportRole, "admin"}} {
		srv := httptest.NewServer(Handler(NewService(nil).WithRoles(roles), static(testToken, nil)))
		overEach(t, func(t *testing.T, tr string) {
			refuse(t, srv, tr, aggregate, obj{"record": "bill.v1", "measures": []obj{countAll}}, "read denied", RecordsReadRole)
			refuse(t, srv, tr, query, obj{"record": "bill.v1"}, "read denied", RecordsReadRole)
			refuse(t, srv, tr, query, obj{"record": "no such record"}, "read denied")
		})
		for _, path := range []string{"/v1/records/aggregate", "/v1/records/query"} {
			if code, _ := do(t, srv, "POST", path, "Bearer "+testToken, `{"record":"bill.v1","measures":[{"count":"*"}]}`); path == "/v1/records/aggregate" && code != 403 {
				t.Errorf("%s without the role: status %d, want 403", path, code)
			}
			if code, _ := do(t, srv, "POST", path, "", `{}`); code != 401 {
				t.Errorf("%s without the credential: status %d, want 401", path, code)
			}
		}
		srv.Close()
	}
}

// The REST status says what kind of refusal it is.
func TestRecordQueryStatuses(t *testing.T) {
	_, st, _ := sandbox(t)
	bad := golden(t, "bill.dim-1")
	bad["source"].(obj)["id"], bad["total_minor"] = "903", "a lot"
	put(t, st, testRoute, "bill.v1", "v1", bad, time.Hour)
	auth := "Bearer " + testToken
	status := func(srv *httptest.Server, body string) int {
		code, _ := do(t, srv, "POST", "/v1/records/aggregate", auth, body)
		return code
	}
	srv := serve(t, st, ReadLimits{})
	for body, want := range map[string]int{
		`{"record":"bill.v1","measures":[{"count":"*"}]}`: 200,
		`{"record":"bill.v1"}`:                            422,
		`[]`:                                              422,
		`{"record":"bill.v1","measures":[{"sum":"total_minor"}],"group_by":["type","currency"]}`: 409,
	} {
		if got := status(srv, body); got != want {
			t.Errorf("%s: status %d, want %d", body, got, want)
		}
	}
	if got := status(serve(t, nil, ReadLimits{}), `{"record":"bill.v1","measures":[{"count":"*"}]}`); got != 503 {
		t.Errorf("no database: status %d, want 503", got)
	}
	if got := status(serve(t, st, ReadLimits{Timeout: time.Nanosecond}), `{"record":"bill.v1","measures":[{"count":"*"}]}`); got != 504 {
		t.Errorf("time limit: status %d, want 504", got)
	}
}

// A kept record that does not fit its contract fails the request that needs it. It is not left out.
func TestRecordsThatDoNotFitAreNotLeftOut(t *testing.T) {
	_, st, _ := sandbox(t)
	bad := golden(t, "bill.dim-1")
	bad["source"].(obj)["id"], bad["amount_due_minor"], bad["lines"] = "903", "80000", "none"
	put(t, st, testRoute, "bill.v1", "v1", bad, time.Hour)
	srv := serve(t, st, ReadLimits{})
	overEach(t, func(t *testing.T, tr string) {
		refuse(t, srv, tr, aggregate, obj{"record": "bill.v1", "where": []obj{usd, billsOnly}, "measures": []obj{sumDue}}, "bill.v1", "does not fit")
		refuse(t, srv, tr, aggregate, obj{"record": "bill.v1", "measures": []obj{{"count": "lines"}}}, "bill.v1", "does not fit")
		refuse(t, srv, tr, query, obj{"record": "bill.v1", "sort": []obj{{"field": "amount_due_minor"}}}, "bill.v1", "does not fit")
		// A request that does not need the bad field is answered.
		answer(t, srv, tr, aggregate, obj{"record": "bill.v1", "measures": []obj{countAll}})
	})
	nameless := golden(t, "bill.dim-1")
	delete(nameless, "source")
	put(t, st, testRoute, "bill.v1", "nameless", nameless, time.Hour)
	overEach(t, func(t *testing.T, tr string) {
		refuse(t, srv, tr, aggregate, obj{"record": "bill.v1", "measures": []obj{countAll}}, "bill.v1", "source")
		refuse(t, srv, tr, query, obj{"record": "bill.v1"}, "bill.v1", "source")
	})
}

// Totals are exact beyond what a float holds.
func TestSumsAreExact(t *testing.T) {
	st, _ := ownStore(t)
	for i, due := range []json.Number{"9007199254740993", "9007199254740993", "1"} {
		b := golden(t, "bill.dim-1")
		b["source"].(obj)["id"], b["amount_due_minor"] = fmt.Sprint(i), due
		put(t, st, testRoute, "bill.v1", "v1", b, time.Hour)
	}
	srv := serve(t, st, ReadLimits{})
	text, _ := callRead(t, srv, aggregate, string(mustJSON(t, obj{"record": "bill.v1", "where": []obj{usd, billsOnly},
		"measures": []obj{sumDue, {"avg": "amount_due_minor"}}})))
	for _, want := range []string{`"sum_amount_due_minor":18014398509481987`, `"avg_amount_due_minor":6004799503160662.333333`} {
		if !strings.Contains(text, want) {
			t.Errorf("answer %s does not contain %s", text, want)
		}
	}
}

// The official MCP client calls both operations and gets the documented answers.
func TestOfficialSDKClientAggregatesAndQueries(t *testing.T) {
	srv, _, _ := sandbox(t)
	session, err := connectSDK(t, srv.URL+"/mcp", testToken)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	run := func(op string, args obj) (obj, bool) {
		res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: op, Arguments: args})
		if err != nil {
			t.Fatalf("%s: %v", op, err)
		}
		var out obj
		if err := json.Unmarshal([]byte(res.Content[0].(*mcp.TextContent).Text), &out); err != nil {
			t.Fatal(err)
		}
		return out, res.IsError
	}
	out, isErr := run(aggregate, obj{"record": "bill.v1", "where": []obj{owedStatus}, "group_by": []string{"type", "currency"}, "measures": []obj{sumDue}})
	if isErr {
		t.Fatalf("aggregate_records: %v", out)
	}
	wantRows(t, out, obj{"type": "credit_note", "currency": "USD", "sum_amount_due_minor": 5000},
		obj{"type": "invoice", "currency": "USD", "sum_amount_due_minor": 255000})
	if out, isErr = run(aggregate, obj{"record": "bill.v1", "measures": []obj{sumDue}}); !isErr {
		t.Errorf("a sum over currencies and types was answered: %v", out)
	}
	if out, isErr = run(query, obj{"record": "bill.v1", "where": []obj{{"field": "vendor.id", "equals": "35"}, billsOnly}}); isErr || len(out["records"].([]any)) != 3 {
		t.Errorf("query_records = %v (isError %v), want 3 bills", out, isErr)
	}
}
