package pgstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ErrNoSuccessfulCall refuses a report that no successful call of the module supports.
var ErrNoSuccessfulCall = errors.New("no successful call of this module for this correlation_id")

// ErrReportConflict refuses a report whose count differs from the one already recorded for the same
// correlation ID. The first report stands.
var ErrReportConflict = errors.New("a different count is already recorded for this correlation_id")

// RecordSuccess notes that a call of the module succeeded for a correlation ID. A repeat is a no-op.
func (s *Store) RecordSuccess(ctx context.Context, moduleHash, correlationID string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO function_successes (module_hash, correlation_id)
		VALUES ($1, $2) ON CONFLICT DO NOTHING`, moduleHash, correlationID)
	if err != nil {
		return fmt.Errorf("record success: %w", err)
	}
	return nil
}

// ReportAvoided records that the harness skipped count model calls for a successful call of the
// module under correlationID. It returns "recorded" when the report is new, and "already_recorded"
// when the same report was made before. Both are checked in one transaction.
func (s *Store) ReportAvoided(ctx context.Context, moduleHash, correlationID string, count int64) (string, error) {
	if count < 1 {
		return "", fmt.Errorf("count must be at least 1")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("report: %w", err)
	}
	defer tx.Rollback()

	var one int
	err = tx.QueryRowContext(ctx, `
		SELECT 1 FROM function_successes WHERE module_hash = $1 AND correlation_id = $2`,
		moduleHash, correlationID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNoSuccessfulCall
	}
	if err != nil {
		return "", fmt.Errorf("report: %w", err)
	}

	var prior int64
	err = tx.QueryRowContext(ctx, `
		SELECT count FROM model_call_reports WHERE module_hash = $1 AND correlation_id = $2`,
		moduleHash, correlationID).Scan(&prior)
	if err == nil {
		if prior != count {
			return "", ErrReportConflict
		}
		return "already_recorded", tx.Commit()
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("report: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO model_call_reports (module_hash, correlation_id, count) VALUES ($1, $2, $3)`,
		moduleHash, correlationID, count); err != nil {
		return "", fmt.Errorf("report: %w", err)
	}
	// The usage row exists once the module has been called; create it if a report comes first.
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO function_usage (module_hash, name, model_calls_avoided)
		SELECT $1, name, $2 FROM function_versions WHERE module_hash = $1 LIMIT 1
		ON CONFLICT (module_hash) DO UPDATE
		   SET model_calls_avoided = function_usage.model_calls_avoided + EXCLUDED.model_calls_avoided,
		       updated_at = now()`,
		moduleHash, count); err != nil {
		return "", fmt.Errorf("report: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("report: %w", err)
	}
	return "recorded", nil
}

// PurgeSuccesses deletes success rows recorded before the cutoff. A report needs its success row, so
// a report older than the window is refused.
func (s *Store) PurgeSuccesses(ctx context.Context, before time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM function_successes WHERE succeeded_at < $1`, before.UTC())
	if err != nil {
		return 0, fmt.Errorf("purge successes: %w", err)
	}
	return res.RowsAffected()
}
