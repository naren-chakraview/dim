package templates

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/steps"
)

// The M11.1 payables templates (QuickBooks Online bill, vendor credit, vendor, bill payment). The
// golden files prove the captured sandbox records map as intended. The tests here cover what no
// capture shows: each derived case changes one thing in a captured record, and says what.

const qboTestdata = "quickbooks-online/testdata"

type object = map[string]interface{}

func readObject(t *testing.T, file string) object {
	t.Helper()
	m, ok := readJSON(t, filepath.Join(templatesDir, qboTestdata, file)).(object)
	if !ok {
		t.Fatalf("%s: not a JSON object", file)
	}
	return m
}

// at walks a dotted path; a number is an array index, and # is an array's length. It returns the holder
// of the last step.
func at(t *testing.T, v interface{}, path string) (interface{}, string) {
	t.Helper()
	parts := strings.Split(path, ".")
	for _, p := range parts[:len(parts)-1] {
		v = child(t, v, p, path)
	}
	return v, parts[len(parts)-1]
}

func child(t *testing.T, v interface{}, key, path string) interface{} {
	t.Helper()
	switch c := v.(type) {
	case object:
		next, ok := c[key]
		if !ok {
			t.Fatalf("no %q in %q", key, path)
		}
		return next
	case []interface{}:
		if key == "#" {
			return float64(len(c))
		}
		i, err := strconv.Atoi(key)
		if err != nil || i >= len(c) {
			t.Fatalf("bad index %q in %q", key, path)
		}
		return c[i]
	}
	t.Fatalf("%q does not lead anywhere in %q", key, path)
	return nil
}

func get(t *testing.T, v interface{}, path string) interface{} {
	t.Helper()
	holder, last := at(t, v, path)
	return child(t, holder, last, path)
}

func set(t *testing.T, v interface{}, path string, value interface{}) {
	t.Helper()
	holder, last := at(t, v, path)
	switch c := holder.(type) {
	case object:
		c[last] = value
	case []interface{}:
		i, err := strconv.Atoi(last)
		if err != nil || i >= len(c) {
			t.Fatalf("bad index in %q", path)
		}
		c[i] = value
	default:
		t.Fatalf("cannot set %q", path)
	}
}

func remove(t *testing.T, v interface{}, path string) {
	t.Helper()
	get(t, v, path) // the field must be there, or removing it proves nothing
	holder, last := at(t, v, path)
	delete(holder.(object), last)
}

func purchaseOrder(id string) object { return object{"TxnId": id, "TxnType": "PurchaseOrder"} }

func paymentLine(amount float64, txnType, id string) object {
	return object{"Amount": amount, "LinkedTxn": []interface{}{object{"TxnId": id, "TxnType": txnType}}}
}

