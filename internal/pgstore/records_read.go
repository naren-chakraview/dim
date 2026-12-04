package pgstore

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// StoredRecord is a kept record as read back for the read tools. Expired rows are never returned,
// even before the purge has deleted them.
type StoredRecord struct {
	Route           string
	Schema          string
	RecordID        string
	RouteVersion    string
	ContractVersion string
	Headers         map[string]interface{}
	Body            interface{}
	IngestedAt      time.Time
	FunctionHash    string // the producing function's module hash; "" when no function produced it
}

// ListRecords returns the unexpired records of one schema, oldest first. An empty route matches
// every route; since includes records ingested at that instant. limit bounds the page.
func (s *Store) ListRecords(ctx context.Context, schema, route string, since time.Time, limit int) ([]StoredRecord, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT route, schema_name, record_id, route_version, contract_version, headers::text, body::text, ingested_at, COALESCE(function_hash, '')
		  FROM records
		 WHERE schema_name = $1
		   AND ($2 = '' OR route = $2)
		   AND ingested_at >= $3
		   AND expires_at > now()
		 ORDER BY ingested_at, record_id
		 LIMIT $4`, schema, route, since.UTC(), limit)
	if err != nil {
		return nil, fmt.Errorf("list records: %w", err)
	}
	defer rows.Close()
	return scanStored(rows)
}

// RecordsByID returns the unexpired records with this record ID, across schemas and routes.
func (s *Store) RecordsByID(ctx context.Context, recordID string) ([]StoredRecord, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT route, schema_name, record_id, route_version, contract_version, headers::text, body::text, ingested_at, COALESCE(function_hash, '')
		  FROM records
		 WHERE record_id = $1 AND expires_at > now()
		 ORDER BY ingested_at, route`, recordID)
	if err != nil {
		return nil, fmt.Errorf("records by id: %w", err)
	}
	defer rows.Close()
	return scanStored(rows)
}

func scanStored(rows interface {
	Next() bool
	Scan(...interface{}) error
	Err() error
}) ([]StoredRecord, error) {
	out := []StoredRecord{}
	for rows.Next() {
		var r StoredRecord
		var headers, body string
		if err := rows.Scan(&r.Route, &r.Schema, &r.RecordID, &r.RouteVersion, &r.ContractVersion, &headers, &body, &r.IngestedAt, &r.FunctionHash); err != nil {
			return nil, fmt.Errorf("read record: %w", err)
		}
		if err := json.Unmarshal([]byte(headers), &r.Headers); err != nil {
			return nil, fmt.Errorf("decode record headers: %w", err)
		}
		if err := json.Unmarshal([]byte(body), &r.Body); err != nil {
			return nil, fmt.Errorf("decode record body: %w", err)
		}
		r.IngestedAt = r.IngestedAt.UTC()
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read records: %w", err)
	}
	return out, nil
}

// RecordsByKey returns the unexpired records with this schema and record ID. A record is keyed by
// route as well, so one schema and ID can match more than one route.
func (s *Store) RecordsByKey(ctx context.Context, schema, recordID string) ([]StoredRecord, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT route, schema_name, record_id, route_version, contract_version, headers::text, body::text, ingested_at, COALESCE(function_hash, '')
		  FROM records
		 WHERE schema_name = $1 AND record_id = $2 AND expires_at > now()
		 ORDER BY ingested_at, route`, schema, recordID)
	if err != nil {
		return nil, fmt.Errorf("records by key: %w", err)
	}
	defer rows.Close()
	return scanStored(rows)
}
