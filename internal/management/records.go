package management

import (
	"context"
	"errors"
	"time"

	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/naren-chakraview/dim/internal/recordquery"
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

// ReadLimits bounds one aggregate_records or query_records request. A zero value means the default.
type ReadLimits struct {
	MaxRows int           // the most rows or records in one answer
	Timeout time.Duration // the most time one request may take
}

// The limits when the instance sets none.
const (
	DefaultMaxRows     = 500
	DefaultReadTimeout = 5 * time.Second
)

// WithReadLimits returns a copy of the service with these limits.
func (s *Service) WithReadLimits(l ReadLimits) *Service {
	c := *s
	c.limits = l
	return &c
}

func (s *Service) readLimits() ReadLimits {
	l := s.limits
	if l.MaxRows == 0 {
		l.MaxRows = DefaultMaxRows
	}
	if l.Timeout == 0 {
		l.Timeout = DefaultReadTimeout
	}
	return l
}

// AggregateRecords filters, groups and measures kept records (design/records-read-api.md). The role is
// checked first, then the request, and only then is the database used.
func (s *Service) AggregateRecords(ctx context.Context, request []byte) (map[string]any, error) {
	if err := s.allowRead(); err != nil {
		return nil, err
	}
	limits := s.readLimits()
	q, err := recordquery.ParseAggregate(request, limits.MaxRows)
	if err != nil {
		return nil, requestError(err)
	}
	if s.store == nil {
		return nil, errNoDatabase
	}
	res, err := s.store.AggregateRecords(ctx, q, limits.Timeout)
	if err != nil {
		return nil, err
	}
	rows := make([]map[string]any, 0, len(res.Rows))
	for _, r := range res.Rows {
		row := map[string]any{}
		for i, f := range q.GroupBy {
			row[f.Name] = r[i]
		}
		for i, m := range q.Measures {
			row[m.Name] = r[len(q.GroupBy)+i]
		}
		rows = append(rows, row)
	}
	out := coverageJSON(q.Record, res.Coverage)
	out["rows"], out["truncated"] = rows, res.Truncated
	return out, nil
}

// QueryRecords finds the records under a figure, a page at a time.
func (s *Service) QueryRecords(ctx context.Context, request []byte) (map[string]any, error) {
	if err := s.allowRead(); err != nil {
		return nil, err
	}
	limits := s.readLimits()
	q, err := recordquery.ParseQuery(request, limits.MaxRows)
	if err != nil {
		return nil, requestError(err)
	}
	if s.store == nil {
		return nil, errNoDatabase
	}
	res, err := s.store.QueryRecords(ctx, q, limits.Timeout)
	if err != nil {
		return nil, err
	}
	records := make([]map[string]any, 0, len(res.Records))
	for _, r := range res.Records {
		rec := map[string]any{
			"record_id":        r.RecordID,
			"route":            r.Route,
			"route_version":    r.RouteVersion,
			"contract_version": r.ContractVersion,
			"ingested_at":      r.IngestedAt.Format(time.RFC3339Nano),
		}
		if len(q.Fields) == 0 {
			rec["body"] = r.Body
		} else {
			fields := map[string]any{}
			for i, f := range q.Fields {
				fields[f.Name] = r.Fields[i]
			}
			rec["fields"] = fields
		}
		records = append(records, rec)
	}
	out := coverageJSON(q.Record, res.Coverage)
	out["records"], out["truncated"], out["next_cursor"] = records, res.NextCursor != "", nil
	if res.NextCursor != "" {
		out["next_cursor"] = res.NextCursor
	}
	return out, nil
}

// requestError makes a refused request a ValidationError.
func requestError(err error) error {
	var refused *recordquery.Error
	if errors.As(err, &refused) {
		return &ValidationError{Msg: refused.Msg}
	}
	return err
}

// coverageJSON renders where an answer came from.
func coverageJSON(record string, c pgstore.Coverage) map[string]any {
	routes := c.Routes
	if routes == nil {
		routes = []string{}
	}
	return map[string]any{
		"as_of":   c.AsOf.Format(time.RFC3339Nano),
		"lineage": map[string]any{"routes": routes, "contract": record, "records": c.Records},
	}
}
