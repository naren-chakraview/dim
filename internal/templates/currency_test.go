package templates

import (
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// The templates that read amounts as decimals multiply them by 100, which is right only for a currency
// with two decimals. Each carries the same list of the ISO 4217 currencies that have another number
// (notTwoDecimals) and refuses them. Stripe already reports whole minor units, so its templates do not
// multiply and have no list.

var (
	timesHundred = regexp.MustCompile(`\*\s*100\b`)
	refusedList  = regexp.MustCompile(`"currency":\s*[\w.]+ in \[([^\]]*)\]\s*\?\s*null\b`)
	currencyCode = regexp.MustCompile(`"([^"]*)"`)
)

// TestEveryTemplateRefusesTheSameCurrencies reads the list out of every template on disk, so a new
// template that multiplies by 100 without the list fails too.
func TestEveryTemplateRefusesTheSameCurrencies(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(templatesDir, "*", "*.template.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	checked := map[string]bool{}
	for _, file := range files {
		rel, err := filepath.Rel(templatesDir, file)
		if err != nil {
			t.Fatal(err)
		}
		key := strings.TrimSuffix(filepath.ToSlash(rel), ".template.yaml")
		mapping := loadTemplate(t, key).Mapping
		if !timesHundred.MatchString(mapping) {
			continue
		}
		checked[key] = true
		m := refusedList.FindStringSubmatch(mapping)
		if m == nil {
			t.Errorf("%s multiplies by 100 but has no list of refused currencies", key)
			continue
		}
		var list []string
		for _, code := range currencyCode.FindAllStringSubmatch(m[1], -1) {
			list = append(list, code[1])
		}
		if !reflect.DeepEqual(list, notTwoDecimals) {
			t.Errorf("%s refuses %v, want the list every template has, %v", key, list, notTwoDecimals)
		}
	}
	for _, key := range []string{
		"quickbooks-online/invoice", "quickbooks-online/payment", "quickbooks-online/bill",
		"quickbooks-online/vendor_credit", "quickbooks-online/bill_payment", "quickbooks-online/invoice_v2",
		"quickbooks-online/credit_memo", "xero/invoice", "xero/payment",
	} {
		if !checked[key] {
			t.Errorf("%s was not checked: no \"* 100\" found in its mapping", key)
		}
	}
}

// TestInvoicesAndPaymentsRefuseCurrenciesWithoutTwoDecimals changes only the currency of each golden
// input. Euros pass, so the currency alone is what is refused. Yen has no decimals and a dinar has three.
func TestInvoicesAndPaymentsRefuseCurrenciesWithoutTwoDecimals(t *testing.T) {
	for key, path := range map[string]string{
		"quickbooks-online/invoice": "CurrencyRef.value",
		"quickbooks-online/payment": "CurrencyRef.value",
		"xero/invoice":              "CurrencyCode",
		"xero/payment":              "Invoice.CurrencyCode",
	} {
		tpl := loadTemplate(t, key)
		schema := compileCanonical(t, tpl.Canonical)
		mapped := func(t *testing.T, currency string) interface{} {
			in := readJSON(t, filepath.Join(templatesDir, tpl.Vendor, "testdata", tpl.Resource+".input.json"))
			get(t, in, path) // the field must be there, or setting it proves nothing
			set(t, in, path, currency)
			return mapRecord(t, tpl, in)
		}
		t.Run(key+" EUR", func(t *testing.T) {
			out := mapped(t, "EUR")
			if err := validate(t, schema, out); err != nil {
				t.Errorf("euros are refused: %v", err)
			}
			if got := get(t, out, "currency"); got != "EUR" {
				t.Errorf("currency = %v, want EUR", got)
			}
		})
		for _, currency := range notTwoDecimals {
			t.Run(key+" "+currency, func(t *testing.T) {
				err := validate(t, schema, mapped(t, currency))
				if err == nil || !strings.Contains(err.Error(), "currency") {
					t.Errorf("err = %v, want a refusal that names currency", err)
				}
			})
		}
	}
}

// TestXeroWithoutACurrencyIsRefused: Xero has no home-currency stub, so a missing currency is not
// filled in.
func TestXeroWithoutACurrencyIsRefused(t *testing.T) {
	for resource, path := range map[string]string{"invoice": "CurrencyCode", "payment": "Invoice.CurrencyCode"} {
		tpl := loadTemplate(t, "xero/"+resource)
		in := readJSON(t, filepath.Join(templatesDir, "xero", "testdata", resource+".input.json"))
		remove(t, in, path)
		err := validate(t, compileCanonical(t, tpl.Canonical), mapRecord(t, tpl, in))
		if err == nil || !strings.Contains(err.Error(), "currency") {
			t.Errorf("%s: err = %v, want a refusal that names currency", resource, err)
		}
	}
}
