package management

import (
	"encoding/json"
	"fmt"
	"math/big"
	"math/rand"
	"net/http/httptest"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

// The property: aggregate_records gives what a caller gets by fetching every record with query_records,
// page by page, and filtering, grouping and adding them up itself. The records are generated bill.v1
// records, some of them updated or delivered twice.

func pick[T any](r *rand.Rand, from ...T) T { return from[r.Intn(len(from))] }

func ref(id any) any {
	if id == nil {
		return nil
	}
	return obj{"system": "quickbooks-online", "id": id, "name": fmt.Sprint("name ", id)}
}

func generatedBill(r *rand.Rand, id int) obj {
	lines := []any{}
	subtotal := 0
	for i := r.Intn(4); i > 0; i-- {
		amount := r.Intn(100000)
		subtotal += amount
		lines = append(lines, obj{
			"description": pick[any](r, nil, "", "text"), "amount_minor": amount,
			"quantity": pick[any](r, nil, 1, 2.5, 0.125), "unit_amount_minor": pick[any](r, nil, 100, 0),
			"account": ref(pick[any](r, nil, "15", "7", "69")), "class": ref(pick[any](r, nil, "c1", "c2")),
			"location": ref(pick[any](r, nil, "1")), "item": nil,
		})
	}
	due := r.Intn(subtotal + 1)
	return obj{
		"source": obj{"system": "quickbooks-online", "id": fmt.Sprint(id)}, "type": pick(r, "invoice", "invoice", "credit_note"),
		"number": pick[any](r, nil, fmt.Sprint("N-", id)), "status": pick(r, "open", "partially_paid", "paid"),
		"issue_date": "2026-12-01", "due_date": pick[any](r, nil, "2026-11-30", "2026-12-25", "2027-01-04"),
		"currency": pick(r, "USD", "EUR"), "vendor": obj{"system": "quickbooks-online", "id": pick(r, "35", "56", "49"), "name": "v"},
		"lines": lines, "subtotal_minor": subtotal, "tax_minor": 0, "total_minor": subtotal,
		"amount_paid_minor": subtotal - due, "amount_due_minor": due,
	}
}

// valueAt is the caller's own reading of a field: nil when any part of the path is missing or null.
func valueAt(v any, path string) any {
	for _, p := range strings.Split(path, ".") {
		m, ok := v.(obj)
		if !ok {
			return nil
		}
		v = m[p]
	}
	return v
}

func rat(v any) *big.Rat {
	x, ok := new(big.Rat).SetString(fmt.Sprint(v))
	if !ok {
		panic(fmt.Sprintf("not a number: %v", v))
	}
	return x
}

func holds(entry any, cond obj) bool {
	field := strings.TrimPrefix(cond["field"].(string), "lines.")
	v := valueAt(entry, field)
	if want, ok := cond["is_empty"]; ok {
		return (v == nil || v == "") == want.(bool)
	}
	if v == nil {
		return false
	}
	if want, ok := cond["equals"]; ok {
		return fmt.Sprint(v) == fmt.Sprint(want)
	}
	if want, ok := cond["in"]; ok {
		for _, w := range want.([]string) {
			if v == w {
				return true
			}
		}
		return false
	}
	if want, ok := cond["before"]; ok {
		return v.(string) < want.(string)
	}
	if want, ok := cond["after"]; ok {
		return v.(string) > want.(string)
	}
	if want, ok := cond["less_than"]; ok {
		return rat(v).Cmp(rat(want)) < 0
	}
	if want, ok := cond["greater_than_or_equal"]; ok {
		return rat(v).Cmp(rat(want)) >= 0
	}
	panic(fmt.Sprintf("operator not known to the test: %v", cond))
}

// computed groups and measures the records in memory. byLine says that the request works over lines.
func computed(records []any, where []obj, groupBy []string, measures []obj, byLine bool) []string {
	type group struct {
		key     obj
		values  map[string][]*big.Rat
		records map[int]bool
		lines   int
	}
	groups := map[string]*group{}
	if len(groupBy) == 0 {
		groups[""] = &group{key: obj{}, values: map[string][]*big.Rat{}, records: map[int]bool{}}
	}
	for n, rec := range records {
		entries := []any{nil}
		if byLine {
			entries = rec.(obj)["lines"].([]any)
			// A record with no lines still counts as a record, unless a condition asks for a line.
			if len(entries) == 0 && !slices.ContainsFunc(where, func(c obj) bool { return strings.HasPrefix(c["field"].(string), "lines.") }) {
				entries = []any{nil}
			}
		}
	entry:
		for _, line := range entries {
			on := func(field string) any {
				if strings.HasPrefix(field, "lines.") {
					return line
				}
				return rec
			}
			for _, c := range where {
				if !holds(on(c["field"].(string)), c) {
					continue entry
				}
			}
			key := obj{}
			for _, g := range groupBy {
				key[g] = valueAt(on(g), strings.TrimPrefix(g, "lines."))
			}
			id := ""
			if len(groupBy) > 0 {
				b, _ := json.Marshal(key)
				id = string(b)
			}
			g := groups[id]
			if g == nil {
				g = &group{key: key, values: map[string][]*big.Rat{}, records: map[int]bool{}}
				groups[id] = g
			}
			g.records[n] = true
			if line != nil {
				g.lines++
			}
			for _, m := range measures {
				for op, f := range m {
					if op == "count" {
						continue
					}
					if v := valueAt(on(f.(string)), strings.TrimPrefix(f.(string), "lines.")); v != nil {
						g.values[op+"_"+f.(string)] = append(g.values[op+"_"+f.(string)], rat(v))
					}
				}
			}
		}
	}
	var out []string
	for _, g := range groups {
		row := g.key
		for _, m := range measures {
			for op, f := range m {
				switch {
				case op == "count" && f == "*":
					row["count"] = fmt.Sprint(len(g.records))
				case op == "count":
					row["count_lines"] = fmt.Sprint(g.lines)
				default:
					row[op+"_"+f.(string)] = measured(op, g.values[op+"_"+f.(string)])
				}
			}
		}
		b, _ := json.Marshal(row)
		out = append(out, string(b))
	}
	sort.Strings(out)
	return out
}

func measured(op string, values []*big.Rat) any {
	if len(values) == 0 {
		return nil
	}
	x := new(big.Rat).Set(values[0])
	for _, v := range values[1:] {
		switch {
		case op == "sum" || op == "avg":
			x.Add(x, v)
		case op == "min" && v.Cmp(x) < 0, op == "max" && v.Cmp(x) > 0:
			x.Set(v)
		}
	}
	if op == "avg" {
		x.Quo(x, big.NewRat(int64(len(values)), 1))
	}
	return x.FloatString(6)
}

// answered renders the operation's rows the way computed does.
func answered(t *testing.T, out obj, measures []obj) []string {
	t.Helper()
	rows := []string{}
	for _, r := range out["rows"].([]any) {
		row := r.(obj)
		for _, m := range measures {
			for op, f := range m {
				name := op + "_" + f.(string)
				if op == "count" {
					name = strings.TrimSuffix(name, "_*")
					row[name] = rat(row[name]).FloatString(0)
				} else if row[name] != nil {
					row[name] = rat(row[name]).FloatString(6)
				}
			}
		}
		rows = append(rows, string(mustJSON(t, row)))
	}
	sort.Strings(rows)
	return rows
}

// everyRecord fetches all the records in pages.
func everyRecord(t *testing.T, srv *httptest.Server, tr string, where []obj, limit int) []any {
	t.Helper()
	var all []any
	req := obj{"record": "bill.v1", "where": where, "limit": limit}
	for {
		out := answer(t, srv, tr, query, req)
		for _, r := range out["records"].([]any) {
			all = append(all, r.(obj)["body"])
		}
		if out["next_cursor"] == nil {
			return all
		}
		req["cursor"] = out["next_cursor"]
	}
}

func TestAggregateEqualsAddingUpTheQueriedRecords(t *testing.T) {
	const seeds, requests = 6, 40
	for seed := int64(1); seed <= seeds; seed++ {
		r := rand.New(rand.NewSource(seed))
		st, _ := ownStore(t)
		records := 20 + r.Intn(30)
		for id := 0; id < records; id++ {
			last := generatedBill(r, id)
			for v := r.Intn(3); v > 0; v-- { // older versions
				old := generatedBill(r, id)
				old["type"] = last["type"]
				put(t, st, testRoute, "bill.v1", fmt.Sprint("old", v), old, time.Duration(v+1)*time.Hour)
			}
			put(t, st, testRoute, "bill.v1", "last", last, time.Hour)
			if r.Intn(4) == 0 {
				put(t, st, "copy", "bill.v1", "again", last, time.Minute)
			}
		}
		srv := serve(t, st, ReadLimits{})
		all := everyRecord(t, srv, pick(r, transports...), nil, 1+r.Intn(9))
		if len(all) != records {
			t.Fatalf("seed %d: the pages have %d records, want %d", seed, len(all), records)
		}

		for i := 0; i < requests; i++ {
			byLine := r.Intn(2) == 0
			where := []obj{}
			for _, c := range []obj{
				{"field": "status", "in": []string{"open", "partially_paid"}}, {"field": "vendor.id", "equals": "35"},
				{"field": "due_date", "before": "2026-12-26"}, {"field": "due_date", "after": "2026-11-30"},
				{"field": "due_date", "is_empty": true}, {"field": "number", "is_empty": false},
				{"field": "amount_due_minor", "less_than": 60000}, {"field": "total_minor", "greater_than_or_equal": 50000},
			} {
				if r.Intn(6) == 0 {
					where = append(where, c)
				}
			}
			groupBy := []string{"type", "currency"}
			for _, g := range []string{"vendor.id", "status", "due_date"} {
				if r.Intn(4) == 0 {
					groupBy = append(groupBy, g)
				}
			}
			measures := []obj{{"count": "*"}}
			numbers := []string{"amount_due_minor", "total_minor", "amount_paid_minor"}
			if byLine {
				numbers = []string{"lines.amount_minor", "lines.quantity", "lines.unit_amount_minor"}
				measures = append(measures, obj{"count": "lines"})
				for _, c := range []obj{{"field": "lines.account.id", "equals": "15"}, {"field": "lines.class.id", "is_empty": true},
					{"field": "lines.description", "is_empty": true}, {"field": "lines.amount_minor", "less_than": 50000}} {
					if r.Intn(4) == 0 {
						where = append(where, c)
					}
				}
				for _, g := range []string{"lines.account.id", "lines.class.id", "lines.location.id"} {
					if r.Intn(3) == 0 {
						groupBy = append(groupBy, g)
					}
				}
			}
			for _, op := range []string{"sum", "min", "max", "avg"} {
				if r.Intn(2) == 0 {
					measures = append(measures, obj{op: pick(r, numbers...)})
				}
			}
			if r.Intn(4) == 0 { // one figure
				groupBy = nil
				where = append(where, obj{"field": "type", "equals": "invoice"}, obj{"field": "currency", "equals": "USD"})
			}
			tr := pick(r, transports...)
			req := obj{"record": "bill.v1", "where": where, "measures": measures}
			if groupBy != nil {
				req["group_by"] = groupBy
			}
			out := answer(t, srv, tr, aggregate, req)
			if out["truncated"] != false {
				t.Fatalf("seed %d: %s was cut", seed, mustJSON(t, req))
			}
			got, want := answered(t, out, measures), computed(all, where, groupBy, measures, byLine)
			if strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Fatalf("seed %d, %s over %s\ngot\n%s\nwant\n%s", seed, mustJSON(t, req), tr, strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
			// The records under the figures are the ones the same conditions find.
			under := everyRecord(t, srv, tr, where, 1+r.Intn(20))
			if n := out["lineage"].(obj)["records"].(float64); int(n) != len(under) {
				t.Fatalf("seed %d, %s: lineage covers %v records, the query finds %d", seed, mustJSON(t, req), n, len(under))
			}
		}
	}
}
