package templates

import (
	"reflect"
	"strings"
	"testing"
)

// The M11.2 account template, and the account, class, location and item of a bill's lines. The golden
// files prove the captured records map as intended. The tests here cover how the records relate to each
// other, and what no capture shows: each derived case changes a captured record, and says what.

func mapInput(t *testing.T, resource, name string, change func(in object)) interface{} {
	t.Helper()
	in := readObject(t, resource+"."+name+".input.json")
	if change != nil {
		change(in)
	}
	return mapRecord(t, loadTemplate(t, "quickbooks-online/"+resource), in)
}

func wantFields(t *testing.T, got interface{}, want object) {
	t.Helper()
	for path, w := range want {
		if v := get(t, got, path); !reflect.DeepEqual(v, w) {
			t.Errorf("%s = %v, want %v", path, v, w)
		}
	}
}

// TestAccountsWithOneNameStayDistinct: accounts 52 and 60 are both named "Installation". Their ids, full
// names and parents tell them apart. Each is two levels below its top parent, and its parent is the
// account directly above it.
func TestAccountsWithOneNameStayDistinct(t *testing.T) {
	income, expense := mapInput(t, "account", "installation-income", nil), mapInput(t, "account", "installation-expense", nil)
	wantFields(t, income, object{"name": "Installation", "source.id": "52",
		"full_name": "Landscaping Services:Labor:Installation", "parent.id": "51", "source_type": "Income"})
	wantFields(t, expense, object{"name": "Installation", "source.id": "60",
		"full_name": "Job Expenses:Cost of Labor:Installation", "parent.id": "59", "source_type": "Expense"})
}

// TestAccountNumberIsTheAppsOrNull: account 15 has a number and account 69 has none.
func TestAccountNumberIsTheAppsOrNull(t *testing.T) {
	wantFields(t, mapInput(t, "account", "office-expenses", nil), object{"number": "6100", "parent": nil})
	wantFields(t, mapInput(t, "account", "accounting", nil), object{"number": nil})
}

// TestInactiveAccountNamesAreCopiedAsSent: QuickBooks adds " (deleted)" to the names of an inactive
// account. The ending is copied, and only Active says whether the account is in use.
func TestInactiveAccountNamesAreCopiedAsSent(t *testing.T) {
	for name, want := range map[string]string{
		"prepaid-expenses-inactive":   "Prepaid Expenses (deleted)",
		"repair-maintenance-inactive": "Repair & Maintenance (deleted)",
	} {
		wantFields(t, mapInput(t, "account", name, nil), object{"name": want, "full_name": want, "active": false})
		// Derived: the ending on an active account says nothing.
		got := mapInput(t, "account", name, func(in object) { in["Active"] = true })
		wantFields(t, got, object{"name": want, "full_name": want, "active": true})
	}
	// Derived: an inactive account without the ending is inactive all the same.
	got := mapInput(t, "account", "accounting", func(in object) { in["Active"] = false })
	wantFields(t, got, object{"name": "Accounting", "active": false})
}

// TestAccountTypesPassThroughUnchanged: dim has no list of account types, so a value it has never seen
// is copied as it is, whatever its case, spacing or spelling.
func TestAccountTypesPassThroughUnchanged(t *testing.T) {
	schema := compileCanonical(t, "account.v1")
	for _, c := range [][2]string{
		{"Other Current Asset", "PrepaidExpenses"},
		{"Quantum Reserve", "entangledHoldings_v2"},
		{" expense ", " ÉTRANGE / Subtype "},
	} {
		got := mapInput(t, "account", "accounting", func(in object) { in["AccountType"], in["AccountSubType"] = c[0], c[1] })
		wantFields(t, got, object{"source_type": c[0], "source_subtype": c[1]})
		if err := validate(t, schema, got); err != nil {
			t.Errorf("%q: %v", c, err)
		}
	}
}

// TestAccountWithNoSubtypeReproducesItsGolden: every captured account has a subtype, so this takes it
// away from one. The rest of the record must still equal the golden file.
func TestAccountWithNoSubtypeReproducesItsGolden(t *testing.T) {
	want := readObject(t, "account.accounting.golden.json")
	want["source_subtype"] = nil
	got := mapInput(t, "account", "accounting", func(in object) { delete(in, "AccountSubType") })
	if !reflect.DeepEqual(got, interface{}(want)) {
		t.Errorf("got %v, want %v", got, want)
	}
	if err := validate(t, compileCanonical(t, "account.v1"), got); err != nil {
		t.Error(err)
	}
}

