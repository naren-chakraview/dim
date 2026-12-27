package recordquery

import (
	"testing"

	"github.com/naren-chakraview/dim/schemas"
)

// Every canonical record can be asked about, and the rules hold for all of them: an amount of money is a
// number named *_minor, every whole number is one, and a record with money has one currency field.
func TestEveryCanonicalSchemaLoads(t *testing.T) {
	ids := schemas.CanonicalIDs()
	if len(ids) == 0 {
		t.Fatal("no canonical schemas")
	}
	for id := range ids {
		raw, _ := schemas.CanonicalSchema(id)
		fields, err := load(id)
		if err != nil {
			t.Errorf("%s (%d bytes): %v", id, len(raw), err)
			continue
		}
		for _, f := range []string{"source.system", "source.id"} {
			if fields[f].Kind != Text || fields[f].Name != f {
				t.Errorf("%s has no %s: its records cannot be told apart", id, f)
			}
		}
		money := false
		for name, f := range fields {
			if f.money() {
				money = true
				if f.Kind != Number {
					t.Errorf("%s: %s is named as money but is not a number", id, name)
				}
			} else if f.Kind == Number && name != "lines.quantity" {
				t.Errorf("%s: %s is a number that is not named as money: decide which it is", id, name)
			}
		}
		if _, ok := fields["currency"]; money && !ok {
			t.Errorf("%s has money and no currency", id)
		}
		if f, ok := fields["type"]; ok && f.enum == nil {
			t.Errorf("%s: type is not a list of values", id)
		}
	}
}

func TestFieldsOfABill(t *testing.T) {
	fields, err := load("bill.v1")
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]struct {
		kind Kind
		list string
		path int
	}{
		"status": {Text, "", 1}, "due_date": {Date, "", 1}, "issue_date": {Date, "", 1}, "total_minor": {Number, "", 1},
		"vendor": {Object, "", 1}, "vendor.id": {Text, "", 2}, "order_reference.id": {Text, "", 2}, "lines": {List, "", 1},
		"lines.quantity": {Number, "lines", 1}, "lines.account": {Object, "lines", 1}, "lines.account.id": {Text, "lines", 2},
	} {
		if f, ok := fields[name]; !ok || f.Kind != want.kind || f.List != want.list || len(f.Path) != want.path {
			t.Errorf("%s = %+v, want %+v", name, f, want)
		}
	}
}
