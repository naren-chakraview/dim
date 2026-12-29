package templates

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/steps"
	"github.com/santhosh-tekuri/jsonschema/v5"
	"gopkg.in/yaml.v3"
)

const (
	templatesDir = "../../templates"
	schemasDir   = "../../schemas/canonical"
)

// required is the coverage the M7.4 acceptance criteria name: QuickBooks Online and Xero
// (invoices, payments, customers) and Stripe (payments, invoices), the payables M11.1 adds, the accounts M11.2 adds, the items M11.6 adds, and the
// invoices and credit memos M11.3 adds.
var required = []string{
	"quickbooks-online/invoice",
	"quickbooks-online/payment",
	"quickbooks-online/customer",
	"quickbooks-online/bill",
	"quickbooks-online/vendor_credit",
	"quickbooks-online/vendor",
	"quickbooks-online/bill_payment",
	"quickbooks-online/account",
	"quickbooks-online/item",
	"quickbooks-online/invoice_v2",
	"quickbooks-online/credit_memo",
	"xero/invoice",
	"xero/payment",
	"xero/customer",
	"stripe/payment",
	"stripe/invoice",
}

// goldenCases names the golden files of templates that have more than one: <resource>.<case>.input.json
// and <resource>.<case>.golden.json. A template not listed has one pair, <resource>.input.json and
// <resource>.golden.json.
var goldenCases = map[string][]string{
	"quickbooks-online/bill":          {"dim-1", "dim-2", "dim-3", "dim-4", "dim-6", "dim-7", "sub-account", "items-only"},
	"quickbooks-online/vendor_credit": {"dim-5"},
	"quickbooks-online/vendor":        {"computers-by-jenni", "bobs-burger-joint"},
	"quickbooks-online/bill_payment":  {"two-bills", "credit-card", "check", "vendor-credit"},
	"quickbooks-online/account": {"office-expenses", "accounting", "installation-income", "installation-expense",
		"prepaid-expenses-inactive", "repair-maintenance-inactive"},
	"quickbooks-online/item": {"rock-fountain", "computer-repair", "design", "gooble", "throwaway-inactive", "pump", "pumps-category"},
	"quickbooks-online/invoice_v2": {"credit-applied", "deposit", "discount-10-percent", "discount-5-percent",
		"no-quantity", "no-lines"},
	"quickbooks-online/credit_memo": {"unused", "used", "no-class"},
}

type template = Template

func loadTemplate(t *testing.T, key string) template {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(templatesDir, key+".template.yaml"))
	if err != nil {
		t.Fatalf("read template %s: %v", key, err)
	}
	var tpl template
	if err := yaml.Unmarshal(data, &tpl); err != nil {
		t.Fatalf("parse template %s: %v", key, err)
	}
	return tpl
}

// compileCanonical loads a canonical schema such as "invoice.v1".
func compileCanonical(t *testing.T, name string) *jsonschema.Schema {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(schemasDir, name+".schema.json"))
	if err != nil {
		t.Fatalf("read canonical schema %s: %v", name, err)
	}
	schema, err := jsonschema.CompileString("", string(data))
	if err != nil {
		t.Fatalf("compile canonical schema %s: %v", name, err)
	}
	return schema
}

func readJSON(t *testing.T, path string) interface{} {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return v
}

// normalize round-trips a value through JSON so Go-side types from the expression engine
// compare equal to what a file decodes to.
func normalize(t *testing.T, v interface{}) interface{} {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var out interface{}
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return out
}

// mapRecord runs a template's JSONata mapping through the same translate step a route uses.
func mapRecord(t *testing.T, tpl template, input interface{}) interface{} {
	t.Helper()
	step, err := steps.NewTranslateStep(tpl.Mapping)
	if err != nil {
		t.Fatalf("%s/%s: mapping does not compile: %v", tpl.Vendor, tpl.Resource, err)
	}
	out, err := step.Execute(context.Background(), engine.NewMessage(input, "template-test", "1"))
	if err != nil {
		t.Fatalf("%s/%s: mapping failed: %v", tpl.Vendor, tpl.Resource, err)
	}
	return normalize(t, out.Body)
}

func validate(t *testing.T, schema *jsonschema.Schema, record interface{}) error {
	t.Helper()
	return schema.Validate(normalize(t, record))
}

func TestRequiredVendorTemplatesExist(t *testing.T) {
	for _, key := range required {
		if _, err := os.Stat(filepath.Join(templatesDir, key+".template.yaml")); err != nil {
			t.Errorf("missing template %s: %v", key, err)
		}
	}
}

func TestTemplatesDeclareSecretAuthAndCanonicalTarget(t *testing.T) {
	for _, key := range required {
		tpl := loadTemplate(t, key)
		parts := strings.SplitN(key, "/", 2)
		if tpl.Vendor != parts[0] || tpl.Resource != parts[1] {
			t.Errorf("%s: declares vendor %q resource %q", key, tpl.Vendor, tpl.Resource)
		}
		if tpl.Template != 1 {
			t.Errorf("%s: template format version = %d, want 1", key, tpl.Template)
		}
		if err := validateAuth(tpl.Auth); err != nil {
			t.Errorf("%s: %v", key, err)
		}
		if tpl.Source == nil {
			t.Errorf("%s: no source config", key)
		}
		compileCanonical(t, tpl.Canonical)
	}
}