// TestAccountCurrencyIsTheAppsOrNull: an account holds no amounts, so any currency is right, and a
// missing one is not guessed as it is on a bill.
func TestAccountCurrencyIsTheAppsOrNull(t *testing.T) {
	schema := compileCanonical(t, "account.v1")
	for _, want := range []interface{}{"JPY", nil} {
		got := mapInput(t, "account", "office-expenses", func(in object) {
			if want == nil {
				delete(in, "CurrencyRef")
			} else {
				set(t, in, "CurrencyRef.value", want)
			}
		})
		wantFields(t, got, object{"currency": want})
		if err := validate(t, schema, got); err != nil {
			t.Errorf("%v: %v", want, err)
		}
	}
}

// TestAccountBalancesAreLeftOut: QuickBooks sends balances, which were removed from the fixtures. With
// them the record is still the golden one, and the contract has no place for a balance.
func TestAccountBalancesAreLeftOut(t *testing.T) {
	golden := readObject(t, "account.office-expenses.golden.json")
	got := mapInput(t, "account", "office-expenses", func(in object) {
		in["CurrentBalance"], in["CurrentBalanceWithSubAccounts"] = 12.34, 56.78
	})
	if !reflect.DeepEqual(got, interface{}(golden)) {
		t.Errorf("got %v, want %v", got, golden)
	}
}

// TestBillLineAccountsMatchTheirAccounts joins captured bill lines to the captured accounts they name:
// the id is the account's id, and the name is its full_name. For account 69 that is not its name.
func TestBillLineAccountsMatchTheirAccounts(t *testing.T) {
	for _, c := range []struct{ bill, line, account string }{
		{"dim-1", "lines.0", "office-expenses"},
		{"dim-3", "lines.1", "office-expenses"},
		{"sub-account", "lines.0", "accounting"},
	} {
		line := get(t, mapInput(t, "bill", c.bill, nil), c.line+".account")
		account := mapInput(t, "account", c.account, nil)
		wantFields(t, line, object{"system": get(t, account, "source.system"),
			"id": get(t, account, "source.id"), "name": get(t, account, "full_name")})
	}
}

// TestLineReferences covers what a bill or credit line carries when QuickBooks leaves something out. A
// vendor credit has the same lines as a bill.
func TestLineReferences(t *testing.T) {
	const account, item = "Line.0.AccountBasedExpenseLineDetail", "Line.0.ItemBasedExpenseLineDetail"
	itemLine := func(t *testing.T, in object) {
		set(t, in, "Line.0", get(t, readObject(t, "bill.dim-3.input.json"), "Line.0"))
	}
	ref := func(id string, name interface{}) object {
		return object{"system": "quickbooks-online", "id": id, "name": name}
	}
	cases := []struct {
		name   string
		change func(t *testing.T, in object)
		want   object
	}{
		{"an item line has a class, a location and an item but no account", itemLine,
			object{"account": nil, "class": ref("1000000001", "class-1"), "location": ref("1", "loc-1"), "item": ref("19", "Computer repair")}},
		{"an item line's account is not read from anywhere", func(t *testing.T, in object) {
			itemLine(t, in)
			set(t, in, item+".AccountRef", object{"value": "15", "name": "Office Expenses"})
		}, object{"account": nil}},
		{"an item line with no class", func(t *testing.T, in object) { itemLine(t, in); remove(t, in, item+".ClassRef") },
			object{"class": nil}},
		{"an account line with a class", func(t *testing.T, in object) {
			set(t, in, account+".ClassRef", object{"value": "7", "name": "c"})
		}, object{"class": ref("7", "c"), "item": nil}},
		{"no location", func(t *testing.T, in object) { remove(t, in, "DepartmentRef") }, object{"location": nil}},
		{"no account", func(t *testing.T, in object) { remove(t, in, account+".AccountRef") }, object{"account": nil}},
		{"references with only an id", func(t *testing.T, in object) {
			set(t, in, account, object{"AccountRef": object{"value": "15"}, "ClassRef": object{"value": "7"}})
			set(t, in, "DepartmentRef", object{"value": "1"})
		}, object{"account": ref("15", nil), "class": ref("7", nil), "location": ref("1", nil)}},
		{"an item with only an id", func(t *testing.T, in object) { itemLine(t, in); remove(t, in, item+".ItemRef.name") },
			object{"item": ref("19", nil)}},
	}
	for _, r := range [][2]string{{"bill", "dim-1"}, {"vendor_credit", "dim-5"}} {
		schema := compileCanonical(t, "bill.v1")
		for _, c := range cases {
			t.Run(r[0]+" "+c.name, func(t *testing.T) {
				got := mapInput(t, r[0], r[1], func(in object) { c.change(t, in) })
				wantFields(t, get(t, got, "lines.0"), c.want)
				if err := validate(t, schema, got); err != nil {
					t.Error(err)
				}
			})
		}
	}
}

