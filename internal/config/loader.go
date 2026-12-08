package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v5"
	"gopkg.in/yaml.v3"
)

// AuthValidationMode controls how auth declaration validation behaves
type AuthValidationMode int

const (
	// AuthValidationWarn: log warnings for missing auth but allow validation to pass
	AuthValidationWarn AuthValidationMode = iota
	// AuthValidationStrict: treat missing auth as validation error
	AuthValidationStrict
)

// LoadRouteConfig loads and validates a route configuration from a YAML file,
// resolving any $import directives and merging fragments. Warnings (for example a route key the
// loader does not read) are logged; the route still loads.
func LoadRouteConfig(path string) (*RouteConfig, error) {
	// Read the file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}
	cfg, warnings, err := LoadRouteConfigBytes(data, filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	for _, w := range warnings {
		log.Printf("[WARN] %s", w)
	}
	// A file defines its sinks, so a route's sinks can be checked against them here. The management
	// API cannot: its document holds one route and no sinks, so the runtime checks those when a
	// route starts (see factory.Pipeline.AddRoute).
	if err := ValidateRouteSinks(cfg); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}
	return cfg, nil
}

// LoadRouteConfigBytes is LoadRouteConfig for a document already in memory. dir is the directory
// that relative imports resolve against. Every route document goes through here, whichever
// transport it arrived by, so there is one parse and one schema check. It returns the warnings
// for the document, so a caller with no log reader (the management API) can return them.
func LoadRouteConfigBytes(data []byte, dir string) (*RouteConfig, []string, error) {

	// Parse YAML into a map (for fragment resolution)
	var rawConfig map[string]interface{}
	if err := yaml.Unmarshal(data, &rawConfig); err != nil {
		return nil, nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Preserve the original imports list before resolution
	var originalImports []string
	if importsVal, ok := rawConfig["imports"]; ok {
		if importsList, ok := importsVal.([]interface{}); ok {
			for _, imp := range importsList {
				if impStr, ok := imp.(string); ok {
					originalImports = append(originalImports, impStr)
				}
			}
		}
	}

	// First, resolve named imports (imports: directive with fragment: references)
	namedResolved, unusedImports, err := ResolveNamedImportsDetailed(rawConfig, dir)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to resolve named imports: %w", err)
	}

	// Then resolve $import directives (legacy fragment file merge)
	resolver := NewFragmentResolver(dir)
	resolvedConfig, err := resolver.ResolveImports(namedResolved)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to resolve imports: %w", err)
	}

	// A route's sinks must be names. Inline sink definitions (objects with name, type and config) are
	// refused: the typed struct cannot read them, and a route that seemed to define its sink would
	// silently deliver to output.
	if err := refuseInlineSinks(resolvedConfig); err != nil {
		return nil, nil, fmt.Errorf("config validation failed: %w", err)
	}

	// Convert resolved config back to YAML and then to RouteConfig
	resolvedYAML, err := yaml.Marshal(resolvedConfig)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to marshal resolved config: %w", err)
	}

	// The OpenLineage block is checked on the raw document before the typed parse, so a block that is
	// not a mapping is refused with the route's name rather than a parser error.
	if err := refuseUnknownOpenLineageKeys(resolvedConfig); err != nil {
		return nil, nil, fmt.Errorf("config validation failed: %w", err)
	}

	// Parse the resolved YAML into RouteConfig
	var config RouteConfig
	if err := yaml.Unmarshal(resolvedYAML, &config); err != nil {
		return nil, nil, fmt.Errorf("failed to parse resolved YAML: %w", err)
	}

	// A route key the struct does not read is dropped by the typed parse. Refuse it here, on the raw
	// document, so a typo such as retires: cannot silently change behaviour.
	if err := refuseUnknownRouteKeys(resolvedConfig); err != nil {
		return nil, nil, fmt.Errorf("config validation failed: %w", err)
	}

	// Observability is refused on unknown keys before the typed validation below.
	if err := validateObservabilityBlock(resolvedConfig); err != nil {
		return nil, nil, fmt.Errorf("config validation failed: %w", err)
	}
	// Steps are refused on unknown keys too, on the document as written.
	if err := validateRouteSteps(resolvedConfig); err != nil {
		return nil, nil, fmt.Errorf("config validation failed: %w", err)
	}

	// Restore the original imports list for validation purposes
	config.Imports = originalImports
	config.UnusedImports = unusedImports

	if err := validateRouteErrorPaths(&config); err != nil {
		return nil, nil, fmt.Errorf("config validation failed: %w", err)
	}
	if err := validateRouteSinkNames(&config); err != nil {
		return nil, nil, fmt.Errorf("config validation failed: %w", err)
	}
	if err := validateOpenLineage(&config); err != nil {
		return nil, nil, fmt.Errorf("config validation failed: %w", err)
	}

	// Validate against JSON Schema
	if err := validateRouteConfig(&config); err != nil {
		return nil, nil, fmt.Errorf("config validation failed: %w", err)
	}

	// Every HTTP source must declare inbound auth (fail closed)
	if err := ValidateSourceAuth(&config); err != nil {
		return nil, nil, fmt.Errorf("config validation failed: %w", err)
	}

	// Compute route versions for all routes (deterministic hashing for lineage tracking)
	if err := computeRouteVersions(&config); err != nil {
		return nil, nil, fmt.Errorf("failed to compute route versions: %w", err)
	}

	return &config, nil, nil
}

