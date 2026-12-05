package factory

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
)

// schemaSinkTypes reads the sink `type` enum from the route schema, the document
// operators and agents read to learn what dim accepts.
func schemaSinkTypes(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "schemas", "route.schema.json"))
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	var doc struct {
		Definitions struct {
			Sink struct {
				Properties struct {
					Type struct {
						Enum []string `json:"enum"`
					} `json:"type"`
				} `json:"properties"`
			} `json:"sink"`
		} `json:"definitions"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	types := append([]string(nil), doc.Definitions.Sink.Properties.Type.Enum...)
	sort.Strings(types)
	return types
}

// TestSinkTypeEnumMatchesFactory fails when the schema's sink type enum and the
// factory's buildable sink types drift apart, in either direction. A schema that
// accepts a type the factory cannot build would pass config validation and fail at
// startup; a factory type missing from the schema could never be configured.
func TestSinkTypeEnumMatchesFactory(t *testing.T) {
	schemaTypes := schemaSinkTypes(t)
	factoryTypes := BuildableSinkTypes()
	if !reflect.DeepEqual(schemaTypes, factoryTypes) {
		t.Fatalf("sink type drift: schema enum %v, factory buildable %v", schemaTypes, factoryTypes)
	}
}

func TestBuildableSinkTypesAreTheSevenAdapters(t *testing.T) {
	want := []string{"amqp", "csv", "database", "file", "http", "kafka", "s3"}
	if got := BuildableSinkTypes(); !reflect.DeepEqual(got, want) {
		t.Fatalf("BuildableSinkTypes() = %v, want %v", got, want)
	}
}

func TestValidateSinkTypesRejectsUnbuildableType(t *testing.T) {
	cfg := &config.RouteConfig{Sinks: map[string]config.SinkSpec{
		"output": {Type: "file", Path: "x.jsonl"},
		"ftp":    {Type: "sftp"},
	}}
	err := ValidateSinkTypes(cfg)
	if err == nil {
		t.Fatal("expected an error for sink type sftp, which the factory cannot build")
	}
	for _, want := range []string{`sink "ftp"`, `"sftp"`, "cannot build", "database"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

func TestValidateSinkTypesAcceptsBuildableTypes(t *testing.T) {
	cfg := &config.RouteConfig{Sinks: map[string]config.SinkSpec{
		"output": {Type: "file", Path: "x.jsonl"},
		"errors": {Type: "http", URL: "http://example.invalid/err"},
	}}
	if err := ValidateSinkTypes(cfg); err != nil {
		t.Fatalf("ValidateSinkTypes rejected buildable types: %v", err)
	}
}

// TestBuildSinkAdapterConstructorErrors checks that a sink whose type is buildable
// but whose config is incomplete fails at build time, with the sink named. These
// use the constructors directly, so no port is bound.
func TestBuildSinkAdapterConstructorErrors(t *testing.T) {
	ctx := context.Background()
	ch := engine.NewChannel("test", 1)
	cases := []struct {
		name string
		spec config.SinkSpec
		want string
	}{
		{"db-no-dsn", config.SinkSpec{Type: "database", Extra: map[string]interface{}{"table": "t", "insert_columns": []interface{}{"id"}}}, "DSN is required"},
		{"kafka-no-brokers", config.SinkSpec{Type: "kafka", Extra: map[string]interface{}{"topic": "t"}}, "brokers"},
		{"s3-no-bucket", config.SinkSpec{Type: "s3", Extra: map[string]interface{}{}}, "bucket"},
		{"amqp-no-url", config.SinkSpec{Type: "amqp", Extra: map[string]interface{}{"exchange": "e"}}, "URL"},
		{"http-no-url", config.SinkSpec{Type: "http"}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := buildSinkAdapter(ctx, tc.name, tc.spec, ch, "unused.jsonl", "", nil, nil)
			if err == nil {
				t.Fatalf("expected build error for %s", tc.name)
			}
			if !strings.Contains(err.Error(), tc.name) {
				t.Errorf("error %q does not name the sink %q", err, tc.name)
			}
			if tc.want != "" && !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %q does not mention %q", err, tc.want)
			}
		})
	}
}

// TestSinkDomains binds a sink to the one domain its routes share, and marks a sink
// shared across domains as "" so a secret it references fails closed.
func TestSinkDomains(t *testing.T) {
	cfg := &config.RouteConfig{Routes: map[string]config.RouteSpec{
		"a": {Domain: "finance", ErrorPath: &config.ErrorPathSpec{Target: "dead"}},
		"b": {Domain: "finance"},
		"c": {Domain: "sales", ErrorPath: &config.ErrorPathSpec{Target: "dead"}},
	}}
	got := sinkDomains(cfg)
	if got["output"] != "" {
		t.Errorf("output is bound by finance and sales; domain = %q, want \"\"", got["output"])
	}
	if got["dead"] != "" {
		t.Errorf("dead is bound by finance and sales; domain = %q, want \"\"", got["dead"])
	}

	single := &config.RouteConfig{Routes: map[string]config.RouteSpec{
		"a": {Domain: "finance", ErrorPath: &config.ErrorPathSpec{Target: "dead"}},
	}}
	got = sinkDomains(single)
	if got["output"] != "finance" || got["dead"] != "finance" {
		t.Errorf("single-domain sinks = %v, want finance for output and dead", got)
	}
}
