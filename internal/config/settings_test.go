package config

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

// notInVersion is the settings that the route version leaves out, each with the reason. A setting that is
// not here must change the version.
var notInVersion = map[string]string{
	"contracts[].contract_version": "dim works it out when it loads the contract; the management API refuses any other value",
}

// setAt returns a route with one setting at the path set to a value, and everything on the way to it made.
// n picks the value, so that two calls give a route that differs in that setting only.
func setAt(t *testing.T, path string, n int) RouteSpec {
	t.Helper()
	var spec RouteSpec
	var set func(v reflect.Value, rest string)
	set = func(v reflect.Value, rest string) {
		for v.Kind() == reflect.Pointer {
			if v.IsNil() {
				v.Set(reflect.New(v.Type().Elem()))
			}
			v = v.Elem()
		}
		switch {
		case strings.HasPrefix(rest, "[]"):
			v.Set(reflect.MakeSlice(v.Type(), 1, 1))
			set(v.Index(0), rest[2:])
		case strings.HasPrefix(rest, ".*"):
			e := reflect.New(v.Type().Elem()).Elem()
			set(e, rest[2:])
			v.Set(reflect.MakeMap(v.Type()))
			v.SetMapIndex(reflect.ValueOf("a"), e)
		case rest != "":
			for i := 0; i < v.NumField(); i++ {
				name := "." + strings.Split(v.Type().Field(i).Tag.Get("yaml"), ",")[0]
				if after, ok := strings.CutPrefix(rest, name); ok && (after == "" || after[0] == '.' || after[0] == '[') {
					set(v.Field(i), after)
					return
				}
			}
			t.Fatalf("no field for %q in %s", rest, path)
		default:
			switch v.Kind() {
			case reflect.String:
				v.SetString([]string{"", "a", "b"}[n])
			case reflect.Int:
				v.SetInt(int64(n))
			case reflect.Bool:
				v.SetBool(n == 1)
			case reflect.Slice:
				v.Set(reflect.ValueOf([]string{[]string{"", "a", "b"}[n]}))
			case reflect.Interface:
				v.Set(reflect.ValueOf(map[string]interface{}{"n": float64(n)}))
			default:
				t.Fatalf("%s is a %s: teach setAt to set one", path, v.Kind())
			}
		}
	}
	set(reflect.ValueOf(&spec).Elem(), "."+path)
	return spec
}

func versionOf(t *testing.T, spec RouteSpec) string {
	t.Helper()
	v, err := ComputeRouteVersion(&spec)
	if err != nil {
		t.Fatal(err)
	}
	return v.Hash
}

// Every setting changes the version, also one that is added later: the settings come from the struct.
func TestEverySettingChangesTheVersion(t *testing.T) {
	for _, path := range RouteSettings() {
		one, other := setAt(t, path, 1), setAt(t, path, 2)
		if reflect.DeepEqual(one, other) {
			t.Fatalf("%s: the test did not change it", path)
		}
		changed := versionOf(t, one) != versionOf(t, other)
		if _, out := notInVersion[path]; changed == out {
			t.Errorf("%s: changing it changes the version: %v", path, changed)
		}
		if notInVersion[path] != "" {
			continue
		}
		// And setting it at all, where the route had it unset.
		if versionOf(t, one) == versionOf(t, RouteSpec{}) {
			t.Errorf("%s: a route with it has the version of one without", path)
		}
	}
	for path := range notInVersion {
		if !contains(RouteSettings(), path) {
			t.Errorf("notInVersion names %s, which is not a setting", path)
		}
	}
}

// The database keeps a route as JSON. A setting that the JSON leaves out would be hashed and then lost.
func TestEverySettingIsStored(t *testing.T) {
	for _, path := range RouteSettings() {
		spec := setAt(t, path, 1)
		b, err := json.Marshal(spec)
		if err != nil {
			t.Fatal(err)
		}
		var back RouteSpec
		if err := json.Unmarshal(b, &back); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(spec, back) {
			t.Errorf("%s: read back from the database it is %s", path, b)
		}
		if versionOf(t, spec) != versionOf(t, back) {
			t.Errorf("%s: another version once read back", path)
		}
	}
}

// The extension maps are stored and hashed too, although nothing reads them.
func TestExtensionKeysAreStoredAndHashed(t *testing.T) {
	x := map[string]interface{}{"x": "y"}
	for name, spec := range map[string]RouteSpec{
		"step":     {Steps: []StepSpec{{Extra: x}}},
		"contract": {Contracts: []ContractSpec{{Extra: x}}},
		"pdp":      {Steps: []StepSpec{{Authorize: &AuthorizeSpec{PDP: &PDPConfig{Extra: x}}}}},
	} {
		b, _ := json.Marshal(spec)
		var back RouteSpec
		if err := json.Unmarshal(b, &back); err != nil || !reflect.DeepEqual(spec, back) {
			t.Errorf("%s: stored as %s (%v)", name, b, err)
		}
		if !strings.Contains(mustCanonical(t, spec), `"x"`) {
			t.Errorf("%s: not in the version", name)
		}
	}
}