func TestAuthRuleRejectsLiteralCredentials(t *testing.T) {
	cases := []struct {
		name string
		auth map[string]interface{}
		ok   bool
	}{
		{"secret bearer", map[string]interface{}{"bearer": "${SECRET:stripe-api-key}"}, true},
		{"literal bearer", map[string]interface{}{"bearer": "sk_live_abc123"}, false},
		{"secret broker", map[string]interface{}{"broker": map[string]interface{}{"connection": "xero", "credential": "${SECRET:dim-instance-credential}"}}, true},
		{"literal broker credential", map[string]interface{}{"broker": map[string]interface{}{"connection": "xero", "credential": "abc"}}, false},
		{"broker without connection", map[string]interface{}{"broker": map[string]interface{}{"credential": "${SECRET:c}"}}, false},
		{"both", map[string]interface{}{"bearer": "${SECRET:a}", "broker": map[string]interface{}{"connection": "x", "credential": "${SECRET:c}"}}, false},
		{"neither", map[string]interface{}{}, false},
	}
	for _, c := range cases {
		err := validateAuth(c.auth)
		if (err == nil) != c.ok {
			t.Errorf("%s: err = %v, want ok=%v", c.name, err, c.ok)
		}
	}
}

// TestEveryMappingReproducesItsGolden runs each template's mapping on its scrubbed input and
// compares the result to the golden file, then validates both against the canonical schema.
func TestEveryMappingReproducesItsGolden(t *testing.T) {
	for _, key := range required {
		names := []string{""}
		if cases, ok := goldenCases[key]; ok {
			names = names[:0]
			for _, c := range cases {
				names = append(names, "."+c)
			}
		}
		for _, name := range names {
			t.Run(strings.ReplaceAll(key, "/", "_")+name, func(t *testing.T) {
				checkGolden(t, loadTemplate(t, key), name)
			})
		}
	}
}

func checkGolden(t *testing.T, tpl template, name string) {
	t.Helper()
	schema := compileCanonical(t, tpl.Canonical)
	base := filepath.Join(templatesDir, tpl.Vendor, "testdata", tpl.Resource+name)
	input := readJSON(t, base+".input.json")
	golden := readJSON(t, base+".golden.json")

	got := mapRecord(t, tpl, input)
	if !reflect.DeepEqual(got, golden) {
		gb, _ := json.MarshalIndent(got, "", "  ")
		wb, _ := json.MarshalIndent(golden, "", "  ")
		t.Errorf("mapping output differs from golden\n--- got\n%s\n--- want\n%s", gb, wb)
	}
	if err := validate(t, schema, got); err != nil {
		t.Errorf("mapped record fails %s: %v", tpl.Canonical, err)
	}
	if err := validate(t, schema, golden); err != nil {
		t.Errorf("golden record fails %s: %v", tpl.Canonical, err)
	}
}

// TestQuickBooksAndXeroInvoicesAgree proves the same business facts produce the same standard
// Invoice. Vendor identity (source, and the customer's system and id) differs by design and is
// removed before comparison; everything else, including money, must match exactly.
func TestQuickBooksAndXeroInvoicesAgree(t *testing.T) {
	qbo := loadTemplate(t, "quickbooks-online/invoice")
	xero := loadTemplate(t, "xero/invoice")
	qboOut := mapRecord(t, qbo, readJSON(t, filepath.Join(templatesDir, "quickbooks-online", "testdata", "invoice.input.json")))
	xeroOut := mapRecord(t, xero, readJSON(t, filepath.Join(templatesDir, "xero", "testdata", "invoice.input.json")))

	q, x := qboOut.(map[string]interface{}), xeroOut.(map[string]interface{})
	if q["source"].(map[string]interface{})["system"] == x["source"].(map[string]interface{})["system"] {
		t.Fatalf("both mappings report the same source system; identity is not being carried")
	}
	strip := func(m map[string]interface{}) map[string]interface{} {
		out := map[string]interface{}{}
		for k, v := range m {
			if k == "source" || k == "customer" {
				continue
			}
			out[k] = v
		}
		// Name is business content; system and id are identity.
		c := m["customer"].(map[string]interface{})
		out["customer_name"] = c["name"]
		return out
	}
	if !reflect.DeepEqual(strip(q), strip(x)) {
		qb, _ := json.MarshalIndent(strip(q), "", "  ")
		xb, _ := json.MarshalIndent(strip(x), "", "  ")
		t.Errorf("QuickBooks and Xero invoices for the same facts differ\n--- quickbooks\n%s\n--- xero\n%s", qb, xb)
	}
}

// TestContractRejectsDriftedRecords shows the canonical schema is not vacuous: a record that
// breaks any standard rule fails validation.
func TestContractRejectsDriftedRecords(t *testing.T) {
	schema := compileCanonical(t, "invoice.v1")
	golden := readJSON(t, filepath.Join(templatesDir, "quickbooks-online", "testdata", "invoice.golden.json")).(map[string]interface{})

	clone := func() map[string]interface{} {
		data, _ := json.Marshal(golden)
		var m map[string]interface{}
		_ = json.Unmarshal(data, &m)
		return m
	}
	cases := map[string]func(m map[string]interface{}){
		"unknown status":    func(m map[string]interface{}) { m["status"] = "bogus" },
		"fractional money":  func(m map[string]interface{}) { m["total_minor"] = 1704.45 },
		"missing source id": func(m map[string]interface{}) { m["source"] = map[string]interface{}{"system": "quickbooks-online"} },
		"bad currency":      func(m map[string]interface{}) { m["currency"] = "usd" },
		"unexpected field":  func(m map[string]interface{}) { m["vendor_note"] = "x" },
		"line without unit cost": func(m map[string]interface{}) {
			delete(m["lines"].([]interface{})[0].(map[string]interface{}), "unit_amount_minor")
		},
	}
	for name, mutate := range cases {
		m := clone()
		mutate(m)
		if err := schema.Validate(m); err == nil {
			t.Errorf("%s: drifted record passed the contract", name)
		}
	}
	if err := schema.Validate(clone()); err != nil {
		t.Fatalf("unmodified golden fails the contract: %v", err)
	}
}