// refuseInlineSinks refuses a route whose sinks are not a list of names: inline sink definitions, or any
// other mapping or scalar. A null sinks is fine (it means output). It names every such route, and it runs
// on the raw document, before the typed parse.
func refuseInlineSinks(doc map[string]interface{}) error {
	routes, ok := doc["routes"].(map[string]interface{})
	if !ok {
		return nil
	}
	var names []string
	for name := range routes {
		names = append(names, name)
	}
	sort.Strings(names)
	var errs []error
	for _, name := range names {
		body, ok := routes[name].(map[string]interface{})
		if !ok {
			continue
		}
		if raw, present := body["sinks"]; present && !isListOfNames(raw) {
			errs = append(errs, fmt.Errorf("route %q: sinks must be a list of sink names; inline sink definitions are refused: define the sink at the top level under sinks: and name it here", name))
		}
	}
	return errors.Join(errs...)
}

// isListOfNames reports whether a raw value is a list of strings (or null, which is absent).
func isListOfNames(v interface{}) bool {
	if v == nil {
		return true
	}
	list, ok := v.([]interface{})
	if !ok {
		return false
	}
	for _, item := range list {
		if _, ok := item.(string); !ok {
			return false
		}
	}
	return true
}

// routeKeys is every key the loader reads from a route. It is taken from the RouteSpec fields, so it
// cannot drift from what the struct reads.
func routeKeys() map[string]bool {
	keys := make(map[string]bool)
	t := reflect.TypeOf(RouteSpec{})
	for i := 0; i < t.NumField(); i++ {
		name := strings.Split(t.Field(i).Tag.Get("yaml"), ",")[0]
		if name != "" && name != "-" {
			keys[name] = true
		}
	}
	return keys
}

// refuseUnknownRouteKeys refuses each key in each route of a raw document that the loader does not read,
// naming the route and the key, in route then key order. Routes given as a list are not checked here: they
// are refused by the typed parse.
func refuseUnknownRouteKeys(doc map[string]interface{}) error {
	routes, ok := doc["routes"].(map[string]interface{})
	if !ok {
		return nil
	}
	known := routeKeys()
	var names []string
	for name := range routes {
		names = append(names, name)
	}
	sort.Strings(names)
	var errs []error
	for _, name := range names {
		body, ok := routes[name].(map[string]interface{})
		if !ok {
			continue
		}
		var keys []string
		for k := range body {
			if !known[k] {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			errs = append(errs, fmt.Errorf("route %q: unknown key %q; check the spelling or remove it", name, k))
		}
	}
	return errors.Join(errs...)
}

// ValidateRouteSinks checks that every sink a route names is defined under sinks:. A route that
// names a sink not defined in its file fails at load, not at first message.
func ValidateRouteSinks(cfg *RouteConfig) error {
	var names []string
	for name := range cfg.Routes {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		for _, sink := range cfg.Routes[name].Sinks {
			if _, ok := cfg.Sinks[sink]; !ok {
				return fmt.Errorf("route %q sends to sink %q, which is not defined under sinks:", name, sink)
			}
		}
	}
	return nil
}

// validateRouteErrorPaths refuses a route with no error_path. A failed message needs a sink to go to,
// and the schema would refuse the route anyway, with a message that does not name the cause.
func validateRouteErrorPaths(cfg *RouteConfig) error {
	var names []string
	for name := range cfg.Routes {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if cfg.Routes[name].ErrorPath == nil {
			return fmt.Errorf("route %q: error_path is required: name the sink that receives messages the route cannot deliver", name)
		}
	}
	return nil
}

// validateRouteSinkNames refuses a sinks list that cannot deliver: an empty list, or a sink named
// twice. Omit the key to deliver to the sink named output.
func validateRouteSinkNames(cfg *RouteConfig) error {
	var names []string
	for name := range cfg.Routes {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		sinks := cfg.Routes[name].Sinks
		if sinks == nil {
			continue
		}
		if len(sinks) == 0 {
			return fmt.Errorf("route %q: sinks is empty; omit sinks to deliver to the sink named output, or name at least one sink", name)
		}
		seen := make(map[string]bool)
		for _, s := range sinks {
			if seen[s] {
				return fmt.Errorf("route %q names sink %q twice", name, s)
			}
			seen[s] = true
		}
	}
	return nil
}

// validateRouteConfig validates a RouteConfig against the JSON Schema
func validateRouteConfig(config *RouteConfig) error {
	// Convert config to JSON for schema validation
	jsonData, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config to JSON: %w", err)
	}

	// Load the schema
	schema, err := loadSchema()
	if err != nil {
		return fmt.Errorf("failed to load schema: %w", err)
	}

	// Parse JSON for validation
	var obj interface{}
	if err := json.Unmarshal(jsonData, &obj); err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Validate
	if err := schema.Validate(obj); err != nil {
		return fmt.Errorf("schema validation error: %w", err)
	}

	return nil
}

