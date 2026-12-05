package pgstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
)

// Errors the function registry returns. Callers test them with errors.Is.
var (
	ErrFunctionNotFound = errors.New("function not found")
	ErrVersionConflict  = errors.New("this version is already stored with different content")
	ErrAlreadyPinned    = errors.New("route already pins this function: use UpgradePin")
	ErrNotPinned        = errors.New("route does not pin this function")
	ErrNotAVersion      = errors.New("module hash is not a stored version of this function")
)

// FunctionVersion is one stored version. Callers reach it only through functions.Admit, which
// checks the signature first; this layer stores what it is given.
type FunctionVersion struct {
	Name, Version, Scope, Description string
	Major, Minor, Patch               int
	Input, Output                     string // canonical reference, e.g. invoice.v1 or invoice.v1[]
	SideEffects, RiskClass            string
	ManifestHash, ModuleHash          string
	Manifest                          []byte // canonical manifest JSON
	Module                            []byte
	Signer, Signature                 string
}

// FunctionSummary is a version as search returns it.
type FunctionSummary struct {
	Name, Version, Scope, Description string
	Input, Output, SideEffects        string
	RiskClass, ModuleHash             string
}

// SearchFilter narrows a search. Empty fields match everything.
type SearchFilter struct {
	Input, Output, Text, Scope string
}

// Usage is a module's counters.
type Usage struct {
	ModuleHash                          string
	Name                                string
	Calls, Successes, ModelCallsAvoided int64
	UpdatedAt                           time.Time
}

// PutFunction stores one version and its module. A repeat of the same name, version, manifest and
// module is a no-op. The same name and version with different content is ErrVersionConflict.
func (s *Store) PutFunction(ctx context.Context, v FunctionVersion) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO function_modules (hash, size, bytes) VALUES ($1, $2, $3) ON CONFLICT (hash) DO NOTHING`,
		v.ModuleHash, len(v.Module), v.Module); err != nil {
		return fmt.Errorf("store module: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO functions (name) VALUES ($1) ON CONFLICT (name) DO NOTHING`, v.Name); err != nil {
		return fmt.Errorf("store function: %w", err)
	}

	var existingModule, existingManifest string
	err = tx.QueryRowContext(ctx,
		`SELECT module_hash, manifest_hash FROM function_versions WHERE name = $1 AND version = $2`,
		v.Name, v.Version).Scan(&existingModule, &existingManifest)
	switch {
	case err == nil:
		if existingModule == v.ModuleHash && existingManifest == v.ManifestHash {
			return tx.Commit()
		}
		return ErrVersionConflict
	case !errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("check version: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO function_versions (name, version, major, minor, patch, scope, description, input_ref, output_ref,
		                               side_effects, risk_class, manifest_hash, module_hash, manifest, signer, signature)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)`,
		v.Name, v.Version, v.Major, v.Minor, v.Patch, v.Scope, v.Description, v.Input, v.Output,
		v.SideEffects, v.RiskClass, v.ManifestHash, v.ModuleHash, v.Manifest, v.Signer, v.Signature); err != nil {
		return fmt.Errorf("store version: %w", err)
	}
	return tx.Commit()
}

// GetFunctionVersion returns one stored version (without its module bytes).
func (s *Store) GetFunctionVersion(ctx context.Context, name, version string) (FunctionVersion, error) {
	var v FunctionVersion
	err := s.db.QueryRowContext(ctx, `
		SELECT name, version, scope, description, input_ref, output_ref, side_effects, risk_class,
		       manifest_hash, module_hash, manifest::text, signer, signature
		  FROM function_versions WHERE name = $1 AND version = $2`, name, version).Scan(
		&v.Name, &v.Version, &v.Scope, &v.Description, &v.Input, &v.Output, &v.SideEffects, &v.RiskClass,
		&v.ManifestHash, &v.ModuleHash, &v.Manifest, &v.Signer, &v.Signature)
	if errors.Is(err, sql.ErrNoRows) {
		return FunctionVersion{}, fmt.Errorf("%s@%s: %w", name, version, ErrFunctionNotFound)
	}
	if err != nil {
		return FunctionVersion{}, fmt.Errorf("get version: %w", err)
	}
	return v, nil
}

// ModuleBytes returns a module by hash.
func (s *Store) ModuleBytes(ctx context.Context, moduleHash string) ([]byte, error) {
	var b []byte
	err := s.db.QueryRowContext(ctx, `SELECT bytes FROM function_modules WHERE hash = $1`, moduleHash).Scan(&b)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%s: %w", moduleHash, ErrFunctionNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("module bytes: %w", err)
	}
	return b, nil
}

// SearchFunctions returns the latest version of each function that matches. A type filter matches
// a function whose reference is the type or an array of it, so a search for invoice.v1 finds
// functions over invoice.v1 and over invoice.v1[]. Local and shared functions are searched together.
func (s *Store) SearchFunctions(ctx context.Context, f SearchFilter) ([]FunctionSummary, error) {
	rows, err := s.db.QueryContext(ctx, `
		WITH latest AS (
		    SELECT DISTINCT ON (name) name, version, scope, description, input_ref, output_ref,
		           side_effects, risk_class, module_hash
		      FROM function_versions
		     ORDER BY name, major DESC, minor DESC, patch DESC
		)
		SELECT name, version, scope, description, input_ref, output_ref, side_effects, risk_class, module_hash
		  FROM latest
		 WHERE ($1 = '' OR input_ref IN ($1, $1 || '[]'))
		   AND ($2 = '' OR output_ref IN ($2, $2 || '[]'))
		   AND ($3 = '' OR name ILIKE $4 OR description ILIKE $4)
		   AND ($5 = '' OR scope = $5)
		 ORDER BY name`,
		f.Input, f.Output, f.Text, "%"+likeEscape(f.Text)+"%", f.Scope)
	if err != nil {
		return nil, fmt.Errorf("search functions: %w", err)
	}
	defer rows.Close()
	out := []FunctionSummary{}
	for rows.Next() {
		var r FunctionSummary
		if err := rows.Scan(&r.Name, &r.Version, &r.Scope, &r.Description, &r.Input, &r.Output,
			&r.SideEffects, &r.RiskClass, &r.ModuleHash); err != nil {
			return nil, fmt.Errorf("read search row: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func likeEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// RecordCall adds one call to a module's counters. Nothing calls it until functions run (M9.2).
func (s *Store) RecordCall(ctx context.Context, name, moduleHash string, success bool, modelCallsAvoided int64) error {
	var succ int64
	if success {
		succ = 1
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO function_usage (module_hash, name, calls, successes, model_calls_avoided)
		VALUES ($1, $2, 1, $3, $4)
		ON CONFLICT (module_hash) DO UPDATE
		   SET calls = function_usage.calls + 1,
		       successes = function_usage.successes + EXCLUDED.successes,
		       model_calls_avoided = function_usage.model_calls_avoided + EXCLUDED.model_calls_avoided,
		       updated_at = now()`,
		moduleHash, name, succ, modelCallsAvoided)
	if err != nil {
		return fmt.Errorf("record call: %w", err)
	}
	return nil
}

