package templates

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/steps"
)

// JSONata gives a list with one entry as the entry itself, and an empty one as nothing, unless the mapping
// puts the list in brackets. So every list in every template is mapped here with none, one and two entries.

// listCase puts n entries in a template's input. entries are values of the field in the mapped list, in order.
type listCase struct {
	template, list string
	input          string // under the vendor's testdata
	set            func(t *testing.T, in object, n int)
	field          string
	entries        []interface{}
	counts         []int // the numbers of entries that the app's record can hold
}

func someOf(entries ...interface{}) func(n int) []interface{} {
	return func(n int) []interface{} { return append([]interface{}{}, entries[:n]...) }
}

var anyCount = []int{0, 1, 2}

// expenseLine is a line of a QuickBooks bill or vendor credit.
func expenseLine(amount float64) object {
	return object{"Amount": amount, "DetailType": "AccountBasedExpenseLineDetail",
		"AccountBasedExpenseLineDetail": object{"AccountRef": object{"value": "15"}}}
}

func setLines(entries ...interface{}) func(t *testing.T, in object, n int) {
	return func(_ *testing.T, in object, n int) {
		in["Line"] = someOf(entries...)(n)
		noMoneyWithoutLines(in, n)
	}
}

// noMoneyWithoutLines makes a QuickBooks document with no lines one that is for nothing.
func noMoneyWithoutLines(in object, n int) {
	if n == 0 {
		in["TotalAmt"], in["Balance"], in["TxnTaxDetail"] = 0.0, 0.0, object{"TotalTax": 0.0}
	}
}

// setSalesLines gives a QuickBooks invoice or credit memo n lines and the subtotal row that QuickBooks adds.
func setSalesLines(_ *testing.T, in object, n int) {
	line := func(amount float64) object {
		return object{"Amount": amount, "DetailType": "SalesItemLineDetail", "SalesItemLineDetail": object{}}
	}
	total := []float64{0, 10, 30}[n]
	in["Line"] = append(someOf(line(10), line(20))(n), object{"Amount": total, "DetailType": "SubTotalLineDetail"})
	in["TotalAmt"], in["Balance"], in["TxnTaxDetail"] = total, total, object{"TotalTax": 0.0}
}

var listCases = []listCase{
	{"quickbooks-online/invoice_v2", "lines", "invoice_v2.deposit.input.json",
		setSalesLines, "amount_minor", []interface{}{1000.0, 2000.0}, anyCount},
	{"quickbooks-online/credit_memo", "lines", "credit_memo.unused.input.json",
		setSalesLines, "amount_minor", []interface{}{1000.0, 2000.0}, anyCount},
	{"quickbooks-online/invoice", "lines", "invoice.input.json",
		func(t *testing.T, in object, n int) {
			// The subtotal line that QuickBooks adds is not a line of the invoice, whatever else is there.
			lines := get(t, in, "Line").([]interface{})
			in["Line"] = append(append([]interface{}{}, lines[:n]...), lines[2])
			noMoneyWithoutLines(in, n)
		}, "amount_minor", []interface{}{150000.0, 4950.0}, anyCount},
	{"quickbooks-online/payment", "applied_to", "payment.input.json",
		func(_ *testing.T, in object, n int) {
			line := func(amount float64, id string) object {
				return object{"Amount": amount, "LinkedTxn": []interface{}{object{"TxnId": id, "TxnType": "Invoice"}}}
			}
			in["Line"] = someOf(line(300, "145"), line(200, "146"))(n)
		}, "amount_minor", []interface{}{30000.0, 20000.0}, anyCount},
	{"quickbooks-online/bill", "lines", "bill.dim-1.input.json",
		setLines(expenseLine(10), expenseLine(20)), "amount_minor", []interface{}{1000.0, 2000.0}, anyCount},
	{"quickbooks-online/vendor_credit", "lines", "vendor_credit.dim-5.input.json",
		setLines(expenseLine(10), expenseLine(20)), "amount_minor", []interface{}{1000.0, 2000.0}, anyCount},
	{"quickbooks-online/bill_payment", "applied_to", "bill_payment.two-bills.input.json",
		func(_ *testing.T, in object, n int) {
			in["Line"] = someOf(paymentLine(10, "Bill", "1"), paymentLine(20, "Bill", "2"))(n)
			in["TotalAmt"] = []float64{0, 10, 30}[n]
		}, "amount_minor", []interface{}{1000.0, 2000.0}, anyCount},
	{"quickbooks-online/bill_payment", "credits_applied", "bill_payment.two-bills.input.json",
		func(_ *testing.T, in object, n int) {
			credits := someOf(paymentLine(10, "VendorCredit", "3"), paymentLine(20, "VendorCredit", "4"))(n)
			in["Line"] = append(credits, paymentLine(100, "Bill", "1"))
			in["TotalAmt"] = []float64{100, 90, 70}[n]
		}, "amount_minor", []interface{}{1000.0, 2000.0}, anyCount},
	{"xero/invoice", "lines", "invoice.input.json",
		func(t *testing.T, in object, n int) { in["LineItems"] = get(t, in, "LineItems").([]interface{})[:n] },
		"amount_minor", []interface{}{150000.0, 4950.0}, anyCount},
	// A Xero payment is always of one invoice, which it holds as an object, not in a list.
	{"xero/payment", "applied_to", "payment.input.json",
		func(*testing.T, object, int) {}, "amount_minor", []interface{}{50000.0}, []int{1}},
	{"stripe/invoice", "lines", "invoice.input.json",
		func(t *testing.T, in object, n int) {
			set(t, in, "lines.data", get(t, in, "lines.data").([]interface{})[:n])
		}, "amount_minor", []interface{}{150000.0, 4950.0}, anyCount},
	// A Stripe charge names one invoice or none, by its id.
	{"stripe/payment", "applied_to", "payment.input.json",
		func(_ *testing.T, in object, n int) {
			if n == 0 {
				in["invoice"] = nil
			}
		}, "amount_minor", []interface{}{50000.0}, []int{0, 1}},
}

