// Package management is the instance's authenticated control API: it creates, updates and
// disables connections and routes. Every route document is checked by the same two steps the
// daemon runs on a file: config.LoadRouteConfigBytes (parse, resolve, schema, auth) and
// factory.ValidateRouteConfig (sink and source types, REST options). Nothing here has its own
// route validation.
package management

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/factory"
	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/naren-chakraview/dim/internal/steps"
)

// ValidationError is a document or setting the API refuses. Its text is the same text the file
// path produces for the same input.
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

var nameRE = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,62}$`)

// Service is the management operations. It writes through the instance database.
type Service struct {
	store  *pgstore.Store
	roles  []string // roles the management credential holds; see policy.go
	limits ReadLimits
	// lineage has the retention policies this instance configures, "default" included. nil: it keeps no lineage.
	lineage map[string]bool
	// canRun asks the running instance about a route. nil: there is none to ask.
	canRun RouteCheck
}

// RouteCheck refuses a route that the running instance could not run as it is written, with the reason in a
// *ValidationError. Otherwise it calls store, before the running routes can change, and gives what the writer
// should know.
type RouteCheck func(ctx context.Context, name string, spec config.RouteSpec, store func() error) (warnings []string, err error)

// WithRouteCheck returns a copy of the service that asks check before it stores a route.
func (s *Service) WithRouteCheck(check RouteCheck) *Service {
	c := *s
	c.canRun = check
	return &c
}

// NewService returns a Service over an open instance database. It holds no roles: reads are
// denied until WithRoles grants them.
func NewService(store *pgstore.Store) *Service { return &Service{store: store} }

// WithRoles returns a copy of the service with the given roles granted to the management credential.
// The receiver keeps its own roles, so granting a role to one copy never grants it to another.
func (s *Service) WithRoles(roles []string) *Service {
	c := *s
	c.roles = append([]string(nil), roles...)
	return &c
}

// WithLineagePolicies returns a copy of the service for an instance that keeps lineage, with the retention
// policies it configures beside "default". Without it, a route with lineage settings is refused.
func (s *Service) WithLineagePolicies(names []string) *Service {
	c := *s
	c.lineage = map[string]bool{"default": true}
	for _, n := range names {
		c.lineage[n] = true
	}
	return &c
}

// checkLineage refuses lineage settings that this instance cannot honour. A policy that an expression names
// is known only per message; one that is not configured is kept as default (decision 0005).
func (s *Service) checkLineage(name string, spec config.RouteSpec) error {
	for _, set := range []struct{ key, value string }{{"retention_policy", spec.RetentionPolicy},
		{"retention_policy_expr", spec.RetentionPolicyExpr}, {"subject_id_expr", spec.SubjectIDExpr}} {
		if set.value != "" && s.lineage == nil {
			return &ValidationError{Msg: fmt.Sprintf("route %q sets %s, but this instance keeps no lineage: set DIM_LINEAGE_PATH, or remove it", name, set.key)}
		}
	}
	if p := spec.RetentionPolicy; p != "" && !s.lineage[p] {
		return &ValidationError{Msg: fmt.Sprintf("route %q: retention_policy %q is not configured in DIM_LINEAGE_RETENTION_POLICIES", name, p)}
	}
	return nil
}

// ValidateRoute checks a route document the way a file is checked and returns the named route, with
// the warnings the document earns (a route key the loader does not read). The document must define
// exactly the route it is submitted under. Imports are refused: the API has no file to resolve them
// against, so a fragment must be inlined.
func ValidateRoute(name string, doc []byte) (config.RouteSpec, []string, error) {
	if !nameRE.MatchString(name) {
		return config.RouteSpec{}, nil, &ValidationError{Msg: fmt.Sprintf("route name %q is not valid: lowercase letters, digits, '-' and '_', starting with a letter", name)}
	}
	cfg, warnings, err := config.LoadRouteConfigBytes(doc, "")
	if err != nil {
		return config.RouteSpec{}, nil, &ValidationError{Msg: err.Error()}
	}
	if err := factory.ValidateRouteConfig(cfg); err != nil {
		return config.RouteSpec{}, nil, &ValidationError{Msg: err.Error()}
	}
	if len(cfg.Imports) > 0 {
		return config.RouteSpec{}, nil, &ValidationError{Msg: "imports are not resolved over the management API: inline the fragment"}
	}
	if len(cfg.Routes) != 1 {
		return config.RouteSpec{}, nil, &ValidationError{Msg: fmt.Sprintf("a route document defines exactly one route, found %d", len(cfg.Routes))}
	}
	spec, ok := cfg.Routes[name]
	if !ok {
		return config.RouteSpec{}, nil, &ValidationError{Msg: fmt.Sprintf("the document does not define route %q", name)}
	}
	// A file with a key that dim does not read runs without it. Here the writer would be told that it is set.
	if err := config.RefuseUnreadKeys(doc); err != nil {
		return config.RouteSpec{}, nil, &ValidationError{Msg: err.Error()}
	}
	written := make([]string, len(spec.Contracts))
	for i, c := range spec.Contracts {
		written[i] = c.ContractVersion
	}
	// The file path builds each route at startup and refuses a step that does not build. The API
	// runs the same build, so a route refused at startup is refused here.
	if err := factory.ValidateRouteSteps(&config.RouteConfig{Routes: map[string]config.RouteSpec{name: spec}}); err != nil {
		return config.RouteSpec{}, nil, &ValidationError{Msg: err.Error()}
	}
	// The build worked out each contract's version. An exported route has it, so the same value is fine.
	for i, c := range spec.Contracts {
		if written[i] != "" && written[i] != c.ContractVersion {
			return config.RouteSpec{}, nil, &ValidationError{Msg: fmt.Sprintf("route %q: contract %q: contract_version is worked out by dim, and is %q here; remove it", name, c.ID, c.ContractVersion)}
		}
	}
	return spec, warnings, nil
}

// PutRoute validates a route document and records it as the route's current version. It returns the
// warnings the document earns; a route with warnings is still recorded.
func (s *Service) PutRoute(ctx context.Context, name string, doc []byte) (pgstore.RouteRecord, []string, error) {
	spec, warnings, err := ValidateRoute(name, doc)
	if err != nil {
		return pgstore.RouteRecord{}, nil, err
	}
	if err := s.checkLineage(name, spec); err != nil {
		return pgstore.RouteRecord{}, nil, err
	}
	// A function step must name a function this route pins. The file path refuses the same case at
	// build, with the same words, so a route is refused identically wherever it arrives.
	for _, step := range spec.Steps {
		if step.Function == nil {
			continue
		}
		_, err := s.store.ResolvePin(ctx, name, step.Function.Name)
		if errors.Is(err, pgstore.ErrNotPinned) {
			return pgstore.RouteRecord{}, nil, &ValidationError{Msg: steps.UnpinnedError(name, step.Function.Name).Error()}
		}
		if err != nil {
			return pgstore.RouteRecord{}, nil, fmt.Errorf("check function pins: %w", err)
		}
	}
	var rec pgstore.RouteRecord
	store := func() (err error) {
		rec, err = s.store.PutRoute(ctx, name, spec)
		return err
	}
	if s.canRun == nil {
		err := store()
		return rec, warnings, err
	}
	more, err := s.canRun(ctx, name, spec, store)
	return rec, append(warnings, more...), err
}

// DisableRoute marks a route disabled. A file load does not re-enable it.
func (s *Service) DisableRoute(ctx context.Context, name string) error {
	return s.store.DisableRoute(ctx, name)
}

// secretLike names setting keys that must hold a ${SECRET:...} reference, never a literal.
var secretLike = []string{"password", "passwd", "secret", "token", "api_key", "apikey", "credential", "private_key"}

// ValidateConnection checks a connection's kind and settings. Settings are a JSON object; a key
// that names a credential must hold a ${SECRET:...} reference, not a value.
func ValidateConnection(name, kind string, settings json.RawMessage) error {
	if !nameRE.MatchString(name) {
		return &ValidationError{Msg: fmt.Sprintf("connection name %q is not valid", name)}
	}
	if !contains(factory.BuildableSourceTypes(), kind) && !contains(factory.BuildableSinkTypes(), kind) {
		return &ValidationError{Msg: fmt.Sprintf("connection kind %q is not a type dim can build", kind)}
	}
	var obj map[string]any
	if len(bytes.TrimSpace(settings)) == 0 {
		obj = map[string]any{}
	} else if err := json.Unmarshal(settings, &obj); err != nil || obj == nil {
		return &ValidationError{Msg: "connection settings must be a JSON object"}
	}
	return checkSecrets("", obj)
}

func checkSecrets(path string, v map[string]any) error {
	for k, val := range v {
		full := k
		if path != "" {
			full = path + "." + k
		}
		lk := strings.ToLower(k)
		if nested, ok := val.(map[string]any); ok {
			if err := checkSecrets(full, nested); err != nil {
				return err
			}
			continue
		}
		s, isString := val.(string)
		if !isString || !anyIn(lk, secretLike) {
			continue
		}
		if s != "" && !(strings.HasPrefix(s, "${SECRET:") && strings.HasSuffix(s, "}")) {
			return &ValidationError{Msg: fmt.Sprintf("connection setting %q holds a literal credential: use a ${SECRET:...} reference", full)}
		}
	}
	return nil
}

// PutConnection validates and stores a connection, enabling it.
func (s *Service) PutConnection(ctx context.Context, name, kind string, settings json.RawMessage) error {
	if err := ValidateConnection(name, kind, settings); err != nil {
		return err
	}
	if len(bytes.TrimSpace(settings)) == 0 {
		settings = json.RawMessage(`{}`)
	}
	return s.store.PutConnection(ctx, name, kind, settings)
}

// DisableConnection marks a connection disabled.
func (s *Service) DisableConnection(ctx context.Context, name string) error {
	return s.store.DisableConnection(ctx, name)
}

// IsValidation reports whether err is a refusal of the input rather than a failure of the store.
func IsValidation(err error) bool {
	var v *ValidationError
	return errors.As(err, &v)
}

// contains is exact: a kind is a type name, not a fragment of one.
func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// anyIn reports whether s contains one of the list's words. Used for credential-named keys.
func anyIn(s string, list []string) bool {
	for _, x := range list {
		if strings.Contains(s, x) {
			return true
		}
	}
	return false
}
