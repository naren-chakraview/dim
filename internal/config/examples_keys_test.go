package config

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// knownPendingWarnings are the warnings the example corpus is expected to produce today, each named
// by file, route and key. They are open questions in docs/decisions/0003-unknown-route-keys.md, not
// accepted behaviour: an entry here is removed when its question is decided, and a new one fails the
// test.
var knownPendingWarnings = map[string]bool{
	// lineage: the OpenLineage settings are not read by any route key. Whether a route should
	// configure OpenLineage is a product decision.
	"examples/order-processing/order-processing.yaml|ingest-orders|lineage":      true,
	"examples/order-processing/order-processing.yaml|ingest-sftp-orders|lineage": true,
	// sinks given as inline sink definitions, not names. Whether a route may define its sink inline is
	// a product decision; the route delivers to output until then.
	"examples/fragments/route-aggressive-retry.yaml|payments-aggressive|inline":   true,
	"examples/fragments/route-conservative-retry.yaml|orders-conservative|inline": true,
	// pbac: the PBAC settings are a route key no route reads. The example is about PBAC, so the
	// question is whether PBAC is a route setting at all. Its auth: pbac is also not a schema value.
	"examples/M2_5_OBLIGATIONS_EXAMPLE.yaml|order-processing-with-redaction|pbac": true,
	// contract: a route-level type map. The example is about static contract checks; the loader reads
	// contracts only as contract steps and on sinks, so the check here is not enforced.
	"examples/M2_7_STATIC_CONFORMANCE_EXAMPLE.yaml|order-processing-good|contract": true,
}

var warningKey = regexp.MustCompile(`route "([^"]+)": unknown key "([^"]+)"`)
var inlineKey = regexp.MustCompile(`route "([^"]+)": sinks must be a list of sink names`)

// The example corpus introduces no route key the loader does not read, beyond the pending questions
// above. The check reads each mapping-style document as raw YAML, so it runs whether or not the
// document otherwise validates. List-style routes blocks are not checked: the loader refuses them at
// its typed parse, before the key check runs. Those files are tracked in ADR 0003.
func TestExamplesIntroduceNoUnknownRouteKeys(t *testing.T) {
	seen := make(map[string]bool)
	err := filepath.Walk("../../examples", func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !(strings.HasSuffix(path, ".yaml") || strings.HasSuffix(path, ".yml")) {
			return err
		}
		rel, _ := filepath.Rel("../..", path)
		rel = filepath.ToSlash(rel)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var docs []map[string]interface{}
		dec := yaml.NewDecoder(strings.NewReader(string(data)))
		for {
			var d map[string]interface{}
			if err := dec.Decode(&d); err != nil {
				break
			}
			docs = append(docs, d)
		}
		for _, doc := range docs {
			if _, isList := doc["routes"].([]interface{}); isList {
				continue
			}
			for _, w := range setAsideInlineSinks(doc) {
				if m := inlineKey.FindStringSubmatch(w); m != nil {
					seen[rel+"|"+m[1]+"|inline"] = true
				}
			}
			for _, w := range unknownRouteKeyWarnings(doc) {
				if m := warningKey.FindStringSubmatch(w); m != nil {
					seen[rel+"|"+m[1]+"|"+m[2]] = true
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	var unexpected, gone []string
	for k := range seen {
		if !knownPendingWarnings[k] {
			unexpected = append(unexpected, k)
		}
	}
	for k := range knownPendingWarnings {
		if !seen[k] {
			gone = append(gone, k)
		}
	}
	sort.Strings(unexpected)
	sort.Strings(gone)
	if len(unexpected) > 0 {
		t.Errorf("examples carry route keys the loader does not read (remove them, or decide them in ADR 0003):\n  %s", strings.Join(unexpected, "\n  "))
	}
	if len(gone) > 0 {
		t.Errorf("pending warnings no longer fire; remove these entries from knownPendingWarnings:\n  %s", strings.Join(gone, "\n  "))
	}
}