func TestListsAreListsWhateverTheirLength(t *testing.T) {
	for _, c := range listCases {
		tpl := loadTemplate(t, c.template)
		// The two steps of a route: the contract sees the mapping's own output, not a copy made through JSON.
		translate, err := steps.NewTranslateStep(tpl.Mapping)
		if err != nil {
			t.Fatal(err)
		}
		store := config.NewContractStore()
		schema := readJSON(t, filepath.Join(schemasDir, tpl.Canonical+".schema.json"))
		if err := store.LoadContracts("r", []config.ContractSpec{{ID: tpl.Canonical, Version: "1", Schema: schema, Strict: true}}); err != nil {
			t.Fatal(err)
		}
		contract, err := steps.NewContractStep(store, "r", tpl.Canonical)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range c.counts {
			t.Run(strings.Join([]string{c.template, c.list, []string{"none", "one", "two"}[n]}, " "), func(t *testing.T) {
				in := readJSON(t, filepath.Join(templatesDir, tpl.Vendor, "testdata", c.input)).(object)
				c.set(t, in, n)
				out, err := translate.Execute(t.Context(), engine.NewMessage(in, "r", "1"))
				if err != nil {
					t.Fatal(err)
				}
				record := normalize(t, out.Body).(object)
				list, ok := record[c.list].([]interface{})
				if !ok {
					b, _ := json.Marshal(record[c.list])
					t.Errorf("%s = %s, want a list", c.list, b)
				} else {
					got := []interface{}{}
					for _, entry := range list {
						got = append(got, get(t, entry, c.field))
					}
					if want := someOf(c.entries...)(n); !reflect.DeepEqual(got, want) {
						t.Errorf("%s: %s = %v, want %v", c.list, c.field, got, want)
					}
				}
				if _, err := contract.Execute(t.Context(), out); err != nil {
					t.Errorf("refused: %v", err)
				}
			})
		}
	}
}

// TestMoneyWithoutLinesIsRefused: these templates add the subtotal up from the lines. When none of
// them is one that the mapping reads but the total is not 0, the record would leave the money out.
func TestMoneyWithoutLinesIsRefused(t *testing.T) {
	for template, input := range map[string]string{
		"quickbooks-online/invoice":       "invoice.input.json",
		"quickbooks-online/bill":          "bill.dim-1.input.json",
		"quickbooks-online/vendor_credit": "vendor_credit.dim-5.input.json",
	} {
		tpl := loadTemplate(t, template)
		schema := compileCanonical(t, tpl.Canonical)
		in := readObject(t, input)
		in["Line"] = []interface{}{object{"Amount": get(t, in, "TotalAmt"), "DetailType": "GroupLineDetail"}}
		err := validate(t, schema, mapRecord(t, tpl, in))
		if err == nil || !strings.Contains(err.Error(), "subtotal_minor") {
			t.Errorf("%s: err = %v, want a refusal that names subtotal_minor", template, err)
		}
		in["TotalAmt"], in["Balance"] = 0.0, 0.0
		out := mapRecord(t, tpl, in)
		wantFields(t, out, object{"subtotal_minor": 0.0})
		if err := validate(t, schema, out); err != nil {
			t.Errorf("%s: with a total of 0: %v", template, err)
		}
	}
}

// TestEveryListIsCovered reads the lists out of the contract of every template on disk, so a new template, or
// a new list in a contract, needs a case above.
func TestEveryListIsCovered(t *testing.T) {
	covered := map[string]bool{}
	for _, c := range listCases {
		covered[c.template+" "+c.list] = true
	}
	files, err := filepath.Glob(filepath.Join(templatesDir, "*", "*.template.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, file := range files {
		key := filepath.Base(filepath.Dir(file)) + "/" + strings.TrimSuffix(filepath.Base(file), ".template.yaml")
		schema := readJSON(t, filepath.Join(schemasDir, loadTemplate(t, key).Canonical+".schema.json"))
		for name, p := range get(t, schema, "properties").(object) {
			if p.(object)["type"] != "array" {
				continue
			}
			found++
			if !covered[key+" "+name] {
				t.Errorf("%s: no case for its list %s", key, name)
			}
		}
	}
	if found != len(listCases) {
		t.Errorf("%d lists in the contracts, %d cases", found, len(listCases))
	}
}
