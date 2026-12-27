package management

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/schemas"
	"gopkg.in/yaml.v3"
)

// A kept bill that is missing a field its contract requires fails every request that reads bills. Before,
// a bill with no status was left out of what is owed, and one with no amount added nothing.
func TestARecordMissingARequiredFieldFailsTheRequest(t *testing.T) {
	for name, c := range map[string]struct {
		field  string
		damage func(b obj)
	}{
		"no amount":        {"amount_due_minor", func(b obj) { delete(b, "amount_due_minor") }},
		"no status":        {"status", func(b obj) { delete(b, "status") }},
		"null status":      {"status", func(b obj) { b["status"] = nil }},
		"no vendor id":     {"vendor.id", func(b obj) { delete(b["vendor"].(obj), "id") }},
		"no line amount":   {"lines.amount_minor", func(b obj) { delete(b["lines"].([]any)[1].(obj), "amount_minor") }},
		"no number at all": {"number", func(b obj) { delete(b, "number") }},
	} {
		t.Run(name, func(t *testing.T) {
			srv, st, _ := sandbox(t)
			owed := obj{"record": "bill.v1", "where": []obj{owedStatus, usd, billsOnly}, "measures": []obj{sumDue}}
			requests := map[string][]obj{
				aggregate: {owed, {"record": "bill.v1", "measures": []obj{countAll}},
					{"record": "bill.v1", "group_by": []string{"status"}, "measures": []obj{countAll}}},
				query: {{"record": "bill.v1", "where": []obj{owedStatus}}, {"record": "bill.v1", "fields": []string{"source.id"}}},
			}
			bad := golden(t, "bill.dim-1")
			bad["source"].(obj)["id"] = "903"
			c.damage(bad)
			put(t, st, testRoute, "bill.v1", "v1", bad, time.Hour)
			overEach(t, func(t *testing.T, tr string) {
				for op, rs := range requests {
					for _, r := range rs {
						refuse(t, srv, tr, op, r, "bill.v1", "does not fit its contract", "qbo:903@v1", testRoute, `"`+c.field+`"`)
					}
				}
				// Records of another name are not affected.
				answer(t, srv, tr, aggregate, obj{"record": "vendor.v1", "measures": []obj{countAll}})
			})
			if code, body := do(t, srv, "POST", "/v1/records/aggregate", "Bearer "+testToken, string(mustJSON(t, owed))); code != 409 {
				t.Errorf("status %d (%s), want 409", code, body)
			}
			// A newer, whole version of the record takes its place, and the bill counts again: 2550.00 + 800.00.
			whole := golden(t, "bill.dim-1")
			whole["source"].(obj)["id"] = "903"
			put(t, st, testRoute, "bill.v1", "v2", whole, time.Minute)
			overEach(t, func(t *testing.T, tr string) {
				wantRows(t, answer(t, srv, tr, aggregate, owed), obj{"sum_amount_due_minor": 335000})
			})
		})
	}
}

// billRoute is a route document that keeps bills as it must. change edits it first.
func billRoute(t *testing.T, name string, change func(route obj)) []byte {
	t.Helper()
	raw, _ := schemas.CanonicalSchema("bill.v1")
	var schema obj
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	route := obj{
		"from": "events", "auth": "none", "error_path": obj{"target": "errors"},
		"records":   obj{"retention_days": 30},
		"contracts": []obj{{"id": "bill.v1", "version": "1.0.0", "strict": true, "schema": schema}},
		"steps":     []obj{{"contract": obj{"id": "bill.v1"}}},
	}
	if change != nil {
		change(route)
	}
	doc, err := yaml.Marshal(obj{"version": 1,
		"sources": obj{"events": obj{"type": "file", "path": "./events.jsonl"}},
		"sinks":   obj{"errors": obj{"type": "file", "path": "./errors.jsonl"}},
		"routes":  obj{name: route}})
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

// The API and a file refuse the same unchecked records, in the same words.
func TestUncheckedCanonicalRecordsAreRefusedAtTheWrite(t *testing.T) {
	svc, st := liveService(t)
	const name = "mg-kept-bills"
	t.Cleanup(func() { cleanupRoute(t, st, name) })
	for _, c := range []struct {
		want   string
		change func(route obj)
	}{
		{"strict: true", func(r obj) { delete(r["contracts"].([]obj)[0], "strict") }},
		{"no contract step", func(r obj) { r["steps"] = []obj{{"filter": obj{"expr": "true"}}} }},
		{"(translate)", func(r obj) { r["steps"] = append(r["steps"].([]obj), obj{"translate": obj{"expr": "body"}}) }},
		{"not the one dim ships", func(r obj) { r["contracts"].([]obj)[0]["schema"] = obj{"type": "object"} }},
		{"retention_days", func(r obj) { r["records"] = obj{"retention_days": 200000} }},
	} {
		doc := billRoute(t, name, c.change)
		_, _, err := svc.PutRoute(context.Background(), name, doc)
		if !IsValidation(err) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("err = %v, want a refusal with %q", err, c.want)
			continue
		}
		if file := fileVerdict(t, string(doc)); file == nil || file.Error() != err.Error() {
			t.Errorf("the file path says %v, the API %v", file, err)
		}
	}
	if _, err := st.GetRoute(context.Background(), name); err == nil {
		t.Error("a refused route was stored")
	}
	if _, _, err := svc.PutRoute(context.Background(), name, billRoute(t, name, nil)); err != nil {
		t.Errorf("a route that checks its records was refused: %v", err)
	}
}

