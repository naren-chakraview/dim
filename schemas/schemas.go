// Package schemas exposes the JSON schemas compiled into the binary.
// route.schema.json is the single source of truth for the capability catalog
// served to agents (see agent.BuildCapabilities).
package schemas

import (
	"embed"
	"strings"
)

//go:embed route.schema.json
var RouteSchema []byte

//go:embed function.schema.json
var FunctionSchema []byte

// canonical holds the canonical data schemas that a function's input and output may name.
//
//go:embed canonical/*.json
var canonical embed.FS

// CanonicalIDs returns the canonical schema IDs, for example "invoice.v1".
func CanonicalIDs() map[string]bool {
	out := map[string]bool{}
	entries, err := canonical.ReadDir("canonical")
	if err != nil {
		return out
	}
	for _, e := range entries {
		id := strings.TrimSuffix(e.Name(), ".schema.json")
		out[id] = true
	}
	return out
}

// CanonicalSchema returns the JSON schema for a canonical ID such as "invoice.v1".
func CanonicalSchema(id string) ([]byte, bool) {
	b, err := canonical.ReadFile("canonical/" + id + ".schema.json")
	if err != nil {
		return nil, false
	}
	return b, true
}