// UsageOf returns a module's counters. A module never called reads as zero.
func (s *Store) UsageOf(ctx context.Context, moduleHash string) (Usage, error) {
	u := Usage{ModuleHash: moduleHash}
	err := s.db.QueryRowContext(ctx, `
		SELECT name, calls, successes, model_calls_avoided, updated_at FROM function_usage WHERE module_hash = $1`,
		moduleHash).Scan(&u.Name, &u.Calls, &u.Successes, &u.ModelCallsAvoided, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return u, nil
	}
	if err != nil {
		return Usage{}, fmt.Errorf("usage: %w", err)
	}
	return u, nil
}

// UsageByName returns the counters of every stored version of name, most recently used first.
func (s *Store) UsageByName(ctx context.Context, name string) ([]Usage, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT module_hash, name, calls, successes, model_calls_avoided, updated_at
		FROM function_usage WHERE name = $1 ORDER BY updated_at DESC, module_hash`, name)
	if err != nil {
		return nil, fmt.Errorf("usage by name: %w", err)
	}
	defer rows.Close()
	var out []Usage
	for rows.Next() {
		var u Usage
		if err := rows.Scan(&u.ModuleHash, &u.Name, &u.Calls, &u.Successes, &u.ModelCallsAvoided, &u.UpdatedAt); err != nil {
			return nil, fmt.Errorf("usage by name: %w", err)
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// PinFunction makes route use exactly moduleHash for name. The module must be a stored version of
// name. A route that already pins name is refused: changing a pin is UpgradePin, and only that.
func (s *Store) PinFunction(ctx context.Context, route, name, moduleHash string) error {
	if err := s.requireVersion(ctx, name, moduleHash); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO function_pins (route, name, module_hash) VALUES ($1, $2, $3)`, route, name, moduleHash)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return ErrAlreadyPinned
		}
		return fmt.Errorf("pin function: %w", err)
	}
	return nil
}

// UpgradePin moves an existing pin to moduleHash, a stored version of name. It returns the hash
// the route pinned before. Nothing else moves a pin.
func (s *Store) UpgradePin(ctx context.Context, route, name, moduleHash string) (string, error) {
	if err := s.requireVersion(ctx, name, moduleHash); err != nil {
		return "", err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback()
	var previous string
	err = tx.QueryRowContext(ctx,
		`SELECT module_hash FROM function_pins WHERE route = $1 AND name = $2 FOR UPDATE`, route, name).Scan(&previous)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotPinned
	}
	if err != nil {
		return "", fmt.Errorf("read pin: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE function_pins SET module_hash = $3, updated_at = now() WHERE route = $1 AND name = $2`,
		route, name, moduleHash); err != nil {
		return "", fmt.Errorf("upgrade pin: %w", err)
	}
	return previous, tx.Commit()
}

// ResolvePin returns the module hash route pins for name.
func (s *Store) ResolvePin(ctx context.Context, route, name string) (string, error) {
	var h string
	err := s.db.QueryRowContext(ctx,
		`SELECT module_hash FROM function_pins WHERE route = $1 AND name = $2`, route, name).Scan(&h)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotPinned
	}
	if err != nil {
		return "", fmt.Errorf("resolve pin: %w", err)
	}
	return h, nil
}

