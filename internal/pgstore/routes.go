package pgstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/lib/pq"
	"github.com/naren-chakraview/dim/internal/config"
	"gopkg.in/yaml.v3"
)

// routesLockKey serialises route recording across daemons that start together.
const routesLockKey = 0x64696d72 // "dimr"

// RecordRoutes records the routes the daemon loaded from its file. A route whose canonical hash
// differs from its latest recorded version gets a new version; an unchanged route is not
// re-recorded. Each recorded route is marked active with its current version. A route the
// database knows but the file no longer has is marked stopped, and its history is kept.
// The whole recording is one transaction.
func (s *Store) RecordRoutes(ctx context.Context, routes map[string]config.RouteSpec) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("record routes: begin: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, routesLockKey); err != nil {
		return fmt.Errorf("record routes: lock: %w", err)
	}

	names := make([]string, 0, len(routes))
	for name := range routes {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		if name == "" {
			return fmt.Errorf("record routes: a route has an empty name")
		}
		if err := recordOne(ctx, tx, name, routes[name], false, originFile); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, `UPDATE route_status SET state = 'stopped', updated_at = now()
		WHERE state = 'active' AND origin = 'file' AND NOT (route_name = ANY($1))`, pq.Array(names)); err != nil {
		return fmt.Errorf("record routes: stop removed: %w", err)
	}
	return tx.Commit()
}

// RecordRoute records one route's definition, as a reload applies it. Other routes are left as
// they are. It is a single transaction under the same lock as RecordRoutes.
func (s *Store) RecordRoute(ctx context.Context, name string, spec config.RouteSpec) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("record route %q: begin: %w", name, err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1)`, routesLockKey); err != nil {
		return fmt.Errorf("record route %q: lock: %w", name, err)
	}
	if err := recordOne(ctx, tx, name, spec, false, originFile); err != nil {
		return err
	}
	return tx.Commit()
}

// recordOne records a route's current definition inside tx: a new version if its hash differs
// from the latest recorded one, and its status set with that version. A disabled route stays
// disabled, unless force is set (the management API re-enabling it). File loads never force.
// The origins a route status can carry. See migration 0003.
const (
	originFile = "file"
	originAPI  = "api"
)

func recordOne(ctx context.Context, tx *sql.Tx, name string, spec config.RouteSpec, force bool, origin string) error {
	rv, err := config.ComputeRouteVersion(&spec)
	if err != nil {
		return fmt.Errorf("record route %q: %w", name, err)
	}

	var latest int
	var latestHash string
	err = tx.QueryRowContext(ctx, `SELECT version, version_hash FROM routes
		WHERE name = $1 ORDER BY version DESC LIMIT 1`, name).Scan(&latest, &latestHash)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("record route %q: read latest: %w", name, err)
	}

	current := latest
	if err == sql.ErrNoRows || latestHash != rv.Hash {
		def, err := json.Marshal(spec)
		if err != nil {
			return fmt.Errorf("record route %q: encode: %w", name, err)
		}
		current = latest + 1
		if _, err := tx.ExecContext(ctx, `INSERT INTO routes (name, version, version_hash, definition)
			VALUES ($1, $2, $3, $4)`, name, current, rv.Hash, def); err != nil {
			return fmt.Errorf("record route %q: insert version: %w", name, err)
		}
	}

	if _, err := tx.ExecContext(ctx, `INSERT INTO route_status (route_name, current_version, state, origin, updated_at)
		VALUES ($1, $2, 'active', $4, now())
		ON CONFLICT (route_name) DO UPDATE SET current_version = EXCLUDED.current_version,
			state = CASE WHEN $3 OR route_status.state <> 'disabled' THEN 'active' ELSE 'disabled' END,
			origin = EXCLUDED.origin, updated_at = now()`, name, current, force, origin); err != nil {
		return fmt.Errorf("record route %q: status: %w", name, err)
	}
	return nil
}

// ExportRoute returns YAML for the current recorded definition of one route, for audit. The
// YAML is a fragment (routes: {name: spec}); it does not include the sources and sinks the route
// names. It is a read path only: Postgres remains the record of truth.
func (s *Store) ExportRoute(ctx context.Context, name string) ([]byte, error) {
	var version int
	var hash string
	var def []byte
	err := s.db.QueryRowContext(ctx, `SELECT version, version_hash, definition FROM routes
		WHERE name = $1 ORDER BY version DESC LIMIT 1`, name).Scan(&version, &hash, &def)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("export route %q: no recorded version", name)
	}
	if err != nil {
		return nil, fmt.Errorf("export route %q: %w", name, err)
	}

	var spec config.RouteSpec
	if err := json.Unmarshal(def, &spec); err != nil {
		return nil, fmt.Errorf("export route %q: decode: %w", name, err)
	}
	body, err := yaml.Marshal(map[string]config.RouteSpec{name: spec})
	if err != nil {
		return nil, fmt.Errorf("export route %q: encode YAML: %w", name, err)
	}
	header := fmt.Sprintf("# dim route export (audit copy). Route %s, version %d, version_hash %s.\n"+
		"# Postgres is the record of truth. Sources and sinks are not included.\n", name, version, hash)
	return append([]byte(header), body...), nil
}