func TestPayablesDerivedCases(t *testing.T) {
	cases := []struct {
		name     string
		template string
		input    string
		change   func(t *testing.T, in object)
		want     map[string]interface{} // path in the mapped record to its value
	}{
		{"tax is read from TxnTaxDetail", "bill", "bill.dim-1",
			func(t *testing.T, in object) {
				in["TxnTaxDetail"] = object{"TotalTax": 66.55}
				in["TotalAmt"], in["Balance"] = 866.55, 866.55
			},
			object{"tax_minor": 6655.0, "subtotal_minor": 80000.0, "total_minor": 86655.0, "amount_due_minor": 86655.0}},
		{"a credit's tax is read from TxnTaxDetail", "vendor_credit", "vendor_credit.dim-5",
			func(t *testing.T, in object) {
				in["TxnTaxDetail"] = object{"TotalTax": 4.13}
				in["TotalAmt"], in["Balance"] = 54.13, 54.13
			},
			object{"tax_minor": 413.0, "subtotal_minor": 5000.0, "total_minor": 5413.0}},

		{"a bill's currency is the app's", "bill", "bill.dim-1",
			func(t *testing.T, in object) { set(t, in, "CurrencyRef.value", "EUR") }, object{"currency": "EUR"}},
		{"a credit's currency is the app's", "vendor_credit", "vendor_credit.dim-5",
			func(t *testing.T, in object) { set(t, in, "CurrencyRef.value", "EUR") }, object{"currency": "EUR"}},
		{"a payment's currency is the app's", "bill_payment", "bill_payment.check",
			func(t *testing.T, in object) { set(t, in, "CurrencyRef.value", "EUR") }, object{"currency": "EUR"}},
		{"no currency on a bill is the USD stub", "bill", "bill.dim-1",
			func(t *testing.T, in object) { remove(t, in, "CurrencyRef") }, object{"currency": "USD"}},
		{"no currency on a credit is the USD stub", "vendor_credit", "vendor_credit.dim-5",
			func(t *testing.T, in object) { remove(t, in, "CurrencyRef") }, object{"currency": "USD"}},
		{"no currency on a payment is the USD stub", "bill_payment", "bill_payment.check",
			func(t *testing.T, in object) { remove(t, in, "CurrencyRef") }, object{"currency": "USD"}},

		{"a bill with no due date", "bill", "bill.dim-1",
			func(t *testing.T, in object) { remove(t, in, "DueDate") }, object{"due_date": nil}},
		{"a credit with no number", "vendor_credit", "vendor_credit.dim-5",
			func(t *testing.T, in object) { remove(t, in, "DocNumber") }, object{"number": nil}},
		{"a credit line with no description", "vendor_credit", "vendor_credit.dim-5",
			func(t *testing.T, in object) { remove(t, in, "Line.0.Description") }, object{"lines.0.description": nil}},
		{"a partly used credit", "vendor_credit", "vendor_credit.dim-5",
			func(t *testing.T, in object) { in["Balance"] = 19.99 },
			object{"status": "partially_paid", "amount_paid_minor": 3001.0, "amount_due_minor": 1999.0}},
		{"a used credit", "vendor_credit", "vendor_credit.dim-5",
			func(t *testing.T, in object) { in["Balance"] = 0.0 },
			object{"status": "paid", "amount_paid_minor": 5000.0, "amount_due_minor": 0.0}},
		{"an item line on a credit", "vendor_credit", "vendor_credit.dim-5",
			func(t *testing.T, in object) {
				line := get(t, readObject(t, "bill.dim-3.input.json"), "Line.0").(object)
				in["Line"] = append(in["Line"].([]interface{}), line)
				in["TotalAmt"], in["Balance"] = 450.0, 450.0
			},
			object{"lines.1.quantity": 1.0, "lines.1.unit_amount_minor": 40000.0, "lines.1.amount_minor": 40000.0, "subtotal_minor": 45000.0}},
		{"zero quantity and price are zero, not null", "bill", "bill.dim-3",
			func(t *testing.T, in object) {
				set(t, in, "Line.0.ItemBasedExpenseLineDetail.Qty", 0.0)
				set(t, in, "Line.0.ItemBasedExpenseLineDetail.UnitPrice", 0.0)
			},
			object{"lines.0.quantity": 0.0, "lines.0.unit_amount_minor": 0.0}},
		{"zero quantity and price on a credit", "vendor_credit", "vendor_credit.dim-5",
			func(t *testing.T, in object) {
				set(t, in, "Line.0.DetailType", "ItemBasedExpenseLineDetail")
				set(t, in, "Line.0.ItemBasedExpenseLineDetail", object{"Qty": 0.0, "UnitPrice": 0.0})
			},
			object{"lines.0.quantity": 0.0, "lines.0.unit_amount_minor": 0.0}},
		{"a subtotal row is not a line", "bill", "bill.dim-1",
			func(t *testing.T, in object) {
				in["Line"] = append(in["Line"].([]interface{}), object{"Amount": 800.0, "DetailType": "SubTotalLineDetail"})
			},
			object{"subtotal_minor": 80000.0, "lines.#": 2.0}},
		{"a subtotal row is not a credit line", "vendor_credit", "vendor_credit.dim-5",
			func(t *testing.T, in object) {
				in["Line"] = append(in["Line"].([]interface{}), object{"Amount": 50.0, "DetailType": "SubTotalLineDetail"})
			},
			object{"subtotal_minor": 5000.0, "lines.#": 1.0}},
		{"a payment on the bill is not its order", "bill", "bill.dim-3",
			func(t *testing.T, in object) {
				in["LinkedTxn"] = append(in["LinkedTxn"].([]interface{}), object{"TxnId": "153", "TxnType": "BillPaymentCheck"})
			},
			object{"order_reference": object{"system": "quickbooks-online", "id": "148", "name": nil}}},
		{"cents survive floating point", "bill", "bill.dim-1",
			func(t *testing.T, in object) {
				in["Line"] = in["Line"].([]interface{})[:1]
				set(t, in, "Line.0.Amount", 1.15)
				in["TotalAmt"], in["Balance"] = 1.15, 0.14
			},
			object{"lines.0.amount_minor": 115.0, "subtotal_minor": 115.0, "total_minor": 115.0, "amount_paid_minor": 101.0, "amount_due_minor": 14.0}},
		{"cents survive in an item price", "bill", "bill.dim-3",
			func(t *testing.T, in object) { set(t, in, "Line.0.ItemBasedExpenseLineDetail.UnitPrice", 1.15) },
			object{"lines.0.unit_amount_minor": 115.0}},
		{"cents survive in a credit", "vendor_credit", "vendor_credit.dim-5",
			func(t *testing.T, in object) {
				set(t, in, "Line.0", get(t, readObject(t, "bill.dim-3.input.json"), "Line.0"))
				set(t, in, "Line.0.Amount", 1.15)
				set(t, in, "Line.0.ItemBasedExpenseLineDetail.UnitPrice", 1.15)
				in["TxnTaxDetail"] = object{"TotalTax": 0.57}
				in["TotalAmt"], in["Balance"] = 1.15, 0.14
			},
			object{"lines.0.amount_minor": 115.0, "lines.0.unit_amount_minor": 115.0, "subtotal_minor": 115.0, "tax_minor": 57.0, "total_minor": 115.0, "amount_paid_minor": 101.0, "amount_due_minor": 14.0}},
		{"cents survive in a bill's tax and balance", "bill", "bill.dim-1",
			func(t *testing.T, in object) {
				in["TxnTaxDetail"] = object{"TotalTax": 0.57}
				in["Balance"] = 0.57
			},
			object{"tax_minor": 57.0, "amount_due_minor": 57.0}},
		{"cents survive in a payment", "bill_payment", "bill_payment.check",
			func(t *testing.T, in object) {
				in["TotalAmt"] = 1.15
				set(t, in, "Line.0.Amount", 1.15)
			},
			object{"amount_minor": 115.0, "applied_to.0.amount_minor": 115.0}},

		{"a payment line for a vendor credit is a credit, not a bill", "bill_payment", "bill_payment.two-bills",
			func(t *testing.T, in object) {
				link := object{"TxnId": "154", "TxnType": "VendorCredit"}
				other := object{"TxnId": "9", "TxnType": "JournalEntry"}
				in["Line"] = append(in["Line"].([]interface{}), object{"Amount": 1.15, "LinkedTxn": []interface{}{link, other}})
				in["TotalAmt"] = 133.85
			},
			object{"amount_minor": 13385.0, "applied_to.#": 2.0, "credits_applied": []interface{}{
				object{"credit": object{"system": "quickbooks-online", "id": "154"}, "amount_minor": 115.0}}}},
		{"every credit used is listed, each with its own id", "bill_payment", "bill_payment.vendor-credit",
			func(t *testing.T, in object) {
				bill := get(t, in, "Line.0")
				in["Line"] = []interface{}{bill, paymentLine(30, "VendorCredit", "154"), paymentLine(20, "VendorCredit", "160")}
			},
			object{"amount_minor": 10000.0, "credits_applied": []interface{}{
				object{"credit": object{"system": "quickbooks-online", "id": "154"}, "amount_minor": 3000.0},
				object{"credit": object{"system": "quickbooks-online", "id": "160"}, "amount_minor": 2000.0}}}},
		{"another link on a payment line is not the bill", "bill_payment", "bill_payment.check",
			func(t *testing.T, in object) {
				links := get(t, in, "Line.0.LinkedTxn").([]interface{})
				set(t, in, "Line.0.LinkedTxn", append(links, object{"TxnId": "9", "TxnType": "JournalEntry"}))
			},
			object{"applied_to.0.bill.id": "2"}},
		{"a payment applied to nothing", "bill_payment", "bill_payment.check",
			func(t *testing.T, in object) { in["TotalAmt"], in["Line"] = 0.0, []interface{}{} },
			object{"amount_minor": 0.0, "applied_to": []interface{}{}}},
		{"a payment with no method or account", "bill_payment", "bill_payment.check",
			func(t *testing.T, in object) { remove(t, in, "PayType"); remove(t, in, "CheckPayment") },
			object{"method": nil, "from_account": nil}},
		{"a bank account with no name", "bill_payment", "bill_payment.check",
			func(t *testing.T, in object) { remove(t, in, "CheckPayment.BankAccountRef.name") },
			object{"from_account": object{"system": "quickbooks-online", "id": "35", "name": nil}}},
		{"a card account with no name", "bill_payment", "bill_payment.credit-card",
			func(t *testing.T, in object) { remove(t, in, "CreditCardPayment.CCAccountRef.name") },
			object{"from_account": object{"system": "quickbooks-online", "id": "41", "name": nil}}},

		// The two TermRef shapes are both real: a sandbox vendor carries the name, and Intuit's
		// published vendor list has a TermRef with only the id.
		{"a vendor's terms by name", "vendor", "vendor.computers-by-jenni",
			func(t *testing.T, in object) { in["TermRef"] = object{"value": "3", "name": "Net 30"} },
			object{"default_payment_terms": "Net 30"}},
		{"a vendor's terms with only an id", "vendor", "vendor.computers-by-jenni",
			func(t *testing.T, in object) { in["TermRef"] = object{"value": "3"} },
			object{"default_payment_terms": nil}},
		{"an inactive vendor", "vendor", "vendor.computers-by-jenni",
			func(t *testing.T, in object) { in["Active"] = false }, object{"active": false}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tpl := loadTemplate(t, "quickbooks-online/"+c.template)
			in := readObject(t, c.input+".input.json")
			c.change(t, in)
			got := mapRecord(t, tpl, in)
			if err := validate(t, compileCanonical(t, tpl.Canonical), got); err != nil {
				t.Errorf("mapped record fails %s: %v", tpl.Canonical, err)
			}
			for path, want := range c.want {
				if v := get(t, got, path); !reflect.DeepEqual(v, want) {
					t.Errorf("%s = %v, want %v", path, v, want)
				}
			}
		})
	}
}