// A lineage setting that this instance cannot honour is refused at the write, not dropped.
func TestLineageSettingsTheInstanceCannotHonourAreRefused(t *testing.T) {
	off, st := liveService(t)
	on := off.WithLineagePolicies([]string{"pci"})
	const name = "mg-lineage"
	t.Cleanup(func() { cleanupRoute(t, st, name) })
	for _, c := range []struct {
		key, value string
		off, on    string // what each instance's refusal names; "" when it accepts
	}{
		{"retention_policy", "pci", "DIM_LINEAGE_PATH", ""},
		{"retention_policy", "default", "DIM_LINEAGE_PATH", ""},
		{"retention_policy", "pcii", "DIM_LINEAGE_PATH", "DIM_LINEAGE_RETENTION_POLICIES"},
		{"retention_policy_expr", `"pci"`, "DIM_LINEAGE_PATH", ""},
		{"subject_id_expr", "body.vendor.id", "DIM_LINEAGE_PATH", ""},
		{"subject_id_expr", "body.(", name, name},
	} {
		doc := billRoute(t, name, func(r obj) { r[c.key] = c.value })
		for svc, want := range map[*Service]string{off: c.off, on: c.on} {
			_, _, err := svc.PutRoute(context.Background(), name, doc)
			if want == "" {
				if err != nil {
					t.Errorf("%s: %s refused: %v", c.key, c.value, err)
				}
			} else if !IsValidation(err) || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), c.key) {
				t.Errorf("%s: %s: err = %v, want a refusal that names %s and the key", c.key, c.value, err, want)
			}
		}
	}
	if _, _, err := off.PutRoute(context.Background(), name, billRoute(t, name, nil)); err != nil {
		t.Errorf("a route with no lineage settings was refused: %v", err)
	}
}

// A write that changes only what is kept, or how it is checked, is a new version. Before, it was answered
// 200 and dropped.
func TestAChangeToWhatIsKeptIsStored(t *testing.T) {
	svc, st := liveService(t)
	svc = svc.WithLineagePolicies([]string{"pci"})
	const name = "mg-kept-change"
	t.Cleanup(func() { cleanupRoute(t, st, name) })
	for i, c := range []struct {
		change func(r obj)
		holds  func(s config.RouteSpec) bool
	}{
		{nil, func(s config.RouteSpec) bool { return s.Contracts[0].Strict }},
		{func(r obj) { r["retention_policy"] = "pci" }, func(s config.RouteSpec) bool { return s.RetentionPolicy == "pci" }},
		{func(r obj) { r["retention_policy_expr"] = `"pci"` }, func(s config.RouteSpec) bool { return s.RetentionPolicyExpr != "" && s.RetentionPolicy == "" }},
		{func(r obj) { r["subject_id_expr"] = "body.vendor.id" }, func(s config.RouteSpec) bool { return s.SubjectIDExpr != "" }},
		{func(r obj) { r["records"] = obj{"retention_days": 31} }, func(s config.RouteSpec) bool { return s.Records.RetentionDays == 31 }},
		{func(r obj) { r["contracts"].([]obj)[0]["version"] = "1.0.1" }, func(s config.RouteSpec) bool { return s.Contracts[0].Version == "1.0.1" }},
		// Only the contract differs from the route before it.
		{func(r obj) { r["contracts"].([]obj)[0]["version"] = "1.0.2" }, func(s config.RouteSpec) bool { return s.Contracts[0].Version == "1.0.2" }},
		{func(r obj) { delete(r, "records") }, func(s config.RouteSpec) bool { return s.Records == nil }},
	} {
		rec, _, err := svc.PutRoute(context.Background(), name, billRoute(t, name, c.change))
		if err != nil {
			t.Fatalf("change %d: %v", i, err)
		}
		if rec.Version != i+1 || !c.holds(rec.Definition) {
			t.Errorf("change %d is not stored: version %d, %+v", i, rec.Version, rec.Definition.Records)
		}
	}
}
