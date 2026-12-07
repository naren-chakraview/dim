package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// Every mapping-style example document must load its route keys: a route key the loader does not read is
// refused, so an example that has one would not load. The check reads each document as raw YAML, so it runs
// whether or not the document otherwise validates. examples/pending holds documents for features the spec
// does not accept yet, and is not checked.
func TestExamplesUseOnlyKnownRouteKeys(t *testing.T) {
	err := filepath.Walk("../../examples", func(path string, info os.FileInfo, err error) error {
		if err == nil && info.IsDir() && filepath.Base(path) == "pending" {
			return filepath.SkipDir
		}
		if err != nil || info.IsDir() || !(strings.HasSuffix(path, ".yaml") || strings.HasSuffix(path, ".yml")) {
			return err
		}
		rel, _ := filepath.Rel("../..", path)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		dec := yaml.NewDecoder(strings.NewReader(string(data)))
		for {
			var doc map[string]interface{}
			if err := dec.Decode(&doc); err != nil {
				break
			}
			// A list-style routes block is refused by the typed parse, so it is not checked here.
			if _, isList := doc["routes"].([]interface{}); isList {
				continue
			}
			if err := refuseUnknownRouteKeys(doc); err != nil {
				t.Errorf("%s: %v", filepath.ToSlash(rel), err)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