// TestPayablesRefuseWhatTheyCannotMap: a record the mapping cannot represent fails the contract. It
// is never filled in with a guess.
func TestPayablesRefuseWhatTheyCannotMap(t *testing.T) {
	cases := []struct {
		name     string
		template string
		input    string
		change   func(t *testing.T, in object)
		names    string // the field the contract must name
	}{
		// Reading one order would charge the whole bill to it; reading none would hide both.
		{"a bill against two purchase orders", "bill", "bill.dim-3",
			func(t *testing.T, in object) {
				in["LinkedTxn"] = []interface{}{purchaseOrder("148"), purchaseOrder("125")}
			}, "order_reference"},
		{"a bill with no balance", "bill", "bill.dim-1",
			func(t *testing.T, in object) { remove(t, in, "Balance") }, "amount_due_minor"},
		{"a credit with no balance", "vendor_credit", "vendor_credit.dim-5",
			func(t *testing.T, in object) { remove(t, in, "Balance") }, "amount_due_minor"},
		{"a credit used that is reported as a negative amount", "bill_payment", "bill_payment.two-bills",
			func(t *testing.T, in object) {
				in["Line"] = append(in["Line"].([]interface{}), paymentLine(-50, "VendorCredit", "154"))
				in["TotalAmt"] = 185.0 // what the lines come to, so only the sign is wrong
			}, "credits_applied"},

		// The captured payment settles 150.00 of a bill with 50.00 of credit and 100.00 of money. In each
		// case below the 50.00 is something bill_payment.v1 has no place for, so the amounts do not add up.
		{"a payment line linked to a journal entry", "bill_payment", "bill_payment.vendor-credit",
			func(t *testing.T, in object) { set(t, in, "Line.1", paymentLine(50, "JournalEntry", "9")) }, "amount_minor"},
		{"a payment line linked to a card credit", "bill_payment", "bill_payment.vendor-credit",
			func(t *testing.T, in object) { set(t, in, "Line.1", paymentLine(50, "CreditCardCredit", "9")) }, "amount_minor"},
		{"a payment line with no LinkedTxn", "bill_payment", "bill_payment.vendor-credit",
			func(t *testing.T, in object) { set(t, in, "Line.1", object{"Amount": 50.0}) }, "amount_minor"},
		{"a payment line with an empty LinkedTxn", "bill_payment", "bill_payment.vendor-credit",
			func(t *testing.T, in object) {
				set(t, in, "Line.1", object{"Amount": 50.0, "LinkedTxn": []interface{}{}})
			}, "amount_minor"},
		{"a payment with money left over", "bill_payment", "bill_payment.check",
			func(t *testing.T, in object) { in["TotalAmt"] = 250.01 }, "amount_minor"},
		{"a payment applied to nothing that paid something", "bill_payment", "bill_payment.check",
			func(t *testing.T, in object) { in["Line"] = []interface{}{} }, "amount_minor"},
		{"a payment line that is both a bill and a credit", "bill_payment", "bill_payment.two-bills",
			func(t *testing.T, in object) {
				links := get(t, in, "Line.1.LinkedTxn").([]interface{})
				set(t, in, "Line.1.LinkedTxn", append(links, object{"TxnId": "154", "TxnType": "VendorCredit"}))
			}, "amount_minor"},
		{"a vendor that does not say if it is active", "vendor", "vendor.computers-by-jenni",
			func(t *testing.T, in object) { remove(t, in, "Active") }, "active"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tpl := loadTemplate(t, "quickbooks-online/"+c.template)
			in := readObject(t, c.input+".input.json")
			c.change(t, in)
			err := validate(t, compileCanonical(t, tpl.Canonical), mapRecord(t, tpl, in))
			if err == nil {
				t.Fatal("the contract accepted it")
			}
			if !strings.Contains(err.Error(), c.names) {
				t.Errorf("error does not name %s: %v", c.names, err)
			}
		})
	}
}

