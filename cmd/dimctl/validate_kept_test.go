package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/schemas"
)

// `dimctl validate` and the studio refuse a route that dimd would not start because of what it keeps.
func TestValidateChecksWhatARouteKeeps(t *testing.T) {
	raw, _ := schemas.CanonicalSchema("bill.v1")
	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	for _, strict := range []bool{true, false} {
		route := map[string]any{"version": 1,
			"sources": map[string]any{"in": map[string]any{"type": "http", "auth": "none", "url": "http://localhost/ingest"}},
			"sinks":   map[string]any{"output": map[string]any{"type": "file", "path": "out.jsonl"}, "errors": map[string]any{"type": "file", "path": "errors.jsonl"}},
			"routes": map[string]any{"bills": map[string]any{"from": "in", "auth": "none", "error_path": map[string]any{"target": "errors"},
				"records":   map[string]any{"retention_days": 30},
				"contracts": []any{map[string]any{"id": "bill.v1", "version": "1.0.0", "strict": strict, "schema": schema}},
				"steps":     []any{map[string]any{"contract": map[string]any{"id": "bill.v1"}}}}}}
		dir := t.TempDir()
		b, _ := json.Marshal(route) // JSON is YAML
		path := filepath.Join(dir, "routes.yaml")
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}

		_, err := runValidateOn(t, path)
		if (err == nil) != strict || err != nil && !strings.Contains(err.Error(), "strict: true") {
			t.Errorf("dimctl validate, strict %v: %v", strict, err)
		}
		valid, problems, _, _, err := (&StudioServer{workDir: dir}).validateRouteData(route, nil, dir)
		if err != nil || valid != strict || !valid && !strings.Contains(strings.Join(problems, " "), "strict: true") {
			t.Errorf("studio, strict %v: valid %v, %v, %v", strict, valid, problems, err)
		}
	}
}