// loadSchema loads the JSON Schema from the embedded or file-based schema
func loadSchema() (*jsonschema.Schema, error) {
	data, err := readSchemaBytes()
	if err != nil {
		return nil, err
	}

	// Parse and compile the schema
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("route.schema.json", bytes.NewReader(data)); err != nil {
		return nil, fmt.Errorf("failed to parse schema: %w", err)
	}

	schema, err := compiler.Compile("route.schema.json")
	if err != nil {
		return nil, fmt.Errorf("failed to compile schema: %w", err)
	}

	return schema, nil
}

// readSchemaBytes reads the route schema file from the schemas directory.
func readSchemaBytes() ([]byte, error) {
	schemaPath := filepath.Join(getSchemaDir(), "route.schema.json")
	data, err := os.ReadFile(schemaPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read schema file at %s: %w", schemaPath, err)
	}
	return data, nil
}

// validateObservabilityBlock checks the raw observability block against its schema. The typed
// struct drops keys it does not know, so a typo such as "enabeld" would otherwise disable metrics
// with no error. Only this block is checked here; the rest of the route config is still validated
// through the typed struct.
func validateObservabilityBlock(doc map[string]interface{}) error {
	block, ok := doc["observability"]
	if !ok {
		return nil
	}
	data, err := readSchemaBytes()
	if err != nil {
		return err
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("route.schema.json", bytes.NewReader(data)); err != nil {
		return fmt.Errorf("failed to parse schema: %w", err)
	}
	if err := compiler.AddResource("observability.json", strings.NewReader(`{"$ref": "route.schema.json#/properties/observability"}`)); err != nil {
		return fmt.Errorf("failed to add observability schema: %w", err)
	}
	schema, err := compiler.Compile("observability.json")
	if err != nil {
		return fmt.Errorf("failed to compile observability schema: %w", err)
	}
	jsonData, err := json.Marshal(block)
	if err != nil {
		return fmt.Errorf("observability: %w", err)
	}
	var obj interface{}
	if err := json.Unmarshal(jsonData, &obj); err != nil {
		return fmt.Errorf("observability: %w", err)
	}
	if err := schema.Validate(obj); err != nil {
		return fmt.Errorf("observability: schema validation error: %w", err)
	}
	return nil
}

// stepDefinitions maps each step key a route may use to its definition in the route schema.
var stepDefinitions = map[string]string{
	"filter":        "filter_step",
	"translate":     "translate_step",
	"route":         "route_step",
	"wiretap":       "wiretap_step",
	"idempotent":    "idempotent_step",
	"authorize":     "authorize_step",
	"contract":      "contract_step",
	"claim_check":   "claim_check_step",
	"claim_resolve": "claim_resolve_step",
	"function":      "function_step",
	"split":         "split_step",
	"aggregate":     "aggregate_step",
}

// validateRouteSteps checks every step against its schema definition, on the document as written. The
// typed structs read only the keys they know, so without this a typo such as "bogus" inside a filter
// step, or a stray key beside it, is dropped with no error.
func validateRouteSteps(doc map[string]interface{}) error {
	routes, ok := doc["routes"].(map[string]interface{})
	if !ok {
		return nil
	}
	data, err := readSchemaBytes()
	if err != nil {
		return err
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("route.schema.json", bytes.NewReader(data)); err != nil {
		return fmt.Errorf("failed to parse schema: %w", err)
	}
	compiled := map[string]*jsonschema.Schema{}

	var routeNames []string
	for name := range routes {
		routeNames = append(routeNames, name)
	}
	sort.Strings(routeNames)
	for _, routeName := range routeNames {
		body, ok := routes[routeName].(map[string]interface{})
		if !ok {
			continue
		}
		steps, ok := body["steps"].([]interface{})
		if !ok {
			continue
		}
		for i, raw := range steps {
			step, ok := raw.(map[string]interface{})
			if !ok {
				return fmt.Errorf("route %q, step %d: a step must be a mapping", routeName, i)
			}
			var def string
			for _, key := range sortedKeys(step) {
				if d, known := stepDefinitions[key]; known {
					def = d
					break
				}
			}
			if def == "" {
				return fmt.Errorf("route %q, step %d: no known step type (got keys %s)", routeName, i, strings.Join(sortedKeys(step), ", "))
			}
			schema, ok := compiled[def]
			if !ok {
				schema, err = compiler.Compile("route.schema.json#/definitions/" + def)
				if err != nil {
					return fmt.Errorf("failed to compile %s: %w", def, err)
				}
				compiled[def] = schema
			}
			jsonData, err := json.Marshal(step)
			if err != nil {
				return fmt.Errorf("route %q, step %d: %w", routeName, i, err)
			}
			var obj interface{}
			if err := json.Unmarshal(jsonData, &obj); err != nil {
				return fmt.Errorf("route %q, step %d: %w", routeName, i, err)
			}
			if err := schema.Validate(obj); err != nil {
				return fmt.Errorf("route %q, step %d: %w", routeName, i, err)
			}
		}
	}
	return nil
}

// sortedKeys returns a mapping's keys in order, so errors are the same on every run.
func sortedKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// getSchemaDir returns the path to the schemas directory
// This is relative to the module root (dim/)
func getSchemaDir() string {
	// Try to find the schemas directory by looking up from the current working directory
	// or from the go module root
	currentDir, err := os.Getwd()
	if err != nil {
		return "./schemas"
	}

	// Look for schemas directory in current directory or parent directories
	for {
		schemasPath := filepath.Join(currentDir, "schemas")
		if _, err := os.Stat(schemasPath); err == nil {
			return schemasPath
		}

		parentDir := filepath.Dir(currentDir)
		if parentDir == currentDir {
			// Reached the filesystem root
			break
		}
		currentDir = parentDir
	}

	// Fallback
	return "./schemas"
}

// computeRouteVersions computes deterministic version hashes for all routes in the config.
// This enables lineage tracking to detect when route definitions change.
// Each route's hash is computed from its resolved configuration after fragment resolution.
func computeRouteVersions(config *RouteConfig) error {
	for routeName, routeSpec := range config.Routes {
		rv, err := ComputeRouteVersion(&routeSpec)
		if err != nil {
			return fmt.Errorf("failed to compute version for route %q: %w", routeName, err)
		}

		// Update the route spec with its version hash
		routeSpec.RouteVersion = rv.Hash
		config.Routes[routeName] = routeSpec
	}

	return nil
}

// ValidateAuthDeclarations validates that all routes have explicit auth declarations.
// Mode controls behavior: warn (default) logs warnings but passes, strict fails on missing auth.
func ValidateAuthDeclarations(config *RouteConfig, mode AuthValidationMode) error {
	for routeName, routeSpec := range config.Routes {
		if routeSpec.Auth == nil {
			msg := fmt.Sprintf("Route %q missing auth: declaration", routeName)
			guidance := "Declare auth: none if this route is intentionally unauthenticated"

			if mode == AuthValidationStrict {
				return fmt.Errorf("%s. %s", msg, guidance)
			}

			// Warning mode: log but continue
			log.Printf("[WARN] %s. %s\n", msg, guidance)
		}
	}

	return nil
}