// notTwoDecimals is every ISO 4217 currency in use whose minor unit is not two decimals.
var notTwoDecimals = strings.Fields(`BIF CLP DJF GNF ISK JPY KMF KRW PYG RWF UGX UYI VND VUV XAF XOF XPF
	BHD IQD JOD KWD LYD OMR TND CLF UYW`)

// TestPayablesRefuseCurrenciesWithoutTwoDecimals: the mappings multiply by 100, which would make a yen
// amount 100 times too large, so such a currency fails the contract.
func TestPayablesRefuseCurrenciesWithoutTwoDecimals(t *testing.T) {
	for _, c := range [][2]string{{"bill", "bill.dim-1"}, {"vendor_credit", "vendor_credit.dim-5"}, {"bill_payment", "bill_payment.check"}} {
		tpl := loadTemplate(t, "quickbooks-online/"+c[0])
		schema := compileCanonical(t, tpl.Canonical)
		for _, currency := range notTwoDecimals {
			in := readObject(t, c[1]+".input.json")
			set(t, in, "CurrencyRef.value", currency)
			err := validate(t, schema, mapRecord(t, tpl, in))
			if err == nil || !strings.Contains(err.Error(), "currency") {
				t.Errorf("%s in %s: err = %v, want a refusal that names currency", c[0], currency, err)
			}
		}
	}
}

