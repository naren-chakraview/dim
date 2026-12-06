package config

import (
	"encoding/json"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// A key the step does not know is refused when the route loads, naming the key, so a typo is seen.
func TestUnknownStepKeyIsRefusedWithItsName(t *testing.T) {
	_, _, err := LoadRouteConfigBytes(routeWithStep("filter:\n          expr: \"true\"\n          bogus: 1"), "")
	if err == nil {
		t.Fatal("typo in a filter step was accepted and silently dropped")
	}
	if !strings.Contains(err.Error(), "bogus") {
		t.Errorf("error %q does not name the key bogus", err)
	}
}

// A key beside the step's type (outside its body) is refused too.
func TestStrayKeyBesideAStepIsRefused(t *testing.T) {
	_, _, err := LoadRouteConfigBytes(routeWithStep("filter:\n          expr: \"true\"\n        desc: x"), "")
	if err == nil || !strings.Contains(err.Error(), "desc") {
		t.Fatalf("stray key beside a step accepted or unnamed: %v", err)
	}
}

func TestStepWithNoKnownTypeIsRefused(t *testing.T) {
	_, _, err := LoadRouteConfigBytes(routeWithStep("bogus_step:\n          expr: \"true\""), "")
	if err == nil || !strings.Contains(err.Error(), "no known step type") {
		t.Fatalf("unknown step type accepted: %v", err)
	}
}

// desc documents a step and is allowed inside its body, as the examples write it.
func TestDescInsideAStepIsAllowed(t *testing.T) {
	if _, _, err := LoadRouteConfigBytes(routeWithStep("filter:\n          expr: \"true\"\n          desc: documented"), ""); err != nil {
		t.Fatalf("desc refused: %v", err)
	}
}

// The PDP block is extensible on purpose (custom PDP implementations), so its extra keys load.
func TestPDPBlockKeepsItsExtensionKeys(t *testing.T) {
	step := "authorize:\n          mode: pbac\n          pdp:\n            endpoint: http://opa:8181\n            custom_knob: 1"
	if _, _, err := LoadRouteConfigBytes(routeWithStep(step), ""); err != nil {
		t.Fatalf("pdp extension key refused: %v", err)
	}
}

// stepSchemaTypes pairs each step's schema definition with the typed struct it loads into.
var stepSchemaTypes = map[string]string{
	"filter_step":        "filter",
	"translate_step":     "translate",
	"route_step":         "route",
	"wiretap_step":       "wiretap",
	"idempotent_step":    "idempotent",
	"authorize_step":     "authorize",
	"contract_step":      "contract",
	"claim_check_step":   "claim_check",
	"claim_resolve_step": "claim_resolve",
	"function_step":      "function",
	"split_step":         "split",
	"aggregate_step":     "aggregate",
}

// The keys each step's typed struct reads (its yaml tags) must be exactly the keys its schema allows,
// apart from desc, which is documentation. A key added to one side only fails here.
func TestStepSchemasMatchTheKeysTheStructsRead(t *testing.T) {
	raw, err := os.ReadFile("../../schemas/route.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Definitions map[string]struct {
			Properties map[string]struct {
				Properties map[string]json.RawMessage `json:"properties"`
			} `json:"properties"`
		} `json:"definitions"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	structs := map[string]reflect.Type{
		"filter":        reflect.TypeOf(FilterSpec{}),
		"translate":     reflect.TypeOf(TranslateSpec{}),
		"route":         reflect.TypeOf(RouteStepSpec{}),
		"wiretap":       reflect.TypeOf(WiretapSpec{}),
		"idempotent":    reflect.TypeOf(IdempotentSpec{}),
		"authorize":     reflect.TypeOf(AuthorizeSpec{}),
		"contract":      reflect.TypeOf(ContractStepSpec{}),
		"claim_check":   reflect.TypeOf(ClaimCheckSpec{}),
		"claim_resolve": reflect.TypeOf(ClaimResolveSpec{}),
		"function":      reflect.TypeOf(FunctionStepSpec{}),
		"split":         reflect.TypeOf(SplitStepSpec{}),
		"aggregate":     reflect.TypeOf(AggregateStepSpec{}),
	}
	for def, key := range stepSchemaTypes {
		t.Run(def, func(t *testing.T) {
			defn, ok := doc.Definitions[def]
			if !ok {
				t.Fatalf("schema has no definition %s", def)
			}
			inner, ok := defn.Properties[key]
			if !ok {
				t.Fatalf("%s has no %s property", def, key)
			}
			allowed := map[string]bool{}
			for k := range inner.Properties {
				if k != "desc" {
					allowed[k] = true
				}
			}
			read := map[string]bool{}
			typ := structs[key]
			for i := 0; i < typ.NumField(); i++ {
				tag := strings.Split(typ.Field(i).Tag.Get("yaml"), ",")[0]
				if tag == "" || tag == "-" {
					continue
				}
				if strings.Contains(typ.Field(i).Tag.Get("yaml"), "inline") {
					continue
				}
				read[tag] = true
			}
			if d := setDiff(read, allowed); len(d) > 0 {
				t.Errorf("the struct reads %v but the schema does not allow them", d)
			}
			if d := setDiff(allowed, read); len(d) > 0 {
				t.Errorf("the schema allows %v but the struct does not read them", d)
			}
		})
	}
}

func setDiff(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if !b[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// on_deny was parsed but never read, so it is refused rather than accepted with no effect. Denials go
// to the route's error_path.
func TestOnDenyIsRefusedAsAnUnknownKey(t *testing.T) {
	step := "authorize:\n          mode: rbac\n          require_roles: [x]\n          on_deny:\n            target: unauthorized-dlq"
	_, _, err := LoadRouteConfigBytes(routeWithStep(step), "")
	if err == nil || !strings.Contains(err.Error(), "on_deny") {
		t.Fatalf("on_deny accepted or unnamed: %v", err)
	}
}
