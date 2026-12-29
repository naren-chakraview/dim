package templates

import (
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The M11.3 invoice_v2 and credit_memo templates. The golden files prove nine captured documents map as
// intended. The tests here map every document of the captures, compare them with the captured items and
// payments, and cover what no capture shows: each derived case changes a captured record, and says what.

// salesResources is each template with a captured document that has one line, a class, a location and tax.
var salesResources = [][2]string{{"invoice_v2", "deposit"}, {"credit_memo", "unused"}}

type mappedPair struct{ in, out interface{} }

// mapCapture maps every record of a captured query response, keyed by the app's id.
func mapCapture(t *testing.T, resource, list string, want int) map[string]mappedPair {
	t.Helper()
	tpl := loadTemplate(t, "quickbooks-online/"+resource)
	schema := compileCanonical(t, tpl.Canonical)
	out := map[string]mappedPair{}
	for _, in := range get(t, readObject(t, resource+".capture.json"), "QueryResponse."+list).([]interface{}) {
		record := mapRecord(t, tpl, in)
		if err := validate(t, schema, record); err != nil {
			t.Errorf("%s %v is refused: %v", resource, get(t, in, "Id"), err)
			continue
		}
		out[get(t, in, "Id").(string)] = mappedPair{in, record}
	}
	if len(out) != want {
		t.Fatalf("%d %s records accepted, want the %d captured", len(out), resource, want)
	}
	return out
}

func minor(t *testing.T, v interface{}, path string) float64 {
	t.Helper()
	n, ok := get(t, v, path).(float64)
	if !ok {
		t.Fatalf("%s = %v, want a number", path, get(t, v, path))
	}
	return n
}

// TestEveryCapturedInvoiceAndCreditMemoAddsUp checks the arithmetic of all 33 invoices and 3 credit memos,
// and that the totals are QuickBooks' own.
func TestEveryCapturedInvoiceAndCreditMemoAddsUp(t *testing.T) {
	discounts, noLines := map[string]float64{}, []string{}
	for _, c := range []struct {
		resource, list, docType string
		count                   int
	}{{"invoice_v2", "Invoice", "invoice", 33}, {"credit_memo", "CreditMemo", "credit_note", 3}} {
		for _, r := range mapCapture(t, c.resource, c.list, c.count) {
			number := get(t, r.out, "number").(string)
			wantFields(t, r.out, object{"type": c.docType, "number": get(t, r.in, "DocNumber"),
				"total_minor":      math.Round(minor(t, r.in, "TotalAmt") * 100),
				"amount_due_minor": math.Round(minor(t, r.in, "Balance") * 100)})
			subtotal, discount, total := minor(t, r.out, "subtotal_minor"), minor(t, r.out, "discount_minor"), minor(t, r.out, "total_minor")
			if got := subtotal - discount + minor(t, r.out, "tax_minor"); got != total {
				t.Errorf("%s: subtotal less discount plus tax is %v, the total is %v", number, got, total)
			}
			if got := minor(t, r.out, "amount_paid_minor") + minor(t, r.out, "amount_due_minor"); got != total {
				t.Errorf("%s: paid plus due is %v, the total is %v", number, got, total)
			}
			if discount != 0 {
				discounts[number] = discount
			}
			lines := get(t, r.out, "lines").([]interface{})
			if len(lines) == 0 {
				noLines = append(noLines, number)
				continue
			}
			var sum float64
			for _, line := range lines {
				sum += minor(t, line, "amount_minor")
			}
			if sum != subtotal {
				t.Errorf("%s: the lines add up to %v, the subtotal is %v", number, sum, subtotal)
			}
		}
	}
	if want := map[string]float64{"1012": 3050, "1015": 5025}; !reflect.DeepEqual(discounts, want) {
		t.Errorf("discounts = %v, want %v", discounts, want)
	}
	if !reflect.DeepEqual(noLines, []string{"1013"}) {
		t.Errorf("documents with no lines = %v, want 1013", noLines)
	}
}

// TestSalesLineAccountsAreTheLinesOwn: each line's account is the one on the line. The item's current income
// account is another one on 10 of the 63 captured lines, so looking it up there would be wrong.
func TestSalesLineAccountsAreTheLinesOwn(t *testing.T) {
	items := capturedItems(t)
	lines, differ := 0, 0
	for id, r := range mapCapture(t, "invoice_v2", "Invoice", 33) {
		var sales []interface{}
		for _, line := range get(t, r.in, "Line").([]interface{}) {
			if get(t, line, "DetailType") == "SalesItemLineDetail" {
				sales = append(sales, line)
			}
		}
		mapped := get(t, r.out, "lines").([]interface{})
		if len(mapped) != len(sales) {
			t.Fatalf("invoice %s: %d lines, want %d", id, len(mapped), len(sales))
		}
		for i, line := range mapped {
			lines++
			own := get(t, sales[i], "SalesItemLineDetail.ItemAccountRef")
			wantFields(t, line, object{"account": object{"system": "quickbooks-online", "id": get(t, own, "value"), "name": get(t, own, "name")}})
			item, ok := items[get(t, line, "item.id").(string)]
			if !ok {
				t.Fatalf("invoice %s: item %v was not captured", id, get(t, line, "item"))
			}
			if get(t, item, "income_account.id") != get(t, line, "account.id") {
				differ++
			}
		}
	}
	if lines != 63 || differ != 10 {
		t.Errorf("the item's account differs on %d of %d lines, want 10 of 63", differ, lines)
	}
}

// TestCreditMemosAreCreditNotes: positive amounts, no due date, no invoice named, and the part of the credit
// that is used and left.
func TestCreditMemosAreCreditNotes(t *testing.T) {
	want := map[string]object{
		"163": {"status": "open", "amount_paid_minor": 0.0, "amount_due_minor": 3240.0},
		"161": {"status": "paid", "amount_paid_minor": 5400.0, "amount_due_minor": 0.0},
		"73":  {"status": "paid", "amount_paid_minor": 10000.0, "amount_due_minor": 0.0},
	}
	for id, r := range mapCapture(t, "credit_memo", "CreditMemo", 3) {
		wantFields(t, r.out, want[id])
		wantFields(t, r.out, object{"type": "credit_note", "due_date": nil, "preceding_reference": nil})
		for _, field := range []string{"subtotal_minor", "total_minor", "lines.0.amount_minor"} {
			if minor(t, r.out, field) <= 0 {
				t.Errorf("credit memo %s: %s = %v, want it positive", id, field, get(t, r.out, field))
			}
		}
	}
}

// TestAmountPaidIsSettledNotReceived joins the captured payments to the captured invoices. What is paid on an
// invoice is what the payments apply to it, except the deposit on 1039, which has no payment. And payment.v1
// says that more was applied than was received: the known gap in design/canonical-ap-records.md. The
// difference is the credits that were used.
func TestAmountPaidIsSettledNotReceived(t *testing.T) {
	applied := map[string]float64{}
	var received, settled float64
	creditOnly := map[string]float64{}
	for id, r := range mapCapture(t, "payment", "Payment", 18) {
		amount := minor(t, r.out, "amount_minor")
		received += amount
		var sum float64
		for _, a := range get(t, r.out, "applied_to").([]interface{}) {
			applied[get(t, a, "invoice.id").(string)] += minor(t, a, "amount_minor")
			sum += minor(t, a, "amount_minor")
		}
		settled += sum
		if amount == 0 {
			creditOnly[id] = sum
		} else if sum != amount {
			t.Errorf("payment %s: applied %v, received %v", id, sum, amount)
		}
	}
	if want := map[string]float64{"162": 5400, "74": 10000}; !reflect.DeepEqual(creditOnly, want) {
		t.Errorf("payments of 0 that settle an invoice = %v, want %v", creditOnly, want)
	}
	if settled-received != 15400 {
		t.Errorf("applied less received = %v, want the 154.00 of credits used", settled-received)
	}
	var used float64
	for _, r := range mapCapture(t, "credit_memo", "CreditMemo", 3) {
		used += minor(t, r.out, "amount_paid_minor")
	}
	if used != settled-received {
		t.Errorf("credit used = %v, want %v", used, settled-received)
	}
	noPayment := map[string]float64{}
	for id, r := range mapCapture(t, "invoice_v2", "Invoice", 33) {
		if gap := minor(t, r.out, "amount_paid_minor") - applied[id]; gap != 0 {
			noPayment[get(t, r.out, "number").(string)] = gap
		}
	}
	if want := map[string]float64{"1039": 4000}; !reflect.DeepEqual(noPayment, want) {
		t.Errorf("paid with no payment = %v, want the deposit, %v", noPayment, want)
	}
}

// TestInvoiceV2SaysWhatPaidMeans: a consumer reads the schema, so the schema says it.
func TestInvoiceV2SaysWhatPaidMeans(t *testing.T) {
	schema := readJSON(t, filepath.Join(schemasDir, "invoice.v2.schema.json"))
	text := get(t, schema, "properties.amount_paid_minor.description").(string)
	for _, want := range []string{"settled", "not money received", "credits", "deposits", "no payment record"} {
		if !strings.Contains(text, want) {
			t.Errorf("amount_paid_minor does not say %q: %s", want, text)
		}
	}
}

const salesDetail = "Line.0.SalesItemLineDetail"

func addLines(in object, lines ...interface{}) {
	in["Line"] = append(append([]interface{}{}, in["Line"].([]interface{})...), lines...)
}

func discountRow(amount float64) object {
	return object{"Amount": amount, "DetailType": "DiscountLineDetail", "DiscountLineDetail": object{}}
}

// setAmounts makes the document's only line and its subtotal row amount, with no tax and nothing paid.
func setAmounts(t *testing.T, in object, amount float64) {
	set(t, in, "Line.0.Amount", amount)
	set(t, in, "Line.1.Amount", amount)
	in["TxnTaxDetail"] = object{"TotalTax": 0.0}
	in["TotalAmt"], in["Balance"] = amount, amount
}

func TestSalesDerivedCases(t *testing.T) {
	ref := func(id string, name interface{}) object {
		return object{"system": "quickbooks-online", "id": id, "name": name}
	}
	cases := []struct {
		name   string
		change func(t *testing.T, in object)
		want   object
	}{
		{"no number", func(t *testing.T, in object) { remove(t, in, "DocNumber") }, object{"number": nil}},
		{"terms by name", func(t *testing.T, in object) { in["SalesTermRef"] = object{"value": "2", "name": "Net 15"} },
			object{"payment_terms": "Net 15"}},
		{"terms with only an id", func(t *testing.T, in object) { in["SalesTermRef"] = object{"value": "3"} },
			object{"payment_terms": nil}},
		{"no terms", func(_ *testing.T, in object) { delete(in, "SalesTermRef") }, object{"payment_terms": nil}},
		{"the app's currency", func(t *testing.T, in object) { set(t, in, "CurrencyRef.value", "EUR") }, object{"currency": "EUR"}},
		{"no currency is the USD stub", func(t *testing.T, in object) { remove(t, in, "CurrencyRef") }, object{"currency": "USD"}},
		{"an estimate is not the customer's order", func(_ *testing.T, in object) {
			in["LinkedTxn"] = []interface{}{object{"TxnId": "100", "TxnType": "Estimate"}}
		}, object{"order_reference": nil, "contract_reference": nil, "preceding_reference": nil}},

		{"no account on the line", func(t *testing.T, in object) { remove(t, in, salesDetail+".ItemAccountRef") },
			object{"lines.0.account": nil}},
		{"no class", func(t *testing.T, in object) { remove(t, in, salesDetail+".ClassRef") }, object{"lines.0.class": nil}},
		{"no location", func(t *testing.T, in object) { remove(t, in, "DepartmentRef") }, object{"lines.0.location": nil}},
		{"no item", func(t *testing.T, in object) { remove(t, in, salesDetail+".ItemRef") }, object{"lines.0.item": nil}},
		{"references with only an id", func(t *testing.T, in object) {
			for i, f := range []string{"ItemAccountRef", "ClassRef", "ItemRef"} {
				set(t, in, salesDetail+"."+f, object{"value": []string{"7", "8", "9"}[i]})
			}
			set(t, in, "DepartmentRef", object{"value": "1"})
		}, object{"lines.0.account": ref("7", nil), "lines.0.class": ref("8", nil), "lines.0.item": ref("9", nil), "lines.0.location": ref("1", nil)}},
		{"no description, quantity or price", func(t *testing.T, in object) {
			remove(t, in, "Line.0.Description")
			remove(t, in, salesDetail+".Qty")
			remove(t, in, salesDetail+".UnitPrice")
		}, object{"lines.0.description": nil, "lines.0.quantity": nil, "lines.0.unit_amount_minor": nil}},
		{"zero quantity and price are zero, not null", func(t *testing.T, in object) {
			set(t, in, salesDetail+".Qty", 0.0)
			set(t, in, salesDetail+".UnitPrice", 0.0)
		}, object{"lines.0.quantity": 0.0, "lines.0.unit_amount_minor": 0.0}},
		{"a line of text with no amount is not a line", func(_ *testing.T, in object) {
			addLines(in, object{"Description": "Thank you", "DetailType": "DescriptionOnly"})
		}, object{"lines.#": 1.0}},

		{"two discounts are added", func(t *testing.T, in object) {
			setAmounts(t, in, 30)
			addLines(in, discountRow(1.15), discountRow(2))
			in["TotalAmt"], in["Balance"] = 26.85, 26.85
		}, object{"subtotal_minor": 3000.0, "discount_minor": 315.0, "total_minor": 2685.0, "lines.#": 1.0}},
		{"a discount and tax", func(t *testing.T, in object) {
			setAmounts(t, in, 30)
			addLines(in, discountRow(3))
			in["TxnTaxDetail"] = object{"TotalTax": 0.57}
			in["TotalAmt"], in["Balance"] = 27.57, 27.57
		}, object{"discount_minor": 300.0, "tax_minor": 57.0, "total_minor": 2757.0}},
		{"no tax detail", func(t *testing.T, in object) { setAmounts(t, in, 30); remove(t, in, "TxnTaxDetail") },
			object{"tax_minor": 0.0, "total_minor": 3000.0}},
		{"cents survive floating point", func(t *testing.T, in object) {
			setAmounts(t, in, 1.15)
			set(t, in, salesDetail+".UnitPrice", 1.15)
			in["Balance"] = 0.14
		}, object{"lines.0.amount_minor": 115.0, "lines.0.unit_amount_minor": 115.0, "subtotal_minor": 115.0,
			"total_minor": 115.0, "amount_paid_minor": 101.0, "amount_due_minor": 14.0, "status": "partially_paid"}},
		{"nothing left", func(_ *testing.T, in object) { in["Balance"] = 0.0 }, object{"status": "paid", "amount_due_minor": 0.0}},
		{"nothing paid", func(t *testing.T, in object) { in["Balance"] = get(t, in, "TotalAmt") },
			object{"status": "open", "amount_paid_minor": 0.0}},
		{"a subtotal with no lines", func(t *testing.T, in object) {
			set(t, in, "Line", []interface{}{get(t, in, "Line.1")})
		}, object{"lines": []interface{}{}}},
		{"a subtotal and a discount with no lines", func(t *testing.T, in object) {
			setAmounts(t, in, 30)
			set(t, in, "Line", []interface{}{get(t, in, "Line.1"), discountRow(3)})
			in["TotalAmt"], in["Balance"] = 27.0, 27.0
		}, object{"lines": []interface{}{}, "subtotal_minor": 3000.0, "discount_minor": 300.0, "total_minor": 2700.0}},
	}
	for _, r := range salesResources {
		schema := compileCanonical(t, "invoice.v2")
		for _, c := range cases {
			t.Run(r[0]+" "+c.name, func(t *testing.T) {
				got := mapInput(t, r[0], r[1], func(in object) { c.change(t, in) })
				wantFields(t, got, c.want)
				if err := validate(t, schema, got); err != nil {
					t.Error(err)
				}
			})
		}
	}
	// The two templates differ on the due date: an invoice's is the app's, a credit note has none.
	wantFields(t, mapInput(t, "invoice_v2", "deposit", func(in object) { remove(t, in, "DueDate") }), object{"due_date": nil})
	wantFields(t, mapInput(t, "credit_memo", "unused", func(in object) { in["DueDate"] = "2027-01-27" }), object{"due_date": nil})
}

// TestSalesRefuseWhatTheyCannotMap: a record that would be wrong about the money, or that names something it
// cannot identify, fails the contract.
func TestSalesRefuseWhatTheyCannotMap(t *testing.T) {
	broken := object{"name": "no id"}
	bundle := object{"Amount": 5.0, "DetailType": "GroupLineDetail", "GroupLineDetail": object{}}
	cases := []struct {
		name, names string // names is the field the contract must name
		change      func(t *testing.T, in object)
	}{
		{"no balance", "amount_due_minor", func(t *testing.T, in object) { remove(t, in, "Balance") }},
		{"no total", "total_minor", func(t *testing.T, in object) { remove(t, in, "TotalAmt") }},
		{"no subtotal row", "subtotal_minor", func(t *testing.T, in object) { set(t, in, "Line", []interface{}{get(t, in, "Line.0")}) }},
		{"amounts that do not add up to the total", "subtotal_minor", func(t *testing.T, in object) {
			setAmounts(t, in, 30)
			in["TotalAmt"], in["Balance"] = 30.01, 30.01
		}},
		{"lines that do not add up to the subtotal", "subtotal_minor", func(t *testing.T, in object) {
			setAmounts(t, in, 30)
			set(t, in, "Line.0.Amount", 29.99)
		}},
		{"a bundle beside a line", "subtotal_minor", func(t *testing.T, in object) {
			setAmounts(t, in, 30)
			set(t, in, "Line.0.Amount", 25.0)
			addLines(in, bundle)
		}},
		{"only a bundle", "subtotal_minor", func(t *testing.T, in object) {
			setAmounts(t, in, 5)
			set(t, in, "Line.0", bundle)
		}},
		// A line with no amount is still a line: what the subtotal bills is not on a line that is read.
		{"only a bundle with no amount", "subtotal_minor", func(t *testing.T, in object) {
			setAmounts(t, in, 5)
			set(t, in, "Line.0", object{"DetailType": "GroupLineDetail", "GroupLineDetail": object{}})
		}},
		{"only a line of text, and a subtotal", "subtotal_minor", func(t *testing.T, in object) {
			setAmounts(t, in, 5)
			set(t, in, "Line.0", object{"Description": "Thank you", "DetailType": "DescriptionOnly"})
		}},
		{"only a line that does not say its kind", "subtotal_minor", func(t *testing.T, in object) {
			setAmounts(t, in, 5)
			remove(t, in, "Line.0.DetailType")
		}},
		{"an account with no id", "lines/0/account", func(t *testing.T, in object) { set(t, in, salesDetail+".ItemAccountRef", broken) }},
		{"a class with no id", "lines/0/class", func(t *testing.T, in object) { set(t, in, salesDetail+".ClassRef", broken) }},
		{"an item with no id", "lines/0/item", func(t *testing.T, in object) { set(t, in, salesDetail+".ItemRef", broken) }},
		{"a location with no id", "lines/0/location", func(t *testing.T, in object) { set(t, in, "DepartmentRef", broken) }},
		{"no customer", "customer", func(t *testing.T, in object) { remove(t, in, "CustomerRef") }},
	}
	for _, currency := range notTwoDecimals {
		cases = append(cases, struct {
			name, names string
			change      func(t *testing.T, in object)
		}{currency, "currency", func(t *testing.T, in object) { set(t, in, "CurrencyRef.value", currency) }})
	}
	for _, r := range salesResources {
		schema := compileCanonical(t, "invoice.v2")
		for _, c := range cases {
			t.Run(r[0]+" "+c.name, func(t *testing.T) {
				err := validate(t, schema, mapInput(t, r[0], r[1], func(in object) { c.change(t, in) }))
				if err == nil || !strings.Contains(err.Error(), c.names) {
					t.Errorf("err = %v, want a refusal that names %s", err, c.names)
				}
			})
		}
	}
}

// TestPublishedInvoiceMapsToV2: Intuit's published invoice has no account on its lines, only an id for its
// terms, and no currency. What is not sent is null, except the currency, which is the USD stub.
func TestPublishedInvoiceMapsToV2(t *testing.T) {
	out := mapRecord(t, loadTemplate(t, "quickbooks-online/invoice_v2"), readObject(t, "published/invoice.published.json"))
	if err := validate(t, compileCanonical(t, "invoice.v2"), out); err != nil {
		t.Fatal(err)
	}
	wantFields(t, out, object{"number": "1037", "currency": "USD", "payment_terms": nil, "lines.#": 3.0, "lines.0.account": nil,
		"subtotal_minor": 33525.0, "discount_minor": 0.0, "tax_minor": 2682.0, "total_minor": 36207.0, "status": "open"})
}
