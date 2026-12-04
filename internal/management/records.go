package management

import (
	"context"
	"errors"
	"time"

	"github.com/naren-chakraview/dim/internal/pgstore"
)

// The read tools serve records the daemon kept (the records block of a route). They read the
// instance database and never write it. A record is returned only while its retention lasts.

const (
	defaultListLimit = 100
	maxListLimit     = 500
)

var errNoDatabase = errors.New("records are kept in the instance database: this instance has none configured")

// ListRecords returns the unexpired records of one schema, oldest first. An empty route matches
// every route. A zero since means no lower bound.
func (s *Service) ListRecords(ctx context.Context, schema, route string, since time.Time, limit int) ([]pgstore.StoredRecord, error) {
	if err := s.allowRead(); err != nil {
		return nil, err
	}
	if s.store == nil {
		return nil, errNoDatabase
	}
	if schema == "" {
		return nil, &ValidationError{Msg: "schema is required"}
	}
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		return nil, &ValidationError{Msg: "limit must be at most 500"}
	}
	return s.store.ListRecords(ctx, schema, route, since, limit)
}

// GetRecord returns the unexpired records with this schema and record ID.
func (s *Service) GetRecord(ctx context.Context, schema, recordID string) ([]pgstore.StoredRecord, error) {
	if err := s.allowRead(); err != nil {
		return nil, err
	}
	if s.store == nil {
		return nil, errNoDatabase
	}
	if schema == "" || recordID == "" {
		return nil, &ValidationError{Msg: "schema and id are required"}
	}
	return s.store.RecordsByKey(ctx, schema, recordID)
}

// Lineage returns where each kept record with this ID came from: the route, route version and
// contract version dim recorded when it delivered the record. Vendor lineage is not recorded, so
// this is dim's first observation, not the source's own chain.
func (s *Service) Lineage(ctx context.Context, recordID string) ([]pgstore.StoredRecord, error) {
	if err := s.allowRead(); err != nil {
		return nil, err
	}
	if s.store == nil {
		return nil, errNoDatabase
	}
	if recordID == "" {
		return nil, &ValidationError{Msg: "record_id is required"}
	}
	return s.store.RecordsByID(ctx, recordID)
}
