package templates

import (
	"reflect"
	"strings"
	"testing"
)

// The M11.6 item template. The golden files prove the captured items map as intended. The tests here
// cover how items relate to each other and to bill lines, and what no capture shows: each derived case
// changes a captured record, and says what.

// capturedItems maps every item of the whole captured query response, keyed by id.
func capturedItems(t *testing.T) map[string]interface{} {
	t.Helper()
	tpl, schema := loadTemplate(t, "quickbooks-online/item"), compileCanonical(t, "item.v1")
	captured := get(t, readObject(t, "item.capture.json"), "QueryResponse.Item").([]interface{})
	items := map[string]interface{}{}
	for _, in := range captured {
		item := mapRecord(t, tpl, in)
		if err := validate(t, schema, item); err != nil {
			t.Errorf("item %v is refused: %v", get(t, in, "Id"), err)
			continue
		}
		items[get(t, item, "source.id").(string)] = item
	}
	if len(items) != 22 {
		t.Fatalf("%d items kept, want the 22 captured", len(items))
	}
	return items
}

// TestEveryCapturedParentIsAKeptItem: a parent is found among the kept items, by id, and the item's full
// name is its parent's with its own added. Pump's parent is a category, so categories must be kept.
func TestEveryCapturedParentIsAKeptItem(t *testing.T) {
	items := capturedItems(t)
	children := []string{}
	for id, item := range items {
		if get(t, item, "parent") == nil {
			continue
		}
		children = append(children, id)
		parent, ok := items[get(t, item, "parent.id").(string)]
		if !ok {
			t.Errorf("item %s: parent %v is not a kept item", id, get(t, item, "parent"))
			continue
		}
		wantFields(t, item, object{"parent": get(t, parent, "source"),
			"full_name": get(t, parent, "full_name").(string) + ":" + get(t, item, "name").(string)})
	}
	if !reflect.DeepEqual(children, []string{"11"}) {
		t.Errorf("items with a parent = %v, want Pump (11)", children)
	}
	wantFields(t, items["22"], object{"source_type": "Category", "parent": nil})
}

// TestBillLinesJoinToItemsById joins every item line of the captured bills to its item, by id, and reads
// the account that a purchase is posted to as the design note says: the asset account if there is one,
// otherwise the expense account. The line's own account stays null. The bill calls item 11 "Pump", which
// is no longer its full name.
func TestBillLinesJoinToItemsById(t *testing.T) {
	items := capturedItems(t)
	ref := func(id, name string) object {
		return object{"system": "quickbooks-online", "id": id, "name": name}
	}
	want := map[string]struct {
		line, fullName string
		account        object
	}{
		"19": {"Computer repair", "Computer repair", ref("78", "Purchases")},
		"11": {"Pump", "pumps:Pump", ref("81", "Inventory Asset")},
		"5":  {"Rock Fountain", "Rock Fountain", ref("81", "Inventory Asset")},
	}
	joined := map[string]bool{}
	for _, name := range goldenCases["quickbooks-online/bill"] {
		for _, line := range get(t, mapInput(t, "bill", name, nil), "lines").([]interface{}) {
			if get(t, line, "item") == nil {
				continue
			}
			id := get(t, line, "item.id").(string)
			w, item := want[id], items[id]
			if item == nil {
				t.Errorf("bill %s: item %s is not kept", name, id)
				continue
			}
			joined[id] = true
			wantFields(t, line, object{"account": nil, "item": ref(id, w.line)})
			account := get(t, item, "asset_account")
			if account == nil {
				account = get(t, item, "expense_account")
			}
			wantFields(t, item, object{"full_name": w.fullName})
			if !reflect.DeepEqual(account, interface{}(w.account)) {
				t.Errorf("item %s: a purchase is posted to %v, want %v", id, account, w.account)
			}
		}
	}
	if len(joined) != len(want) {
		t.Errorf("bill lines joined to items %v, want 19, 11 and 5", joined)
	}
}

// TestItemNamesAreCopiedAsSent: QuickBooks adds " (deleted)" to the names of an inactive item. The ending
// is copied, and only Active says whether the item is in use.
func TestItemNamesAreCopiedAsSent(t *testing.T) {
	const deleted = "throwaway (deleted)"
	// Derived: the ending on an active item says nothing.
	got := mapInput(t, "item", "throwaway-inactive", func(in object) { in["Active"] = true })
	wantFields(t, got, object{"name": deleted, "full_name": deleted, "active": true})
	// Derived: an inactive item without the ending is inactive all the same.
	got = mapInput(t, "item", "design", func(in object) { in["Active"] = false })
	wantFields(t, got, object{"name": "Design", "full_name": "Design", "active": false})
}

// TestItemTypesPassThroughUnchanged: dim has no list of item types, so a value it has never seen is
// copied as it is, whatever its case, spacing or spelling.
func TestItemTypesPassThroughUnchanged(t *testing.T) {
	schema := compileCanonical(t, "item.v1")
	for _, want := range []string{"Group", "quantumWidget_v2", " ÉTRANGE / type "} {
		got := mapInput(t, "item", "design", func(in object) { in["Type"] = want })
		wantFields(t, got, object{"source_type": want})
		if err := validate(t, schema, got); err != nil {
			t.Errorf("%q: %v", want, err)
		}
	}
}

// TestItemReferences: each account is read from its own field, and is null when that is not sent. One with
// only an id has a null name, and one with no id is refused, like a parent with no id: null would say that there is none.
func TestItemReferences(t *testing.T) {
	schema := compileCanonical(t, "item.v1")
	for from, to := range map[string]string{
		"ExpenseAccountRef": "expense_account", "IncomeAccountRef": "income_account", "AssetAccountRef": "asset_account",
	} {
		got := mapInput(t, "item", "pump", func(in object) { set(t, in, from, object{"value": "7"}) })
		wantFields(t, got, object{to: object{"system": "quickbooks-online", "id": "7", "name": nil}})
		if err := validate(t, schema, got); err != nil {
			t.Errorf("%s with only an id: %v", from, err)
		}
		// Pump has all three. Without one, that one is null: no other account stands in for it.
		got = mapInput(t, "item", "pump", func(in object) { remove(t, in, from) })
		wantFields(t, got, object{to: nil})
	}
	for from, to := range map[string]string{
		"ExpenseAccountRef": "expense_account", "IncomeAccountRef": "income_account", "AssetAccountRef": "asset_account",
		"ParentRef": "parent",
	} {
		err := validate(t, schema, mapInput(t, "item", "pump", func(in object) { set(t, in, from, object{"name": "no id"}) }))
		if err == nil || !strings.Contains(err.Error(), to) {
			t.Errorf("%s without an id: err = %v, want a refusal that names %s", from, err, to)
		}
	}
}

// TestItemsMissingWhatTheyMustHaveAreRefused: nothing stands in for a field every item has.
func TestItemsMissingWhatTheyMustHaveAreRefused(t *testing.T) {
	schema := compileCanonical(t, "item.v1")
	for from, field := range map[string]string{
		"Id": "id", "Name": "name", "FullyQualifiedName": "full_name", "Active": "active", "Type": "source_type",
	} {
		err := validate(t, schema, mapInput(t, "item", "design", func(in object) { remove(t, in, from) }))
		if err == nil || !strings.Contains(err.Error(), "'"+field+"'") {
			t.Errorf("without %s: err = %v, want a refusal that names %s", from, err, field)
		}
	}
}