func (s *Store) requireVersion(ctx context.Context, name, moduleHash string) error {
	var n int
	if err := s.db.QueryRowContext(ctx,
		`SELECT count(*) FROM function_versions WHERE name = $1 AND module_hash = $2`, name, moduleHash).Scan(&n); err != nil {
		return fmt.Errorf("check version: %w", err)
	}
	if n == 0 {
		return ErrNotAVersion
	}
	return nil
}

// VersionForModule returns a stored version that uses module hash, with its canonical manifest. A
// module shared by several versions returns one of them: the module is what matters to the caller.
func (s *Store) VersionForModule(ctx context.Context, moduleHash string) (FunctionVersion, error) {
	var v FunctionVersion
	err := s.db.QueryRowContext(ctx, `
		SELECT name, version, scope, description, input_ref, output_ref, side_effects, risk_class,
		       manifest_hash, module_hash, manifest::text, signer, signature
		  FROM function_versions WHERE module_hash = $1
		 ORDER BY stored_at, name, version LIMIT 1`, moduleHash).Scan(
		&v.Name, &v.Version, &v.Scope, &v.Description, &v.Input, &v.Output, &v.SideEffects, &v.RiskClass,
		&v.ManifestHash, &v.ModuleHash, &v.Manifest, &v.Signer, &v.Signature)
	if errors.Is(err, sql.ErrNoRows) {
		return FunctionVersion{}, fmt.Errorf("%s: %w", moduleHash, ErrFunctionNotFound)
	}
	if err != nil {
		return FunctionVersion{}, fmt.Errorf("version for module: %w", err)
	}
	return v, nil
}

// ListVersions returns every stored version of name, oldest first (without module bytes).
func (s *Store) ListVersions(ctx context.Context, name string) ([]FunctionVersion, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT name, version, scope, description, input_ref, output_ref, side_effects, risk_class,
		       manifest_hash, module_hash, manifest::text, signer, signature
		  FROM function_versions WHERE name = $1
		 ORDER BY major, minor, patch`, name)
	if err != nil {
		return nil, fmt.Errorf("list versions: %w", err)
	}
	defer rows.Close()
	var out []FunctionVersion
	for rows.Next() {
		var v FunctionVersion
		if err := rows.Scan(&v.Name, &v.Version, &v.Scope, &v.Description, &v.Input, &v.Output, &v.SideEffects,
			&v.RiskClass, &v.ManifestHash, &v.ModuleHash, &v.Manifest, &v.Signer, &v.Signature); err != nil {
			return nil, fmt.Errorf("read version: %w", err)
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// PinnedRoutes returns the routes that pin name, in name order.
func (s *Store) PinnedRoutes(ctx context.Context, name string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT route FROM function_pins WHERE name = $1 ORDER BY route`, name)
	if err != nil {
		return nil, fmt.Errorf("pinned routes: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// UpgradeAttempt is one automatic patch-upgrade attempt.
type UpgradeAttempt struct {
	Route, Name, FromHash, ToHash, Outcome, Detail string
	AttemptedAt                                    time.Time
}

// RecordUpgradeAttempt records an attempt as "upgraded" or "blocked", with the reason.
func (s *Store) RecordUpgradeAttempt(ctx context.Context, a UpgradeAttempt) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO function_upgrade_attempts (route, name, from_hash, to_hash, outcome, detail)
		VALUES ($1, $2, $3, $4, $5, $6)`, a.Route, a.Name, a.FromHash, a.ToHash, a.Outcome, a.Detail)
	if err != nil {
		return fmt.Errorf("record upgrade attempt: %w", err)
	}
	return nil
}

// UpgradeAttempts returns a route's attempts for name, oldest first.
func (s *Store) UpgradeAttempts(ctx context.Context, route, name string) ([]UpgradeAttempt, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT route, name, from_hash, to_hash, outcome, detail, attempted_at
		  FROM function_upgrade_attempts WHERE route = $1 AND name = $2 ORDER BY id`, route, name)
	if err != nil {
		return nil, fmt.Errorf("upgrade attempts: %w", err)
	}
	defer rows.Close()
	var out []UpgradeAttempt
	for rows.Next() {
		var a UpgradeAttempt
		if err := rows.Scan(&a.Route, &a.Name, &a.FromHash, &a.ToHash, &a.Outcome, &a.Detail, &a.AttemptedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
