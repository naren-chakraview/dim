package factory

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/config"
)

// schemaSourceTypes reads the source `type` enum from the route schema.
func schemaSourceTypes(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "schemas", "route.schema.json"))
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	var doc struct {
		Definitions struct {
			Source struct {
				Properties struct {
					Type struct {
						Enum []string `json:"enum"`
					} `json:"type"`
				} `json:"properties"`
			} `json:"source"`
		} `json:"definitions"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	types := append([]string(nil), doc.Definitions.Source.Properties.Type.Enum...)
	sort.Strings(types)
	return types
}

// TestSourceTypeEnumMatchesFactory fails when the schema's source type enum and the factory's
// buildable source types drift apart. Management validation uses BuildableSourceTypes, so a
// missing entry refuses a source dim can run (this was the case for kafka, s3, amqp, and others).
func TestSourceTypeEnumMatchesFactory(t *testing.T) {
	schemaTypes := schemaSourceTypes(t)
	factoryTypes := append([]string(nil), BuildableSourceTypes()...)
	sort.Strings(factoryTypes)
	if !reflect.DeepEqual(schemaTypes, factoryTypes) {
		t.Fatalf("source type drift: schema enum %v, factory buildable %v", schemaTypes, factoryTypes)
	}
}

// TestEveryBuildableSourceTypeIsDispatched calls the real builder for each listed type. A type the
// dispatch does not know returns "unsupported source type"; any other outcome (a config error, or a
// constructor that needs a live service) means the dispatch recognised the type.
func TestEveryBuildableSourceTypeIsDispatched(t *testing.T) {
	for _, typ := range BuildableSourceTypes() {
		typ := typ
		t.Run(typ, func(t *testing.T) {
			var err error
			func() {
				defer func() {
					if r := recover(); r != nil {
						err = fmt.Errorf("constructor panicked: %v", r)
					}
				}()
				_, err = buildSourceAdapter(context.Background(), "probe", config.SourceSpec{Type: typ}, nil, "d", nil)
			}()
			if err != nil && strings.Contains(err.Error(), "unsupported source type") {
				t.Fatalf("%s is listed as buildable but the dispatch rejects it: %v", typ, err)
			}
		})
	}
}