// TestPaymentsAgreeWithTheirBills joins the captured payments to the captured bills they pay: one
// payment of 135.00 covers DIM-6 (55.00) and DIM-7 (80.00), and one of 145.00 is all that is paid
// on DIM-2.
func TestPaymentsAgreeWithTheirBills(t *testing.T) {
	mapped := func(resource, name string) interface{} {
		return mapRecord(t, loadTemplate(t, "quickbooks-online/"+resource), readObject(t, resource+"."+name+".input.json"))
	}
	paid := map[string]float64{}
	for _, name := range []string{"dim-2", "dim-6", "dim-7"} {
		b := mapped("bill", name)
		paid[get(t, b, "source.id").(string)] = get(t, b, "amount_paid_minor").(float64)
	}
	cases := []struct {
		payment string
		amount  float64
		bills   int
	}{{"two-bills", 13500, 2}, {"credit-card", 14500, 1}}
	for _, c := range cases {
		p := mapped("bill_payment", c.payment)
		if got := get(t, p, "amount_minor"); got != c.amount {
			t.Errorf("%s: amount_minor = %v, want %v", c.payment, got, c.amount)
		}
		applied := get(t, p, "applied_to").([]interface{})
		if len(applied) != c.bills {
			t.Fatalf("%s: applied to %d bills, want %d", c.payment, len(applied), c.bills)
		}
		var sum float64
		for _, a := range applied {
			id, amount := get(t, a, "bill.id").(string), get(t, a, "amount_minor").(float64)
			sum += amount
			if want, ok := paid[id]; !ok || amount != want {
				t.Errorf("%s: %v applied to bill %s, which says %v is paid (known: %v)", c.payment, amount, id, want, ok)
			}
		}
		if sum != c.amount {
			t.Errorf("%s: applied amounts sum to %v, want %v", c.payment, sum, c.amount)
		}
	}
}

// TestPaymentWithACreditNamesItsBillAndCredit joins the captured payment that used a credit to the
// captured bill (DIM-3) and vendor credit (DIM-5) it names. Those two were captured before the payment
// was made, so their balances do not show it, and only the ids and the vendor are compared.
func TestPaymentWithACreditNamesItsBillAndCredit(t *testing.T) {
	mapped := func(resource, name string) interface{} {
		return mapRecord(t, loadTemplate(t, "quickbooks-online/"+resource), readObject(t, resource+"."+name+".input.json"))
	}
	payment, bill, credit := mapped("bill_payment", "vendor-credit"), mapped("bill", "dim-3"), mapped("vendor_credit", "dim-5")
	if got, want := get(t, payment, "applied_to.0.bill"), get(t, bill, "source"); !reflect.DeepEqual(got, want) {
		t.Errorf("the payment names bill %v, want DIM-3, %v", got, want)
	}
	if got, want := get(t, payment, "credits_applied.0.credit"), get(t, credit, "source"); !reflect.DeepEqual(got, want) {
		t.Errorf("the payment names credit %v, want DIM-5, %v", got, want)
	}
	for _, r := range []interface{}{bill, credit} {
		if got, want := get(t, payment, "vendor"), get(t, r, "vendor"); !reflect.DeepEqual(got, want) {
			t.Errorf("the payment's vendor is %v, want %v", got, want)
		}
	}
}

// TestPayablesPassTheRouteContractStep runs each golden input through the two steps a route uses,
// translate and a strict contract holding the canonical schema. The contract sees the mapping's own
// output, not a copy that went through JSON.
func TestPayablesPassTheRouteContractStep(t *testing.T) {
	for key, names := range goldenCases {
		tpl := loadTemplate(t, key)
		store := config.NewContractStore()
		schema := readJSON(t, filepath.Join(schemasDir, tpl.Canonical+".schema.json"))
		spec := config.ContractSpec{ID: tpl.Canonical, Version: "1", Schema: schema, Strict: true}
		if err := store.LoadContracts("r", []config.ContractSpec{spec}); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		contract, err := steps.NewContractStep(store, "r", tpl.Canonical)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		translate, err := steps.NewTranslateStep(tpl.Mapping)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		for _, name := range names {
			msg := engine.NewMessage(readObject(t, tpl.Resource+"."+name+".input.json"), "r", "1")
			out, err := translate.Execute(t.Context(), msg)
			if err != nil {
				t.Errorf("%s %s: %v", key, name, err)
				continue
			}
			if _, err := contract.Execute(t.Context(), out); err != nil {
				t.Errorf("%s %s: %v", key, name, err)
			}
		}
	}
}

