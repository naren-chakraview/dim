package config

import (
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// RouteSettings is every setting a route document can hold, as a path such as "steps[].split.expr" or
// "steps[].route.cases.*.target". It is read from RouteSpec, so a field added there is in it. The extension
// maps (Extra) are not settings: nothing reads them.
func RouteSettings() []string {
	var out []string
	var walk func(t reflect.Type, path string)
	walk = func(t reflect.Type, path string) {
		switch t.Kind() {
		case reflect.Pointer:
			walk(t.Elem(), path)
		case reflect.Struct:
			for i := 0; i < t.NumField(); i++ {
				name, options, _ := strings.Cut(t.Field(i).Tag.Get("yaml"), ",")
				if name == "-" || options == "inline" {
					continue
				}
				if name == "" {
					name = strings.ToLower(t.Field(i).Name) // as the YAML package names it
				}
				walk(t.Field(i).Type, strings.TrimPrefix(path+"."+name, "."))
			}
		case reflect.Slice:
			if t.Elem().Kind() == reflect.Struct {
				walk(t.Elem(), path+"[]")
				return
			}
			out = append(out, path)
		case reflect.Map:
			if t.Elem().Kind() == reflect.Struct {
				walk(t.Elem(), path+".*")
				return
			}
			out = append(out, path)
		default:
			out = append(out, path)
		}
	}
	walk(reflect.TypeOf(RouteSpec{}), "")
	sort.Strings(out)
	return out
}

// RefuseUnreadKeys refuses each key inside a route of a document, at any depth, that dim does not read. The
// typed parse drops such a key without a word, so a misspelled setting would be taken for one that is set.
func RefuseUnreadKeys(doc []byte) error {
	var raw struct {
		Routes map[string]interface{} `yaml:"routes"`
	}
	if err := yaml.Unmarshal(doc, &raw); err != nil {
		return fmt.Errorf("failed to parse YAML: %w", err)
	}
	settings, onTheWay := map[string]bool{}, map[string]bool{"": true}
	for _, s := range RouteSettings() {
		settings[s] = true
		for i, c := range s {
			if c == '.' || c == '[' {
				onTheWay[s[:i]] = true
			}
			if c == ']' {
				onTheWay[s[:i+1]] = true
			}
		}
	}
	var errs []error
	// path is the kind of place, as in RouteSettings; at is the place itself, for the error.
	var walk func(route string, v interface{}, path, at string)
	walk = func(route string, v interface{}, path, at string) {
		if settings[path] {
			return // its value is kept whole
		}
		switch v := v.(type) {
		case map[string]interface{}:
			for _, k := range sortedKeys(v) {
				p, a := strings.TrimPrefix(path+"."+k, "."), strings.TrimPrefix(at+"."+k, ".")
				if onTheWay[path+".*"] {
					p = path + ".*"
				}
				if !settings[p] && !onTheWay[p] {
					errs = append(errs, fmt.Errorf("route %q: unknown key %q; check the spelling or remove it", route, a))
					continue
				}
				walk(route, v[k], p, a)
			}
		case []interface{}:
			for i, e := range v {
				walk(route, e, path+"[]", fmt.Sprintf("%s[%d]", at, i))
			}
		}
	}
	for _, name := range sortedKeys(raw.Routes) {
		walk(name, raw.Routes[name], "", "")
	}
	return errors.Join(errs...)
}
