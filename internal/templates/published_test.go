package templates

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// jsonEqual compares two values by their JSON encoding, so numeric and map types from the mapping
// engine compare the way the canonical record would serialise them.
func jsonEqual(a, b interface{}) bool {
	ja, errA := json.Marshal(a)
	jb, errB := json.Marshal(b)
	return errA == nil && errB == nil && string(ja) == string(jb)
}

// publishedCase maps one vendor-published example record through its template and checks the
// canonical output. The samples are the vendor's own documentation or OpenAPI examples, not sandbox
// captures, so they are labelled unverified in testdata/published/README.md. They prove field names
// and shapes; their amounts are mostly zero, so amount arithmetic is covered by the derived cases.
type publishedCase struct {
	name      string
	template  string // key under templates/, e.g. "xero/invoice"
	canonical string // e.g. "invoice.v1"
	sample    string // path under templates/, relative to the template's vendor directory
	record    map[string]interface{}
	want      map[string]interface{} // subset of the canonical output that must hold
}

func publishedCases(t *testing.T) []publishedCase {
	t.Helper()
	load := func(rel string) map[string]interface{} {
		t.Helper()
		v := readJSON(t, filepath.Join(templatesDir, rel))
		m, ok := v.(map[string]interface{})
		if !ok {
			t.Fatalf("%s: not a JSON object", rel)
		}
		return m
	}
	return []publishedCase{
		{
			name:      "xero invoice (published, VOIDED, zero amounts)",
			template:  "xero/invoice",
			canonical: "invoice.v1",
			record:    load("xero/testdata/published/invoice.published.json"),
			// DateString is the organisation-local YYYY-MM-DD; Date is a Microsoft /Date(ms)/ string.
			want: map[string]interface{}{
				"issue_date": "2018-10-20",
				"due_date":   "2018-12-30",
				"status":     "void",
				"currency":   "NZD",
			},
		},
		{
			name:      "xero payment (published, ACCRECPAYMENT)",
			template:  "xero/payment",
			canonical: "payment.v1",
			record:    load("xero/testdata/published/payment.published.json"),
			// Date is /Date(1543449600000+0000)/, which is 2018-11-29 UTC.
			want: map[string]interface{}{
				"date":         "2018-11-29",
				"status":       "succeeded",
				"currency":     "NZD",
				"amount_minor": float64(4600),
			},
		},
		{
			name:      "xero contact as customer (published)",
			template:  "xero/customer",
			canonical: "customer.v1",
			record:    load("xero/testdata/published/customer.published.json"),
			want: map[string]interface{}{
				"name":  "Katherine Warren",
				"email": "kat.warren@clampett.com",
			},
		},
		{
			name:      "stripe invoice (published docs example, draft, zero amounts)",
			template:  "stripe/invoice",
			canonical: "invoice.v1",
			record:    load("stripe/testdata/published/invoice.published.json"),
			want: map[string]interface{}{
				"status":     "draft",
				"issue_date": "2023-04-04",
				"currency":   "USD",
				"customer":   map[string]interface{}{"system": "stripe", "id": "cus_NeZwdNtLEOXuvB", "name": "Jenny Rosen"},
			},
		},
		{
			// DERIVED: the published invoice has total_taxes: []. This adds one tax line to check that
			// tax is read from total_taxes, which is where Stripe reports it. The top-level "tax" key
			// does not exist on an invoice object.
			name:      "stripe invoice with tax (derived from the published example)",
			template:  "stripe/invoice",
			canonical: "invoice.v1",
			record: withFields(load("stripe/testdata/published/invoice.published.json"), map[string]interface{}{
				"subtotal":   float64(1000),
				"total":      float64(1500),
				"amount_due": float64(1500),
				"total_taxes": []interface{}{
					map[string]interface{}{"amount": float64(500), "tax_behavior": "exclusive"},
				},
			}),
			want: map[string]interface{}{
				"subtotal_minor": float64(1000),
				"tax_minor":      float64(500),
				"total_minor":    float64(1500),
			},
		},

		{
			name:      "quickbooks invoice (published Intuit docs sample, as published)",
			template:  "quickbooks-online/invoice",
			canonical: "invoice.v1",
			record:    load("quickbooks-online/testdata/published/invoice.published.json"),
			// The published sample has no CurrencyRef. The template falls back to the USD stub, so the
			// mapping cannot supply one without inventing it. A tenant's home currency has to come from
			// the route; see the ruling in the PR.
			want: map[string]interface{}{"currency": "USD", "status": "open"},
		},
		{
			// DERIVED: a real CurrencyRef (EUR) must win over the USD stub.
			name:      "quickbooks invoice (derived: CurrencyRef EUR overrides the USD stub)",
			template:  "quickbooks-online/invoice",
			canonical: "invoice.v1",
			record: withFields(load("quickbooks-online/testdata/published/invoice.published.json"), map[string]interface{}{
				"CurrencyRef": map[string]interface{}{"value": "EUR"},
			}),
			want: map[string]interface{}{
				"number":           "1037",
				"currency":         "EUR",
				"status":           "open",
				"issue_date":       "2014-09-19",
				"due_date":         "2014-10-19",
				"customer":         map[string]interface{}{"system": "quickbooks-online", "id": "24", "name": "Sonnenschein Family Store"},
				"subtotal_minor":   float64(33525),
				"tax_minor":        float64(2682),
				"total_minor":      float64(36207),
				"amount_due_minor": float64(36207),
			},
		},
		{
			name:      "quickbooks payment (published Intuit docs sample, as published)",
			template:  "quickbooks-online/payment",
			canonical: "payment.v1",
			record:    load("quickbooks-online/testdata/published/payment.published.json"),
			want:      map[string]interface{}{"currency": "USD", "status": "succeeded"},
		},
		{
			// DERIVED: a real CurrencyRef (EUR) must win over the USD stub.
			name:      "quickbooks payment (derived: CurrencyRef EUR overrides the USD stub)",
			template:  "quickbooks-online/payment",
			canonical: "payment.v1",
			record: withFields(load("quickbooks-online/testdata/published/payment.published.json"), map[string]interface{}{
				"CurrencyRef": map[string]interface{}{"value": "EUR"},
			}),
			want: map[string]interface{}{
				"date":         "2015-01-16",
				"status":       "succeeded",
				"currency":     "EUR",
				"amount_minor": float64(6500),
				"customer":     map[string]interface{}{"system": "quickbooks-online", "id": "20", "name": "Red Rock Diner"},
			},
		},
		{
			name:      "quickbooks customer (published Intuit docs sample)",
			template:  "quickbooks-online/customer",
			canonical: "customer.v1",
			record:    load("quickbooks-online/testdata/published/customer.published.json"),
			want: map[string]interface{}{
				"name":  "Bill's Windsurf Shop",
				"email": "Surf@Intuit.com",
				"phone": "(415) 444-6538",
			},
		},
		{
			name:      "quickbooks bill (published Intuit docs sample, paid, no DocNumber)",
			template:  "quickbooks-online/bill",
			canonical: "bill.v1",
			record:    load("quickbooks-online/testdata/published/bill.published.json"),
			want: map[string]interface{}{
				"type":              "invoice",
				"number":            nil,
				"status":            "paid",
				"issue_date":        "2014-11-06",
				"due_date":          "2014-12-06",
				"payment_terms":     nil,
				"order_reference":   nil,
				"vendor":            map[string]interface{}{"system": "quickbooks-online", "id": "46", "name": "Norton Lumber and Building Materials"},
				"total_minor":       float64(10355),
				"amount_paid_minor": float64(10355),
				"amount_due_minor":  float64(0),
			},
		},
		{
			// DERIVED: the published vendor credit has no Balance, so as published the contract refuses
			// it (TestPublishedVendorCreditWithoutBalanceIsRefused). This adds the Balance.
			name:      "quickbooks vendor credit (derived: Balance added)",
			template:  "quickbooks-online/vendor_credit",
			canonical: "bill.v1",
			record: withFields(load("quickbooks-online/testdata/published/vendor_credit.published.json"), map[string]interface{}{
				"Balance": float64(90),
			}),
			want: map[string]interface{}{
				"type":             "credit_note",
				"number":           nil,
				"status":           "open",
				"currency":         "USD",
				"total_minor":      float64(9000),
				"amount_due_minor": float64(9000),
			},
		},
		{
			name:      "quickbooks vendor (published Intuit docs sample)",
			template:  "quickbooks-online/vendor",
			canonical: "vendor.v1",
			record:    load("quickbooks-online/testdata/published/vendor.published.json"),
			want: map[string]interface{}{
				"name":                  "Books by Bessie",
				"email":                 "Books@Intuit.com",
				"phone":                 "(650) 555-7745",
				"active":                true,
				"default_payment_terms": nil,
			},
		},
		{
			name:      "quickbooks bill payment (published Intuit docs sample, by check, no CurrencyRef)",
			template:  "quickbooks-online/bill_payment",
			canonical: "bill_payment.v1",
			record:    load("quickbooks-online/testdata/published/bill_payment.published.json"),
			want: map[string]interface{}{
				"date":         "2015-07-14",
				"currency":     "USD",
				"amount_minor": float64(20000),
				"method":       "Check",
				"from_account": map[string]interface{}{"system": "quickbooks-online", "id": "35", "name": "Checking"},
			},
		},
		{
			name:      "stripe charge (published docs example, succeeded)",
			template:  "stripe/payment",
			canonical: "payment.v1",
			record:    load("stripe/testdata/published/charge.published.json"),
			want: map[string]interface{}{
				"date":         "2023-03-17",
				"status":       "succeeded",
				"currency":     "USD",
				"amount_minor": float64(1099),
			},
		},
	}
}

