package recordquery

import (
	"encoding/json"
	"testing"

	"github.com/naren-chakraview/dim/schemas"
)

func TestMissingNamesTheRequiredField(t *testing.T) {
	req, err := RequiredFields("bill.v1")
	if err != nil {
		t.Fatal(err)
	}
	bill := func() map[string]any {
		var b map[string]any
		_ = json.Unmarshal([]byte(`{"source":{"system":"s","id":"1"},"type":"invoice","number":null,"status":"open",
			"issue_date":"2026-12-01","currency":"USD","vendor":{"system":"s","id":"9","name":"V"},
			"lines":[{"description":null,"quantity":null,"unit_amount_minor":null,"amount_minor":5,"account":null}],
			"subtotal_minor":5,"tax_minor":0,"total_minor":5,"amount_paid_minor":0,"amount_due_minor":5}`), &b)
		return b
	}
	line := func(b map[string]any) map[string]any { return b["lines"].([]any)[0].(map[string]any) }
	for name, c := range map[string]struct {
		change func(b map[string]any)
		want   string
	}{
		"whole":                          {func(map[string]any) {}, ""},
		"an optional field left out":     {func(b map[string]any) { delete(b, "due_date") }, ""},
		"no lines":                       {func(b map[string]any) { b["lines"] = []any{} }, ""},
		"no amount":                      {func(b map[string]any) { delete(b, "amount_due_minor") }, "amount_due_minor"},
		"no status":                      {func(b map[string]any) { delete(b, "status") }, "status"},
		"null where null is not allowed": {func(b map[string]any) { b["status"] = nil }, "status"},
		"no number, which may be null":   {func(b map[string]any) { delete(b, "number") }, "number"},
		"inside an object":               {func(b map[string]any) { delete(b["vendor"].(map[string]any), "id") }, "vendor.id"},
		"inside a line":                  {func(b map[string]any) { delete(line(b), "amount_minor") }, "lines.amount_minor"},
		"inside an object of a line":     {func(b map[string]any) { line(b)["account"] = map[string]any{"system": "s", "name": nil} }, "lines.account.id"},
	} {
		b := bill()
		c.change(b)
		if got := req.Missing(b); got != c.want {
			t.Errorf("%s: missing %q, want %q", name, got, c.want)
		}
	}
	for id := range schemas.CanonicalIDs() {
		if _, err := RequiredFields(id); err != nil {
			t.Errorf("%s: %v", id, err)
		}
	}
}
