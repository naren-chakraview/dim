package pgstore

import (
	"context"
	"database/sql"
	"fmt"
)

// SourceState is one pull source's durable state: its cursor, and the records it has emitted.
// It replaces the SQLite checkpoint file (M7.2 carry-forward). Semantics match that file: a
// missing cursor means "read from the configured start"; a record is already emitted only when
// the same version (same id and modified time) was emitted.
type SourceState struct {
	db     *sql.DB
	source string
}

// Source returns the state handle for the named pull source.
func (s *Store) Source(name string) *SourceState {
	return &SourceState{db: s.db, source: name}
}

// Cursor returns the source's checkpoint, and whether one exists.
func (c *SourceState) Cursor(ctx context.Context) (string, bool, error) {
	var cur string
	err := c.db.QueryRowContext(ctx,
		`SELECT cursor FROM source_checkpoints WHERE source = $1`, c.source).Scan(&cur)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("read checkpoint: %w", err)
	}
	return cur, true, nil
}

// SetCursor writes the checkpoint.
func (c *SourceState) SetCursor(ctx context.Context, cursor string) error {
	_, err := c.db.ExecContext(ctx, `INSERT INTO source_checkpoints (source, cursor, updated_at)
		VALUES ($1, $2, now())
		ON CONFLICT (source) DO UPDATE SET cursor = EXCLUDED.cursor, updated_at = now()`, c.source, cursor)
	if err != nil {
		return fmt.Errorf("write checkpoint: %w", err)
	}
	return nil
}

// AlreadyEmitted reports whether this exact version of a record has been emitted. A changed
// record (new modified time) is emitted again.
func (c *SourceState) AlreadyEmitted(ctx context.Context, id, modified string) (bool, error) {
	var m string
	err := c.db.QueryRowContext(ctx,
		`SELECT modified FROM source_seen WHERE source = $1 AND record_id = $2`, c.source, id).Scan(&m)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read seen records: %w", err)
	}
	return m == modified, nil
}

// MarkEmitted records that this version of a record was emitted.
func (c *SourceState) MarkEmitted(ctx context.Context, id, modified string) error {
	_, err := c.db.ExecContext(ctx, `INSERT INTO source_seen (source, record_id, modified)
		VALUES ($1, $2, $3)
		ON CONFLICT (source, record_id) DO UPDATE SET modified = EXCLUDED.modified`, c.source, id, modified)
	if err != nil {
		return fmt.Errorf("record emitted record: %w", err)
	}
	return nil
}
