package recordquery

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Required is the fields a canonical record must have, from its schema. A record can be kept without one: it
// was kept before routes had to check their records.
type Required struct{ fields []requiredField }

// requiredField is a field of an object: one that must be there, or one that is not but holds some that must.
type requiredField struct {
	key      string
	must     bool
	nullable bool
	list     bool            // inside is about each entry of a list, not about an object
	inside   []requiredField // what the value must have, when there is one
}

// RequiredFields reads the required fields of a canonical record.
func RequiredFields(record string) (*Required, error) {
	root, err := parse(record)
	if err != nil {
		return nil, err
	}
	fields, err := requiredIn(root.Defs, root)
	if err != nil {
		return nil, fmt.Errorf("canonical schema %s: %w", record, err)
	}
	return &Required{fields: fields}, nil
}

func requiredIn(defs map[string]node, object node) ([]requiredField, error) {
	must := map[string]bool{}
	for _, key := range object.Required {
		must[key] = true
	}
	keys := make([]string, 0, len(object.Properties))
	for key := range object.Properties {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var out []requiredField
	for _, key := range keys {
		n := object.Properties[key]
		f := requiredField{key: key, must: must[key], nullable: n.AnyOf != nil} // resolve allows only "this or null"
		n, err := resolve(defs, n)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		if n.Type == "array" && n.Items != nil {
			f.list = true
			if n, err = resolve(defs, *n.Items); err != nil {
				return nil, fmt.Errorf("%s: %w", key, err)
			}
		}
		if f.inside, err = requiredIn(defs, n); err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		if f.must || len(f.inside) > 0 {
			out = append(out, f)
		}
	}
	return out, nil
}

// Path is a JSON path that finds something in a record that is missing a required field, or has null where
// the schema does not allow it. It holds the schema's own names only.
func (r *Required) Path() string { return "$ ? (" + missing(r.fields) + ")" }

func missing(fields []requiredField) string {
	parts := []string{}
	for _, f := range fields {
		key, _ := json.Marshal(f.key)
		at := "@." + string(key)
		if f.must {
			parts = append(parts, "!exists("+at+")")
			if !f.nullable {
				parts = append(parts, at+`.type() == "null"`)
			}
		}
		switch {
		case len(f.inside) == 0:
		case f.list:
			parts = append(parts, "("+at+`.type() == "array" && exists(`+at+"[*] ? ("+missing(f.inside)+")))")
		default:
			parts = append(parts, "("+at+`.type() == "object" && exists(`+at+" ? ("+missing(f.inside)+")))")
		}
	}
	return strings.Join(parts, " || ")
}

// Missing names a required field that a record does not have, such as "lines.amount_minor", or gives "".
func (r *Required) Missing(record any) string { return missingFrom(r.fields, "", record) }

func missingFrom(fields []requiredField, prefix string, value any) string {
	object, _ := value.(map[string]any)
	for _, f := range fields {
		name := prefix + f.key
		v, there := object[f.key]
		if f.must && (!there || v == nil && !f.nullable) {
			return name
		}
		switch v := v.(type) {
		case map[string]any:
			if !f.list {
				if m := missingFrom(f.inside, name+".", v); m != "" {
					return m
				}
			}
		case []any:
			if f.list {
				for _, entry := range v {
					if m := missingFrom(f.inside, name+".", entry); m != "" {
						return m
					}
				}
			}
		}
	}
	return ""
}
