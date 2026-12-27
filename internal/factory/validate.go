package factory

import (
	"context"
	"fmt"
	"sort"

	"github.com/naren-chakraview/dim/internal/steps"

	"github.com/naren-chakraview/dim/internal/config"
)

// BuildableSourceTypes lists the source types the factory can build, sorted. It must match the
// dispatch in buildSourceAdapter and the schema's source type enum; the tests in
// sources_registry_test.go enforce both.
func BuildableSourceTypes() []string {
	return []string{"amqp", "csv", "database", "database-cdc", "file", "http", "kafka", "rest", "s3", "sftp"}
}

// ValidateRouteConfig is the load-time check every route document passes before it runs: the
// sink types, the source types, each REST source's options, and what each route keeps. dimd validate and dimd start,
// the management API, and the agent's validator all call it, so a document is accepted or
// refused by the same rules wherever it arrives. Schema and auth checks happen in
// config.LoadRouteConfig, which runs first.
func ValidateRouteConfig(cfg *config.RouteConfig) error {
	if err := ValidateRouteReferences(cfg); err != nil {
		return err
	}
	if err := ValidateSinkTypes(cfg); err != nil {
		return err
	}
	if err := ValidateSourceTypes(cfg); err != nil {
		return err
	}
	for _, name := range sortedKeys(cfg.Routes) {
		if err := ValidateKept(name, cfg.Routes[name]); err != nil {
			return err
		}
	}
	return ValidateFunctionSteps(cfg)
}

// ValidateFunctionSteps checks the shape of each function step: a name, and an input expression that
// compiles. Whether the route pins the name is checked when the route is built, by both the file path
// and the management API.
func ValidateFunctionSteps(cfg *config.RouteConfig) error {
	for _, name := range sortedKeys(cfg.Routes) {
		for i, st := range cfg.Routes[name].Steps {
			if st.Function == nil {
				continue
			}
			if st.Function.Name == "" {
				return fmt.Errorf("route %q step %d (function): name is required", name, i)
			}
			if st.Function.Input != "" {
				if _, err := steps.NewTranslateStep(st.Function.Input); err != nil {
					return fmt.Errorf("route %q step %d (function): input expression: %w", name, i, err)
				}
			}
		}
	}
	return nil
}

// ValidateRouteReferences checks what a route names: its source must be defined when the config
// defines sources, its error_path target must be a defined sink, and a source is read by routes
// in one domain only. The build enforces the same rules later; checking them at load means a
// broken route is refused where it is written, not when the daemon starts.
func ValidateRouteReferences(cfg *config.RouteConfig) error {
	routeNames := sortedKeys(cfg.Routes)
	domainBySource := make(map[string]string)
	for _, name := range routeNames {
		route := cfg.Routes[name]
		if len(cfg.Sources) > 0 {
			if _, ok := cfg.Sources[route.From]; !ok {
				return fmt.Errorf("route %q reads from source %q, which is not defined in sources", name, route.From)
			}
		}
		if route.ErrorPath != nil {
			if _, ok := cfg.Sinks[route.ErrorPath.Target]; !ok {
				return fmt.Errorf("route %q error_path targets sink %q, which is not defined in sinks", name, route.ErrorPath.Target)
			}
		}
		if prev, seen := domainBySource[route.From]; seen && prev != route.Domain {
			return fmt.Errorf("source %q is read by routes in domains %q and %q; a source must belong to one domain", route.From, prev, route.Domain)
		}
		domainBySource[route.From] = route.Domain
	}
	return nil
}

// sortedKeys returns the keys of m in order, for deterministic error reporting.
func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ValidateRouteSteps builds every route's steps, the way a route is built at startup, so a broken
// expression or step is refused at load time and by the management API alike. Function steps are
// left out: their pins are checked when the route is built against the instance database.
func ValidateRouteSteps(cfg *config.RouteConfig) error {
	for _, name := range sortedKeys(cfg.Routes) {
		spec := cfg.Routes[name]
		var plain []config.StepSpec
		for _, st := range spec.Steps {
			if st.Function == nil {
				plain = append(plain, st)
			}
		}
		spec.Steps = plain
		if _, _, err := buildRouteSteps(context.Background(), name, spec, nil); err != nil {
			return err
		}
	}
	return nil
}