func mustCanonical(t *testing.T, spec RouteSpec) string {
	t.Helper()
	v, err := ComputeRouteVersion(&spec)
	if err != nil {
		t.Fatal(err)
	}
	return v.Canonical
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// Every setting that the route schema describes is one that dim reads. The schema leaves some out (it does
// not describe contracts, for one), so the reverse does not hold.
func TestEverySettingInTheRouteSchemaIsRead(t *testing.T) {
	b, err := os.ReadFile("../../schemas/route.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var root map[string]interface{}
	if err := json.Unmarshal(b, &root); err != nil {
		t.Fatal(err)
	}
	settings := RouteSettings()
	n := 0
	var walk func(node map[string]interface{}, path string)
	walk = func(node map[string]interface{}, path string) {
		if ref, ok := node["$ref"].(string); ok {
			name := ref[strings.LastIndex(ref, "/")+1:]
			walk(root["definitions"].(map[string]interface{})[name].(map[string]interface{}), path)
			return
		}
		if path != "" && contains(settings, path) {
			n++
			return // read whole
		}
		props, _ := node["properties"].(map[string]interface{})
		for name, p := range props {
			walk(p.(map[string]interface{}), strings.TrimPrefix(path+"."+name, "."))
		}
		if items, ok := node["items"].(map[string]interface{}); ok {
			walk(items, path+"[]")
		}
		if values, ok := node["additionalProperties"].(map[string]interface{}); ok {
			walk(values, path+".*")
		}
		one, _ := node["oneOf"].([]interface{})
		for _, o := range one {
			walk(o.(map[string]interface{}), path)
		}
		if props == nil && one == nil && node["items"] == nil && node["additionalProperties"] == nil {
			t.Errorf("the schema has %s, which dim drops", path)
		}
	}
	routes := root["properties"].(map[string]interface{})["routes"].(map[string]interface{})
	walk(routes["additionalProperties"].(map[string]interface{}), "")
	if n < 30 {
		t.Errorf("found only %d settings in the schema: the test does not read it right", n)
	}
}

// RouteSettings passes over a field only when it is one of these. Any other field is a setting.
func TestNoFieldIsPassedOver(t *testing.T) {
	want := map[string]bool{"RouteSpec.RouteVersion": true, "StepSpec.Extra": true, "ContractSpec.Extra": true, "PDPConfig.Extra": true}
	seen := map[reflect.Type]bool{}
	var walk func(rt reflect.Type)
	walk = func(rt reflect.Type) {
		for rt.Kind() == reflect.Pointer || rt.Kind() == reflect.Slice || rt.Kind() == reflect.Map {
			rt = rt.Elem()
		}
		if rt.Kind() != reflect.Struct || seen[rt] {
			return
		}
		seen[rt] = true
		for i := 0; i < rt.NumField(); i++ {
			f := rt.Field(i)
			name, options, _ := strings.Cut(f.Tag.Get("yaml"), ",")
			if (name == "-" || options == "inline") != want[rt.Name()+"."+f.Name] {
				t.Errorf("%s.%s: decide whether it is a setting", rt.Name(), f.Name)
			}
			walk(f.Type)
		}
	}
	walk(reflect.TypeOf(RouteSpec{}))
}

func TestUnreadKeysAreRefusedAtAnyDepth(t *testing.T) {
	const good = `
version: 1
routes:
  r:
    from: in
    auth: {mode: rbac, anything: {here: 1}}
    error_path: {target: errors, retry: {max_attempts: 1}}
    contracts: [{id: c, version: 1.0.0, schema: {whatever: {x: 1}}, registry: null}]
    steps:
      - {filter: {expr: "true", desc: a note}}
      - {route: {expr: "'a'", cases: {any-name: {target: r}}}}
      - {authorize: {mode: pbac, pdp: {endpoint: "http://pdp"}}}
`
	if err := RefuseUnreadKeys([]byte(good)); err != nil {
		t.Fatalf("a route with known keys: %v", err)
	}
	for at, change := range map[string][2]string{
		"error_path.retires":              {"retry: {max_attempts: 1}", "retires: {max_attempts: 1}"},
		"error_path.retry.max_attempt":    {"max_attempts: 1", "max_attempt: 1"},
		"contracts[0].on_violation":       {"registry: null", "on_violation: drop"},
		"contracts[0].registry.uri":       {"registry: null", "registry: {uri: x}"},
		"steps[1].route.cases.any-name.x": {"{target: r}", "{x: r}"},
		"steps[2].authorize.pdp.token":    {`endpoint: "http://pdp"`, `token: x`},
		"form":                            {"from: in", "form: in"},
	} {
		doc := strings.Replace(good, change[0], change[1], 1)
		if doc == good {
			t.Fatalf("%s: nothing changed", at)
		}
		if err := RefuseUnreadKeys([]byte(doc)); err == nil || !strings.Contains(err.Error(), `route "r": unknown key "`+at+`"`) {
			t.Errorf("%s: err = %v", at, err)
		}
	}
}
