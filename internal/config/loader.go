package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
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
// resolving any $import directives and merging fragments
func LoadRouteConfig(path string) (*RouteConfig, error) {
	// Read the file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}
	return LoadRouteConfigBytes(data, filepath.Dir(path))
}

// LoadRouteConfigBytes is LoadRouteConfig for a document already in memory. dir is the directory
// that relative imports resolve against. Every route document goes through here, whichever
// transport it arrived by, so there is one parse and one schema check.
func LoadRouteConfigBytes(data []byte, dir string) (*RouteConfig, error) {

	// Parse YAML into a map (for fragment resolution)
	var rawConfig map[string]interface{}
	if err := yaml.Unmarshal(data, &rawConfig); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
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
		return nil, fmt.Errorf("failed to resolve named imports: %w", err)
	}

	// Then resolve $import directives (legacy fragment file merge)
	resolver := NewFragmentResolver(dir)
	resolvedConfig, err := resolver.ResolveImports(namedResolved)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve imports: %w", err)
	}

	// Convert resolved config back to YAML and then to RouteConfig
	resolvedYAML, err := yaml.Marshal(resolvedConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal resolved config: %w", err)
	}

	// Parse the resolved YAML into RouteConfig
	var config RouteConfig
	if err := yaml.Unmarshal(resolvedYAML, &config); err != nil {
		return nil, fmt.Errorf("failed to parse resolved YAML: %w", err)
	}

	// Observability is refused on unknown keys before the typed validation below.
	if err := validateObservabilityBlock(resolvedConfig); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	// Restore the original imports list for validation purposes
	config.Imports = originalImports
	config.UnusedImports = unusedImports

	// Validate against JSON Schema
	if err := validateRouteConfig(&config); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	// Every HTTP source must declare inbound auth (fail closed)
	if err := ValidateSourceAuth(&config); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	// Compute route versions for all routes (deterministic hashing for lineage tracking)
	if err := computeRouteVersions(&config); err != nil {
		return nil, fmt.Errorf("failed to compute route versions: %w", err)
	}

	return &config, nil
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
