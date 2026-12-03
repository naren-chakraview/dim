package pgstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
)

// ErrNotFound is returned when a connection or route does not exist.
var ErrNotFound = errors.New("not found")

// Connection is a named external system.
type Connection struct {
	Name      string
	Kind      string
	Settings  json.RawMessage
	Disabled  bool
	UpdatedAt time.Time
}

// PutConnection creates or replaces a connection, and enables it. Callers validate kind and
// settings first; this stores what it is given.
func (s *Store) PutConnection(ctx context.Context, name, kind string, settings json.RawMessage) error {
	if _, err := s.db.ExecContext(ctx, `INSERT INTO connections (name, kind, settings, disabled, updated_at)
		VALUES ($1, $2, $3, false, now())
		ON CONFLICT (name) DO UPDATE SET kind = EXCLUDED.kind, settings = EXCLUDED.settings,
			disabled = false, updated_at = now()`, name, kind, []byte(settings)); err != nil {
		return fmt.Errorf("put connection %q: %w", name, err)
	}
	return nil
}

// GetConnection returns a connection, or ErrNotFound.
func (s *Store) GetConnection(ctx context.Context, name string) (Connection, error) {
	var c Connection
	var settings []byte
	err := s.db.QueryRowContext(ctx, `SELECT name, kind, settings, disabled, updated_at
		FROM connections WHERE name = $1`, name).Scan(&c.Name, &c.Kind, &settings, &c.Disabled, &c.UpdatedAt)
	if err == sql.ErrNoRows {
		return Connection{}, ErrNotFound
	}
	if err != nil {
		return Connection{}, fmt.Errorf("get connection %q: %w", name, err)
	}
	c.Settings = settings
	return c, nil
}

// DisableConnection marks a connection disabled. It is kept, not deleted.
func (s *Store) DisableConnection(ctx context.Context, name string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE connections SET disabled = true, updated_at = now() WHERE name = $1`, name)
	if err != nil {
		return fmt.Errorf("disable connection %q: %w", name, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// RouteRecord is a route's recorded state: its current version and status.
type RouteRecord struct {
	Name        string
	Version     int
	VersionHash string
	State       string
	Definition  config.RouteSpec
}

// PutRoute records a route's definition as a new version if it changed, and makes it active. This
// is the management API's write: it re-enables a disabled route.
func (s *Store) PutRoute(ctx context.Context, name string, spec config.RouteSpec) (RouteRecord, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return RouteRecord{}, fmt.Errorf("put route %q: begin: %w", name, err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, routesLockKey); err != nil {
		return RouteRecord{}, fmt.Errorf("put route %q: lock: %w", name, err)
	}
	if err := recordOne(ctx, tx, name, spec, true, originAPI); err != nil {
		return RouteRecord{}, err
	}
	if err := tx.Commit(); err != nil {
		return RouteRecord{}, fmt.Errorf("put route %q: commit: %w", name, err)
	}
	return s.GetRoute(ctx, name)
}

// DisableRoute marks a route disabled. Its versions are kept. A file load does not re-enable it.
func (s *Store) DisableRoute(ctx context.Context, name string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE route_status SET state = 'disabled', updated_at = now()
		WHERE route_name = $1`, name)
	if err != nil {
		return fmt.Errorf("disable route %q: %w", name, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// GetRoute returns a route's current recorded version and status, or ErrNotFound.
func (s *Store) GetRoute(ctx context.Context, name string) (RouteRecord, error) {
	var r RouteRecord
	var def []byte
	err := s.db.QueryRowContext(ctx, `SELECT st.route_name, v.version, v.version_hash, st.state, v.definition
		FROM route_status st JOIN routes v ON v.name = st.route_name AND v.version = st.current_version
		WHERE st.route_name = $1`, name).Scan(&r.Name, &r.Version, &r.VersionHash, &r.State, &def)
	if err == sql.ErrNoRows {
		return RouteRecord{}, ErrNotFound
	}
	if err != nil {
		return RouteRecord{}, fmt.Errorf("get route %q: %w", name, err)
	}
	if err := json.Unmarshal(def, &r.Definition); err != nil {
		return RouteRecord{}, fmt.Errorf("get route %q: decode: %w", name, err)
	}
	return r, nil
}

// RouteStates returns every recorded route with its current version and status: active and
// disabled. The daemon polls it to bring its running routes in line with the database.
func (s *Store) RouteStates(ctx context.Context) (map[string]RouteRecord, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT st.route_name, v.version, v.version_hash, st.state, v.definition
		FROM route_status st JOIN routes v ON v.name = st.route_name AND v.version = st.current_version`)
	if err != nil {
		return nil, fmt.Errorf("list route states: %w", err)
	}
	defer rows.Close()
	out := make(map[string]RouteRecord)
	for rows.Next() {
		var r RouteRecord
		var def []byte
		if err := rows.Scan(&r.Name, &r.Version, &r.VersionHash, &r.State, &def); err != nil {
			return nil, fmt.Errorf("list route states: scan: %w", err)
		}
		if err := json.Unmarshal(def, &r.Definition); err != nil {
			return nil, fmt.Errorf("list route states: decode %q: %w", r.Name, err)
		}
		out[r.Name] = r
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list route states: %w", err)
	}
	return out, nil
}
