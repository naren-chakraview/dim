package pgstore

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// RecordRow is one record delivered to a route's output sink. Records are kept only for routes
// that declare a records block; the retention window is set per route.
type RecordRow struct {
	Route           string
	Schema          string // the route's first contract ID, or "" when it declares none
	RecordID        string // the message correlation ID: stable for one version of a source record
	FunctionHash    string // sha256:<hex> of the function that produced the record; "" when none did
	RouteVersion    string
	ContractVersion string
	Headers         map[string]interface{}
	Body            interface{}
	IngestedAt      time.Time
	ExpiresAt       time.Time
}

// PutRecord stores a delivered record. A repeat delivery of the same route, schema and record ID
// is ignored: the first write is kept, so a re-delivery cannot change what was stored.
func (s *Store) PutRecord(ctx context.Context, rec RecordRow) error {
	headers := rec.Headers
	if headers == nil {
		headers = map[string]interface{}{}
	}
	hb, err := json.Marshal(headers)
	if err != nil {
		return fmt.Errorf("encode record headers: %w", err)
	}
	bb, err := json.Marshal(rec.Body)
	if err != nil {
		return fmt.Errorf("encode record body: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO records (route, schema_name, record_id, route_version, contract_version,
		                     headers, body, ingested_at, expires_at, function_hash)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10, ''))
		ON CONFLICT (route, schema_name, record_id) DO NOTHING`,
		rec.Route, rec.Schema, rec.RecordID, rec.RouteVersion, rec.ContractVersion,
		hb, bb, rec.IngestedAt.UTC(), rec.ExpiresAt.UTC(), rec.FunctionHash)
	if err != nil {
		return fmt.Errorf("store record %s/%s: %w", rec.Route, rec.RecordID, err)
	}
	return nil
}

// PurgeExpiredRecords deletes records whose retention ended at or before now, and returns how many.
func (s *Store) PurgeExpiredRecords(ctx context.Context, now time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM records WHERE expires_at <= $1`, now.UTC())
	if err != nil {
		return 0, fmt.Errorf("purge expired records: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("purge expired records: %w", err)
	}
	return n, nil
}