func withFields(m map[string]interface{}, extra map[string]interface{}) map[string]interface{} {
	for k, v := range extra {
		m[k] = v
	}
	return m
}

// TestPublishedSamplesMapToCanonical is the M7.4 follow-up: the synthetic inputs were replaced in
// their place by the vendors' published examples, and each mapping must still produce a valid
// standard record with the values the sample implies.
func TestPublishedSamplesMapToCanonical(t *testing.T) {
	for _, c := range publishedCases(t) {
		c := c
		t.Run(c.name, func(t *testing.T) {
			tpl := loadTemplate(t, c.template)
			schema := compileCanonical(t, c.canonical)
			out, ok := mapRecord(t, tpl, c.record).(map[string]interface{})
			if !ok {
				t.Fatalf("mapping did not produce an object")
			}
			err := validate(t, schema, out)
			if err != nil {
				t.Fatalf("canonical %s rejects the mapped output: %v\noutput: %v", c.canonical, err, out)
			}
			for key, want := range c.want {
				got := out[key]
				if !jsonEqual(got, want) {
					t.Errorf("%s = %v, want %v", key, got, want)
				}
			}
		})
	}
}

// TestPublishedVendorCreditWithoutBalanceIsRefused: Intuit's published vendor credit has no Balance,
// so what is left of the credit is unknown. The contract refuses it rather than taking a guess.
func TestPublishedVendorCreditWithoutBalanceIsRefused(t *testing.T) {
	in := readJSON(t, filepath.Join(templatesDir, "quickbooks-online/testdata/published/vendor_credit.published.json"))
	out := mapRecord(t, loadTemplate(t, "quickbooks-online/vendor_credit"), in)
	err := validate(t, compileCanonical(t, "bill.v1"), out)
	if err == nil || !strings.Contains(err.Error(), "amount_due_minor") {
		t.Errorf("err = %v, want a refusal that names amount_due_minor", err)
	}
}
