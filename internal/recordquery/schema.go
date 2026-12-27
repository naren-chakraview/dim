// Package recordquery checks a request to filter, group and sum kept records against the record's
// canonical schema, and turns it into a plan. A plan holds only fields the schema has, so nothing a
// caller wrote reaches SQL as text: internal/pgstore runs plans, with every path and value as a parameter.
package recordquery

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/naren-chakraview/dim/schemas"
)

// Error is a request that is refused. Its text is for the caller.
type Error struct{ Msg string }

func (e *Error) Error() string { return e.Msg }

func refusef(format string, args ...any) error { return &Error{Msg: fmt.Sprintf(format, args...)} }

// Kind is what a field holds.
type Kind int

const (
	Text Kind = iota
	Date      // text of the form YYYY-MM-DD
	Number
	Boolean
	Object
	List
)

// Field is a field of a canonical record.
type Field struct {
	Name string   // as a request names it, such as "lines.account.id"
	List string   // the list it is inside, such as "lines"; "" for a field of the document
	Path []string // its keys from the document, or from the list's entry
	Kind Kind

	enum    []string
	pattern *regexp.Regexp
}

// Single reports whether the field holds one value, not an object or a list.
func (f Field) Single() bool { return f.Kind != Object && f.Kind != List }

// money reports whether the field is an amount of money. Every canonical schema names those *_minor.
func (f Field) money() bool { return strings.HasSuffix(f.Name, "_minor") }

// datePattern is how the canonical schemas describe a date.
const datePattern = `^\d{4}-\d{2}-\d{2}$`

type schemaFields map[string]Field

func (s schemaFields) field(name string) (Field, error) {
	f, ok := s[name]
	if !ok {
		return Field{}, refusef("unknown field %q", name)
	}
	return f, nil
}

// node is the part of JSON Schema the canonical schemas use.
type node struct {
	Ref        string          `json:"$ref"`
	Type       string          `json:"type"`
	AnyOf      []node          `json:"anyOf"`
	Enum       []string        `json:"enum"`
	Pattern    string          `json:"pattern"`
	Required   []string        `json:"required"`
	Properties map[string]node `json:"properties"`
	Items      *node           `json:"items"`
	Defs       map[string]node `json:"$defs"`
}

// load reads the fields of a canonical record. The name is looked up in the list of schemas, never used
// as a path.
func load(record string) (schemaFields, error) {
	root, err := parse(record)
	if err != nil {
		return nil, err
	}
	fields := schemaFields{}
	if err := fields.add(root.Defs, root.Properties, "", "", nil); err != nil {
		return nil, fmt.Errorf("canonical schema %s: %w", record, err)
	}
	return fields, nil
}

// parse reads the schema of a canonical record.
func parse(record string) (node, error) {
	if record == "" {
		return node{}, refusef("record is required, such as bill.v1")
	}
	if !schemas.CanonicalIDs()[record] {
		return node{}, refusef("unknown record %q", record)
	}
	raw, _ := schemas.CanonicalSchema(record)
	var root node
	if err := json.Unmarshal(raw, &root); err != nil {
		return node{}, fmt.Errorf("canonical schema %s: %w", record, err)
	}
	return root, nil
}

func (s schemaFields) add(defs, props map[string]node, prefix, list string, path []string) error {
	for key, n := range props {
		name := prefix + key
		n, err := resolve(defs, n)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		f := Field{Name: name, List: list, Path: append(append([]string{}, path...), key)}
		switch {
		case n.Enum != nil:
			f.enum = n.Enum
		case n.Type == "string":
			if n.Pattern == datePattern {
				f.Kind = Date
			} else if n.Pattern != "" {
				if f.pattern, err = regexp.Compile(n.Pattern); err != nil {
					return fmt.Errorf("%s: %w", name, err)
				}
			}
		case n.Type == "integer" || n.Type == "number":
			f.Kind = Number
		case n.Type == "boolean":
			f.Kind = Boolean
		case n.Type == "object":
			f.Kind = Object
			if err := s.add(defs, n.Properties, name+".", list, f.Path); err != nil {
				return err
			}
		case n.Type == "array" && n.Items != nil && list == "" && len(f.Path) == 1:
			f.Kind = List
			item, err := resolve(defs, *n.Items)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			if err := s.add(defs, item.Properties, name+".", name, nil); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%s: a kind of field record queries do not know", name)
		}
		s[name] = f
	}
	return nil
}

// resolve follows a reference, and takes the other half of "this or null".
func resolve(defs map[string]node, n node) (node, error) {
	for range 10 {
		switch {
		case n.Ref != "":
			def, ok := defs[strings.TrimPrefix(n.Ref, "#/$defs/")]
			if !ok {
				return node{}, fmt.Errorf("unknown reference %s", n.Ref)
			}
			n = def
		case len(n.AnyOf) == 2 && n.AnyOf[1].Type == "null":
			n = n.AnyOf[0]
		case n.AnyOf != nil:
			return node{}, fmt.Errorf("anyOf is not a value or null")
		default:
			return n, nil
		}
	}
	return node{}, fmt.Errorf("references do not end")
}