// TestPayablesSources pins what each template reads. QuickBooks leaves inactive vendors,
// accounts and items out of a query that does not ask for them, so without the filter one made inactive would
// stay active.
func TestPayablesSources(t *testing.T) {
	want := map[string][2]string{
		"bill":          {"QueryResponse.Bill", "select%20*%20from%20Bill"},
		"vendor_credit": {"QueryResponse.VendorCredit", "select%20*%20from%20VendorCredit"},
		"vendor":        {"QueryResponse.Vendor", "select%20*%20from%20Vendor%20where%20Active%20in%20(true,false)"},
		"bill_payment":  {"QueryResponse.BillPayment", "select%20*%20from%20BillPayment"},
		"account":       {"QueryResponse.Account", "select%20*%20from%20Account%20where%20Active%20in%20(true,false)"},
		"invoice_v2":    {"QueryResponse.Invoice", "select%20*%20from%20Invoice"},
		"credit_memo":   {"QueryResponse.CreditMemo", "select%20*%20from%20CreditMemo"},
		"item":          {"QueryResponse.Item", "select%20*%20from%20Item%20where%20Active%20in%20(true,false)"},
	}
	for resource, w := range want {
		src := loadTemplate(t, "quickbooks-online/"+resource).Source
		if src["type"] != "rest" || src["records_path"] != w[0] || src["id_field"] != "Id" || src["modified_field"] != "MetaData.LastUpdatedTime" {
			t.Errorf("%s: source = %v", resource, src)
		}
		if url, _ := src["url"].(string); !strings.HasSuffix(url, "?query="+w[1]) {
			t.Errorf("%s: url = %q, want the query %q", resource, url, w[1])
		}
	}
}

// contractRecord returns a record that fills every nullable field, so each rule has a value to break.
func contractRecord(t *testing.T, canonical string) object {
	t.Helper()
	ref := func(id string) object { return object{"system": "quickbooks-online", "id": id, "name": "n"} }
	switch canonical {
	case "bill.v1":
		m := readObject(t, "bill.dim-3.golden.json")
		m["payment_terms"], m["contract_reference"], m["preceding_reference"] = "Net 30", "C-1", "INV-1"
		for _, f := range []string{"account", "class", "location", "item"} {
			set(t, m, "lines.0."+f, ref("1"))
		}
		return m
	case "invoice.v2":
		m := readObject(t, "invoice_v2.deposit.golden.json")
		m["order_reference"] = ref("1")
		m["contract_reference"], m["preceding_reference"] = "C-1", "INV-1"
		return m
	case "vendor.v1":
		m := readObject(t, "vendor.computers-by-jenni.golden.json")
		m["default_payment_terms"] = "Net 30"
		return m
	case "account.v1":
		m := readObject(t, "account.accounting.golden.json")
		m["number"] = "6110"
		return m
	case "item.v1":
		return readObject(t, "item.pump.golden.json")
	default:
		m := readObject(t, "bill_payment.two-bills.golden.json")
		credit := object{"system": "quickbooks-online", "id": "154"}
		m["credits_applied"] = []interface{}{object{"credit": credit, "amount_minor": 5000.0}}
		return m
	}
}

