package schemas

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// validTag matches EN 16931 business-term or business-group ids: BT-n or BG-n.
var validTag = regexp.MustCompile(`^B[TG]-[0-9]+$`)

// schemaPath resolves to schemas/canonical/ relative to this file.
func schemaPath(t *testing.T) string {
	t.Helper()
	// schemas/schemas.go is in the schemas package, so the directory is "schemas/".
	// Walk up to the repo root, then into schemas/canonical/.
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		entry, err := os.Stat(filepath.Join(dir, "schemas", "canonical"))
		if err == nil && entry.IsDir() {
			return filepath.Join(dir, "schemas", "canonical")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("cannot find schemas/canonical/")
		}
		dir = parent
	}
}

// collectTags walks a JSON value and returns all x-en16931 string values,
// keyed by their JSON path, plus any errors for non-string tag values.
func collectTags(data interface{}, path string) (map[string]string, []string) {
	switch v := data.(type) {
	case map[string]interface{}:
		out := map[string]string{}
		var errs []string
		for k, val := range v {
			childPath := path + "." + k
			if k == "x-en16931" {
				if s, ok := val.(string); ok {
					out[path] = s
				} else {
					errs = append(errs, fmt.Sprintf("x-en16931 at %s is not a string", path))
				}
			}
			sub, subErrs := collectTags(val, childPath)
			errs = append(errs, subErrs...)
			for p, t := range sub {
				out[p] = t
			}
		}
		return out, errs
	case []interface{}:
		out := map[string]string{}
		var errs []string
		for i, val := range v {
			childPath := path + "[" + itoa(i) + "]"
			sub, subErrs := collectTags(val, childPath)
			errs = append(errs, subErrs...)
			for p, t := range sub {
				out[p] = t
			}
		}
		return out, errs
	default:
		return nil, nil
	}
}

func itoa(i int) string {
	if i < 10 {
		return "0" + string(rune('0'+i))
	}
	return string(rune('0'+i/10)) + string(rune('0'+i%10))
}

func TestEN16931TagConformance(t *testing.T) {
	dir := schemaPath(t)

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}

	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".schema.json") {
			continue
		}
		name := e.Name()
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}

			var schema map[string]interface{}
			if err := json.Unmarshal(data, &schema); err != nil {
				t.Fatal(err)
			}

			tags, errs := collectTags(schema, "$")

			for _, e := range errs {
				t.Errorf("%s: %s", name, e)
			}

			// Check each tag matches ^B[TG]-[0-9]+$
			for path, tag := range tags {
				if !validTag.MatchString(tag) {
					t.Errorf("%s: invalid tag %q at %s", name, tag, path)
				}
			}

			// Check no duplicate tag in the same schema
			seen := map[string]string{}
			for path, tag := range tags {
				if prev, dup := seen[tag]; dup {
					t.Errorf("%s: duplicate tag %q at %s (previously at %s)", name, tag, path, prev)
				}
				seen[tag] = path
			}
		})
	}
}

func TestBillInvoiceTagAgreement(t *testing.T) {
	dir := schemaPath(t)

	bill, err := loadSchema(dir, "bill.v1.schema.json")
	if err != nil {
		t.Skip("bill.v1.schema.json not found:", err)
	}
	inv, err := loadSchema(dir, "invoice.v2.schema.json")
	if err != nil {
		t.Skip("invoice.v2.schema.json not found:", err)
	}

	// Extract top-level property tags from both schemas
	billProps := extractPropertyTags(bill)
	invProps := extractPropertyTags(inv)

	// For every field they share, the tags must match
	for field, billTag := range billProps {
		if invTag, ok := invProps[field]; ok {
			if billTag != invTag {
				t.Errorf("shared field %q has different tags: bill.v1=%q, invoice.v2=%q", field, billTag, invTag)
			}
		}
	}
}

func loadSchema(dir, name string) (map[string]interface{}, error) {
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return nil, err
	}
	var schema map[string]interface{}
	if err := json.Unmarshal(data, &schema); err != nil {
		return nil, err
	}
	return schema, nil
}

// extractPropertyTags returns the x-en16931 tag for each top-level property
// that has one, excluding nested array items.
func extractPropertyTags(schema map[string]interface{}) map[string]string {
	out := map[string]string{}
	props, _ := schema["properties"].(map[string]interface{})
	for name, prop := range props {
		pm, ok := prop.(map[string]interface{})
		if !ok {
			continue
		}
		if tag, ok := pm["x-en16931"].(string); ok {
			out[name] = tag
		}
	}
	return out
}