// TestItemLineDoesNotTakeAnotherLinesAccount: an item line beside an account line, before or after it,
// still has no account, and the account line keeps its own.
func TestItemLineDoesNotTakeAnotherLinesAccount(t *testing.T) {
	for _, r := range [][2]string{{"bill", "dim-1"}, {"vendor_credit", "dim-5"}} {
		itemLine := get(t, readObject(t, "bill.dim-3.input.json"), "Line.0")
		accountLine := get(t, readObject(t, r[0]+"."+r[1]+".input.json"), "Line.0")
		id := get(t, accountLine, "AccountBasedExpenseLineDetail.AccountRef.value")
		got := mapInput(t, r[0], r[1], func(in object) { in["Line"] = []interface{}{itemLine, accountLine, itemLine} })
		wantFields(t, got, object{"lines.0.account": nil, "lines.1.account.id": id, "lines.2.account": nil})
	}
}

// TestReferencesWithoutAnIdAreRefused: a reference that is there but has no id fails the contract. It
// does not become null, which would say that there is no account, class, location, item or parent.
func TestReferencesWithoutAnIdAreRefused(t *testing.T) {
	const line = "Line.0.AccountBasedExpenseLineDetail"
	broken := object{"name": "no id"}
	refused := func(resource, name, field string, change func(in object)) {
		t.Helper()
		got := mapInput(t, resource, name, change)
		err := validate(t, compileCanonical(t, loadTemplate(t, "quickbooks-online/"+resource).Canonical), got)
		if err == nil || !strings.Contains(err.Error(), field) {
			t.Errorf("%s: err = %v, want a refusal that names %s", resource, err, field)
		}
	}
	for _, r := range [][2]string{{"bill", "dim-1"}, {"vendor_credit", "dim-5"}} {
		refused(r[0], r[1], "lines/0/account", func(in object) { set(t, in, line+".AccountRef", broken) })
		refused(r[0], r[1], "lines/0/class", func(in object) { set(t, in, line+".ClassRef", broken) })
		refused(r[0], r[1], "lines/0/location", func(in object) { set(t, in, "DepartmentRef", broken) })
		refused(r[0], r[1], "lines/0/item", func(in object) {
			set(t, in, "Line.0", get(t, readObject(t, "bill.dim-3.input.json"), "Line.0"))
			set(t, in, "Line.0.ItemBasedExpenseLineDetail.ItemRef", broken)
		})
	}
	refused("account", "accounting", "parent", func(in object) { set(t, in, "ParentRef", broken) })
}

// TestAccountsMissingWhatTheyMustHaveAreRefused: nothing stands in for a field every account has.
func TestAccountsMissingWhatTheyMustHaveAreRefused(t *testing.T) {
	schema := compileCanonical(t, "account.v1")
	for from, field := range map[string]string{
		"Id": "id", "Name": "name", "FullyQualifiedName": "full_name", "Active": "active", "AccountType": "source_type",
	} {
		err := validate(t, schema, mapInput(t, "account", "accounting", func(in object) { remove(t, in, from) }))
		if err == nil || !strings.Contains(err.Error(), "'"+field+"'") {
			t.Errorf("without %s: err = %v, want a refusal that names %s", from, err, field)
		}
	}
}