// contractRules is what each canonical schema promises, written out apart from the schema.
var contractRules = map[string]struct {
	objects  map[string][]string // path of an object ("" is the record) to its required fields
	strings  []string            // non-empty strings
	text     []string            // strings that may be empty
	dates    []string
	integers []string
	numbers  []string
	booleans []string
	nullable []string
	enums    map[string][]string
	tags     map[string]string // property to EN 16931 id; "lines.x" is a field of a line
}{
	"bill.v1": {
		objects: map[string][]string{
			"": {"source", "type", "number", "status", "issue_date", "currency", "vendor", "lines",
				"subtotal_minor", "tax_minor", "total_minor", "amount_paid_minor", "amount_due_minor"},
			"source":           {"system", "id"},
			"vendor":           {"system", "id", "name"},
			"order_reference":  {"system", "id", "name"},
			"lines.0":          {"description", "quantity", "unit_amount_minor", "amount_minor"},
			"lines.0.account":  {"system", "id", "name"},
			"lines.0.class":    {"system", "id", "name"},
			"lines.0.location": {"system", "id", "name"},
			"lines.0.item":     {"system", "id", "name"},
		},
		strings: []string{"source.system", "source.id", "number", "payment_terms", "contract_reference", "preceding_reference",
			"vendor.system", "vendor.id", "vendor.name", "order_reference.system", "order_reference.id", "order_reference.name"},
		text:  []string{"lines.0.description"},
		dates: []string{"issue_date", "due_date"},
		integers: []string{"lines.0.unit_amount_minor", "lines.0.amount_minor", "subtotal_minor", "tax_minor", "total_minor",
			"amount_paid_minor", "amount_due_minor"},
		numbers: []string{"lines.0.quantity"},
		nullable: []string{"number", "due_date", "payment_terms", "order_reference", "order_reference.name", "contract_reference",
			"preceding_reference", "lines.0.description", "lines.0.quantity", "lines.0.unit_amount_minor",
			"lines.0.account", "lines.0.class", "lines.0.location", "lines.0.item",
			"lines.0.account.name", "lines.0.class.name", "lines.0.location.name", "lines.0.item.name"},
		enums: map[string][]string{
			"type":   {"invoice", "credit_note"},
			"status": {"draft", "open", "partially_paid", "paid", "void", "uncollectible"},
		},
		tags: map[string]string{
			"number": "BT-1", "issue_date": "BT-2", "type": "BT-3", "currency": "BT-5", "due_date": "BT-9",
			"contract_reference": "BT-12", "order_reference": "BT-13", "payment_terms": "BT-20", "preceding_reference": "BT-25",
			"subtotal_minor": "BT-106", "tax_minor": "BT-110", "total_minor": "BT-112", "amount_paid_minor": "BT-113",
			"amount_due_minor": "BT-115", "lines.quantity": "BT-129", "lines.amount_minor": "BT-131", "lines.account": "BT-133",
			"lines.unit_amount_minor": "BT-146", "lines.item": "BT-153", "lines.description": "BT-154",
		},
	},
	"invoice.v2": {
		objects: map[string][]string{
			"": {"source", "type", "number", "status", "issue_date", "currency", "customer", "lines",
				"subtotal_minor", "discount_minor", "tax_minor", "total_minor", "amount_paid_minor", "amount_due_minor"},
			"source":           {"system", "id"},
			"customer":         {"system", "id", "name"},
			"order_reference":  {"system", "id", "name"},
			"lines.0":          {"description", "quantity", "unit_amount_minor", "amount_minor"},
			"lines.0.account":  {"system", "id", "name"},
			"lines.0.class":    {"system", "id", "name"},
			"lines.0.location": {"system", "id", "name"},
			"lines.0.item":     {"system", "id", "name"},
		},
		strings: []string{"source.system", "source.id", "number", "payment_terms", "contract_reference", "preceding_reference",
			"customer.system", "customer.id", "customer.name", "order_reference.system", "order_reference.id", "order_reference.name"},
		text:  []string{"lines.0.description"},
		dates: []string{"issue_date", "due_date"},
		integers: []string{"lines.0.unit_amount_minor", "lines.0.amount_minor", "subtotal_minor", "discount_minor", "tax_minor", "total_minor",
			"amount_paid_minor", "amount_due_minor"},
		numbers: []string{"lines.0.quantity"},
		nullable: []string{"number", "due_date", "payment_terms", "order_reference", "order_reference.name", "contract_reference",
			"preceding_reference", "lines.0.description", "lines.0.quantity", "lines.0.unit_amount_minor",
			"lines.0.account", "lines.0.class", "lines.0.location", "lines.0.item",
			"lines.0.account.name", "lines.0.class.name", "lines.0.location.name", "lines.0.item.name"},
		enums: map[string][]string{
			"type":   {"invoice", "credit_note"},
			"status": {"draft", "open", "partially_paid", "paid", "void", "uncollectible"},
		},
		tags: map[string]string{
			"number": "BT-1", "issue_date": "BT-2", "type": "BT-3", "currency": "BT-5", "due_date": "BT-9",
			"contract_reference": "BT-12", "order_reference": "BT-13", "payment_terms": "BT-20", "preceding_reference": "BT-25",
			"subtotal_minor": "BT-106", "discount_minor": "BT-107", "tax_minor": "BT-110", "total_minor": "BT-112", "amount_paid_minor": "BT-113",
			"amount_due_minor": "BT-115", "lines.quantity": "BT-129", "lines.amount_minor": "BT-131", "lines.account": "BT-133",
			"lines.unit_amount_minor": "BT-146", "lines.item": "BT-153", "lines.description": "BT-154",
		},
	},
	"vendor.v1": {
		objects: map[string][]string{
			"":       {"source", "name", "email", "phone", "active", "default_payment_terms"},
			"source": {"system", "id"},
		},
		strings:  []string{"source.system", "source.id", "name", "email", "phone", "default_payment_terms"},
		booleans: []string{"active"},
		nullable: []string{"email", "phone", "default_payment_terms"},
	},
	"account.v1": {
		objects: map[string][]string{
			"":       {"source", "name", "full_name", "number", "active", "currency", "parent", "source_type", "source_subtype"},
			"source": {"system", "id"},
			"parent": {"system", "id"},
		},
		strings: []string{"source.system", "source.id", "name", "full_name", "number", "parent.system", "parent.id",
			"source_type", "source_subtype"},
		booleans: []string{"active"},
		nullable: []string{"number", "currency", "parent", "source_subtype"},
	},
	"item.v1": {
		objects: map[string][]string{
			"": {"source", "name", "full_name", "active", "parent", "source_type",
				"expense_account", "income_account", "asset_account"},
			"source":          {"system", "id"},
			"parent":          {"system", "id"},
			"expense_account": {"system", "id", "name"},
			"income_account":  {"system", "id", "name"},
			"asset_account":   {"system", "id", "name"},
		},
		strings: []string{"source.system", "source.id", "name", "full_name", "parent.system", "parent.id", "source_type",
			"expense_account.system", "expense_account.id", "expense_account.name",
			"income_account.system", "income_account.id", "income_account.name",
			"asset_account.system", "asset_account.id", "asset_account.name"},
		booleans: []string{"active"},
		nullable: []string{"parent", "expense_account", "income_account", "asset_account",
			"expense_account.name", "income_account.name", "asset_account.name"},
	},
	"bill_payment.v1": {
		objects: map[string][]string{
			"":                         {"source", "status", "date", "currency", "amount_minor", "vendor", "method", "from_account", "applied_to", "credits_applied"},
			"source":                   {"system", "id"},
			"vendor":                   {"system", "id", "name"},
			"from_account":             {"system", "id", "name"},
			"applied_to.0":             {"bill", "amount_minor"},
			"applied_to.0.bill":        {"system", "id"},
			"credits_applied.0":        {"credit", "amount_minor"},
			"credits_applied.0.credit": {"system", "id"},
		},
		strings: []string{"source.system", "source.id", "vendor.system", "vendor.id", "vendor.name", "method",
			"from_account.system", "from_account.id", "from_account.name", "applied_to.0.bill.system", "applied_to.0.bill.id",
			"credits_applied.0.credit.system", "credits_applied.0.credit.id"},
		dates:    []string{"date"},
		integers: []string{"amount_minor", "applied_to.0.amount_minor", "credits_applied.0.amount_minor"},
		nullable: []string{"method", "from_account", "from_account.name"},
		enums:    map[string][]string{"status": {"succeeded", "pending", "failed", "reversed"}},
	},
}

