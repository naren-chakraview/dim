package templates

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/steps"
)

// Xero returns supplier bills from the same endpoint as customer invoices, and every kind of payment from
// one endpoint. The templates ask for sales only, and their mappings refuse anything else that arrives.
// The types are all those in Xero's published API description, xero_accounting.yaml.
var xeroSales = map[string]struct {
	field, sales, refusal string
	others                []string
}{
	"xero/invoice": {"Type", "ACCREC", "not a customer invoice", []string{
		"ACCPAY", "ACCPAYCREDIT", "APOVERPAYMENT", "APPREPAYMENT", "ACCRECCREDIT", "AROVERPAYMENT", "ARPREPAYMENT"}},
	"xero/payment": {"PaymentType", "ACCRECPAYMENT", "not a payment of a customer invoice", []string{
		"ACCPAYPAYMENT", "ARCREDITPAYMENT", "APCREDITPAYMENT", "AROVERPAYMENTPAYMENT", "ARPREPAYMENTPAYMENT",
		"APPREPAYMENTPAYMENT", "APOVERPAYMENTPAYMENT"}},
}

func TestXeroSourcesAskOnlyForSales(t *testing.T) {
	for key, c := range xeroSales {
		query, _ := loadTemplate(t, key).Source["query"].(map[string]interface{})
		if want := c.field + `=="` + c.sales + `"`; query["where"] != want {
			t.Errorf("%s: query.where = %v, want %s", key, query["where"], want)
		}
	}
}

// TestXeroMappingsRefuseEveryOtherType changes only the type of each golden input. The mapping itself
// refuses, so a route without a contract refuses too, and the refusal is not one that dim would retry.
func TestXeroMappingsRefuseEveryOtherType(t *testing.T) {
	for key, c := range xeroSales {
		tpl := loadTemplate(t, key)
		step, err := steps.NewTranslateStep(tpl.Mapping)
		if err != nil {
			t.Fatal(err)
		}
		run := func(change func(in object)) (*engine.Message, error) {
			in := readJSON(t, filepath.Join(templatesDir, "xero", "testdata", tpl.Resource+".input.json")).(object)
			get(t, in, c.field) // the field must be there, or changing it proves nothing
			change(in)
			return step.Execute(t.Context(), engine.NewMessage(in, "r", "1"))
		}
		out, err := run(func(in object) { in[c.field] = c.sales })
		if err != nil {
			t.Fatalf("%s: %s is refused: %v", key, c.sales, err)
		}
		golden := readJSON(t, filepath.Join(templatesDir, "xero", "testdata", tpl.Resource+".golden.json"))
		if !reflect.DeepEqual(normalize(t, out.Body), golden) {
			t.Errorf("%s: %s does not give the golden record", key, c.sales)
		}

		refused := func(name string, change func(in object)) {
			t.Run(key+" "+name, func(t *testing.T) {
				out, err := run(change)
				if err == nil {
					t.Fatalf("mapped to %v, want a refusal", out.Body)
				}
				if !strings.Contains(err.Error(), c.refusal) {
					t.Errorf("err = %v, want it to say %q", err, c.refusal)
				}
				if class := engine.ClassifyError(err); class != engine.ErrorTypePermanent {
					t.Errorf("the refusal is %v, want permanent", class)
				}
			})
		}
		for _, other := range c.others {
			refused(other, func(in object) { in[c.field] = other })
		}
		refused("a type dim does not know", func(in object) { in[c.field] = "NEWTYPE timeout" })
		refused("the sales type in lower case", func(in object) { in[c.field] = strings.ToLower(c.sales) })
		refused("a null type", func(in object) { in[c.field] = nil })
		refused("no type", func(in object) { delete(in, c.field) })
	}
}