func TestPayablesContracts(t *testing.T) {
	for canonical, rules := range contractRules {
		t.Run(canonical, func(t *testing.T) {
			schema := compileCanonical(t, canonical)
			check := func(ok bool, what string, change func(m object)) {
				t.Helper()
				m := contractRecord(t, canonical)
				change(m)
				if err := validate(t, schema, m); (err == nil) != ok {
					t.Errorf("%s: err = %v, want accepted = %v", what, err, ok)
				}
			}
			put := func(ok bool, path string, value interface{}) {
				t.Helper()
				b, _ := json.Marshal(value)
				check(ok, path+" = "+string(b), func(m object) { set(t, m, path, value) })
			}
			check(true, "the full record", func(object) {})
			for _, notARecord := range []interface{}{"x", []interface{}{}, nil} {
				if err := validate(t, schema, notARecord); err == nil {
					t.Errorf("accepted %v as a record", notARecord)
				}
			}

			nullable := map[string]bool{}
			for _, p := range rules.nullable {
				nullable[p] = true
				put(true, p, nil)
			}
			join := func(path, field string) string { return strings.TrimPrefix(path+"."+field, ".") }
			for path, required := range rules.objects {
				obj := interface{}(contractRecord(t, canonical))
				if path != "" {
					obj = get(t, obj, path)
					put(false, path, "a string")
				}
				isRequired := map[string]bool{}
				for _, f := range required {
					isRequired[f] = true
				}
				for f := range obj.(object) {
					p := join(path, f)
					check(!isRequired[f], "without "+p, func(m object) { remove(t, m, p) })
					if !nullable[p] {
						put(false, p, nil)
					}
				}
				put(false, join(path, "not_in_the_contract"), "x")
			}
			for _, p := range rules.strings {
				put(false, p, "")
				put(false, p, 7)
			}
			for _, p := range rules.text {
				put(true, p, "")
				put(false, p, 7)
			}
			for _, p := range rules.dates {
				for _, bad := range []interface{}{"2026-12-25T00:00:00Z", "on 2026-12-25", "25/12/2026", 20261225} {
					put(false, p, bad)
				}
			}
			for _, p := range rules.integers {
				put(false, p, 1.5)
				put(false, p, "1")
			}
			for _, p := range rules.numbers {
				put(true, p, 1.5)
				put(false, p, "1")
			}
			for _, p := range rules.booleans {
				put(false, p, "true")
			}
			for p, values := range rules.enums {
				for _, v := range values {
					put(true, p, v)
				}
				put(false, p, "bogus")
			}
			if _, ok := contractRecord(t, canonical)["currency"]; ok {
				for _, bad := range []interface{}{"usd", "USDX", "US", 840} {
					put(false, "currency", bad)
				}
			}
			for _, list := range []string{"lines", "applied_to", "credits_applied"} {
				if _, ok := contractRecord(t, canonical)[list]; ok {
					put(false, list, object{})
				}
			}
			if got := tagsOf(t, canonical); !reflect.DeepEqual(got, rules.tags) {
				t.Errorf("x-en16931 tags = %v, want %v", got, rules.tags)
			}
		})
	}
}

// tagsOf reads the x-en16931 tags of a schema's fields and of its lines' fields.
func tagsOf(t *testing.T, canonical string) map[string]string {
	t.Helper()
	root := readJSON(t, filepath.Join(schemasDir, canonical+".schema.json"))
	var tags map[string]string
	read := func(prefix string, props interface{}) {
		for name, p := range props.(object) {
			if tag, ok := p.(object)["x-en16931"].(string); ok {
				if tags == nil {
					tags = map[string]string{}
				}
				tags[prefix+name] = tag
			}
		}
	}
	read("", get(t, root, "properties"))
	if _, ok := get(t, root, "properties").(object)["lines"]; ok {
		read("lines.", get(t, root, "properties.lines.items.properties"))
	}
	return tags
}
