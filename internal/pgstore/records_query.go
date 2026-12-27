package pgstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/lib/pq"
	"github.com/naren-chakraview/dim/internal/recordquery"
)

// The SQL here is built from fixed text only. Every field path, value and limit is a parameter, and a
// path comes from the canonical schema, not from the caller (internal/recordquery).

// ErrTimeLimit is a request that reached its time limit. It has no result: part of one would look whole.
var ErrTimeLimit = errors.New("the request reached its time limit and gives no result: narrow it with where")

// BadRecordError is a kept record that a request needs and that does not fit its contract.
type BadRecordError struct{ Msg string }

func (e *BadRecordError) Error() string { return e.Msg }

// Coverage says what an answer was read from.
type Coverage struct {
	AsOf    time.Time
	Routes  []string // route@version
	Records int64    // how many records met the conditions
}

// AggregateResult is the answer to an aggregate. Each row has the keys in the order of GroupBy, then the
// figures in the order of Measures, as JSON.
type AggregateResult struct {
	Coverage
	Rows      [][]json.RawMessage
	Truncated bool
}

// QueriedRecord is one record found by a query. Fields has the fields asked for, in order; Body has the
// whole record when none was.
type QueriedRecord struct {
	RecordID        string
	Route           string
	RouteVersion    string
	ContractVersion string
	IngestedAt      time.Time
	Body            json.RawMessage
	Fields          []json.RawMessage
}

// QueryResult is one page. NextCursor is "" on the last.
type QueryResult struct {
	Coverage
	Records    []QueriedRecord
	NextCursor string
}

type sqlArgs struct{ values []any }

// add gives a parameter for v.
func (a *sqlArgs) add(v any) string {
	a.values = append(a.values, v)
	return fmt.Sprintf("$%d", len(a.values))
}

// latest is the kept records of one schema, each once at its latest version: the one read last. A record
// is known by its source, and by its type when it has one, not by the route that delivered it.
func latest(a *sqlArgs, record string) string {
	return `latest AS (
	SELECT DISTINCT ON (src_system, src_id, src_type) *
	  FROM (SELECT body #>> '{source,system}' AS src_system, body #>> '{source,id}' AS src_id,
	               COALESCE(body ->> 'type', '') AS src_type,
	               route, route_version, contract_version, record_id, ingested_at, body
	          FROM records
	         WHERE schema_name = ` + a.add(record) + ` AND expires_at > now()) kept
	 ORDER BY src_system, src_id, src_type, ingested_at DESC, record_id DESC, route)`
}

// from is where a field is read: the document, or the list's entry.
func from(f recordquery.Field) string {
	if f.List != "" {
		return "entry"
	}
	return "body"
}

// raw reads a field as JSON, with a JSON null as null.
func raw(a *sqlArgs, f recordquery.Field) string {
	return "NULLIF(" + from(f) + " #> " + a.add(pq.Array(f.Path)) + "::text[], 'null'::jsonb)"
}

// typed reads a field as the SQL type it is compared and added up as. A number field that holds something
// else is an error in the database, so that it is never left out.
func typed(a *sqlArgs, f recordquery.Field) string {
	switch f.Kind {
	case recordquery.Number:
		return "(" + raw(a, f) + ")::numeric"
	case recordquery.Boolean:
		return "(" + raw(a, f) + ")::boolean"
	default:
		return "((" + from(f) + " #>> " + a.add(pq.Array(f.Path)) + `::text[]) COLLATE "C")`
	}
}

func sqlType(f recordquery.Field) string {
	switch f.Kind {
	case recordquery.Number:
		return "numeric"
	case recordquery.Boolean:
		return "boolean"
	default:
		return "text"
	}
}

var comparison = map[recordquery.Op]string{
	recordquery.LessThan: "<", recordquery.LessThanOrEqual: "<=",
	recordquery.GreaterThan: ">", recordquery.GreaterThanOrEqual: ">=",
	recordquery.Before: "<", recordquery.After: ">",
}

func condition(a *sqlArgs, c recordquery.Condition) string {
	switch c.Op {
	case recordquery.IsEmpty:
		return "((" + raw(a, c.Field) + " IS NULL OR " + raw(a, c.Field) + ` IN ('""'::jsonb, '[]'::jsonb)) = ` + a.add(c.Values[0]) + "::boolean)"
	case recordquery.Equals, recordquery.In:
		return "(" + typed(a, c.Field) + " = ANY(" + a.add(pq.Array(c.Values)) + "::" + sqlType(c.Field) + "[]))"
	default:
		return "(" + typed(a, c.Field) + " " + comparison[c.Op] + " " + a.add(c.Values[0]) + "::" + sqlType(c.Field) + ")"
	}
}

// split gives the conditions on the document and those on a list's entries, and the list.
func split(where []recordquery.Condition) (document, entries []recordquery.Condition, list string) {
	for _, c := range where {
		if c.Field.List == "" {
			document = append(document, c)
		} else {
			entries = append(entries, c)
			list = c.Field.List
		}
	}
	return document, entries, list
}

func conditions(a *sqlArgs, where []recordquery.Condition) string {
	parts := []string{"true"}
	for _, c := range where {
		parts = append(parts, condition(a, c))
	}
	return strings.Join(parts, " AND ")
}

// entriesOf is the entries of a document's list, as rows with one column, entry.
func entriesOf(a *sqlArgs, list string) string {
	return "jsonb_array_elements(NULLIF(body -> " + a.add(list) + "::text, 'null'::jsonb)) AS e(entry)"
}

// matched is the latest records that meet the conditions. A condition on a list's entries is met when one
// entry meets every such condition.
func matched(a *sqlArgs, record string, where []recordquery.Condition) string {
	document, entries, list := split(where)
	s := "WITH " + latest(a, record) + ",\nmatched AS (SELECT * FROM latest WHERE " + conditions(a, document)
	if list != "" {
		s += " AND EXISTS (SELECT 1 FROM " + entriesOf(a, list) + " WHERE " + conditions(a, entries) + ")"
	}
	return s + ")\n"
}

// read runs f in one read-only transaction that sees the records at one moment, within the time limit.
func (s *Store) read(ctx context.Context, record string, limit time.Duration, f func(ctx context.Context, tx *sql.Tx) error) error {
	limited, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	err := func() error {
		tx, err := s.db.BeginTx(limited, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
		if err != nil {
			return err
		}
		defer func() { _ = tx.Rollback() }()
		return f(limited, tx)
	}()
	var pqErr *pq.Error
	switch {
	case err == nil:
		return nil
	case limited.Err() != nil && ctx.Err() == nil:
		return ErrTimeLimit
	case errors.As(err, &pqErr) && pqErr.Code.Class() == "22": // data exception
		return &BadRecordError{Msg: fmt.Sprintf("a kept %s record does not fit its contract: a field this request reads holds something else (%s)", record, pqErr.Message)}
	}
	return err
}

// cover reads what the answer covers, and refuses to go on when a record cannot be told from others.
func cover(ctx context.Context, tx *sql.Tx, record string, where []recordquery.Condition) (Coverage, error) {
	a := &sqlArgs{}
	var c Coverage
	var nameless int64
	err := tx.QueryRowContext(ctx, matched(a, record, where)+`
		SELECT now(), (SELECT count(*) FROM latest WHERE src_system IS NULL OR src_id IS NULL),
		       (SELECT count(*) FROM matched),
		       (SELECT array_agg(DISTINCT route || '@' || route_version) FROM matched)`, a.values...).
		Scan(&c.AsOf, &nameless, &c.Records, pq.Array(&c.Routes))
	if err != nil {
		return c, err
	}
	if nameless > 0 {
		return c, &BadRecordError{Msg: fmt.Sprintf("a kept %s record does not fit its contract: it has no source system and id, so its versions cannot be told apart", record)}
	}
	if err := whole(ctx, tx, record); err != nil {
		return c, err
	}
	c.AsOf = c.AsOf.UTC()
	slices.Sort(c.Routes)
	return c, nil
}

// whole refuses to go on when a record is missing a field its contract requires. It looks at the latest
// version of every record, not only at those that meet the conditions: a condition on a missing field is not
// met, and the record would be left out with no sign of it.
func whole(ctx context.Context, tx *sql.Tx, record string) error {
	required, err := recordquery.RequiredFields(record)
	if err != nil {
		return err
	}
	a := &sqlArgs{}
	var route, id string
	var body []byte
	err = tx.QueryRowContext(ctx, "WITH "+latest(a, record)+`
		SELECT route, record_id, body FROM latest WHERE jsonb_path_exists(body, `+a.add(required.Path())+`::jsonpath)
		 ORDER BY route, record_id LIMIT 1`, a.values...).Scan(&route, &id, &body)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var v any
	if err := json.Unmarshal(body, &v); err != nil {
		return err
	}
	return &BadRecordError{Msg: fmt.Sprintf("a kept %s record does not fit its contract: record %q of route %q has no %q, which the contract requires",
		record, id, route, required.Missing(v))}
}

// AggregateRecords runs an aggregate within the time limit.
func (s *Store) AggregateRecords(ctx context.Context, q *recordquery.Aggregate, limit time.Duration) (*AggregateResult, error) {
	out := &AggregateResult{Rows: [][]json.RawMessage{}}
	err := s.read(ctx, q.Record, limit, func(ctx context.Context, tx *sql.Tx) error {
		var err error
		if out.Coverage, err = cover(ctx, tx, q.Record, q.Where); err != nil {
			return err
		}
		a := &sqlArgs{}
		text := aggregateSQL(a, q)
		rows, err := tx.QueryContext(ctx, text, a.values...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			row, err := scanJSON(rows, nil, len(q.GroupBy)+len(q.Measures))
			if err != nil {
				return err
			}
			out.Rows = append(out.Rows, row)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("aggregate records: %w", err)
	}
	if len(out.Rows) > q.Limit {
		out.Rows, out.Truncated = out.Rows[:q.Limit], true
	}
	return out, nil
}

// aggregateSQL groups all the matched records, and only then limits the groups. It asks for one group more
// than the limit, to know whether any is left out.
func aggregateSQL(a *sqlArgs, q *recordquery.Aggregate) string {
	with := matched(a, q.Record, q.Where)
	var columns, keys []string
	for i, f := range q.GroupBy {
		columns = append(columns, raw(a, f))
		keys = append(keys, fmt.Sprint(i+1))
	}
	for _, m := range q.Measures {
		switch {
		case m.Entries:
			columns = append(columns, "count(entry)")
		case m.Op == "count":
			columns = append(columns, "count(DISTINCT n)")
		case m.Op == "avg":
			// The factor makes Postgres keep the decimals when the sum is very large.
			columns = append(columns, "trim_scale(round(avg("+typed(a, m.Field)+" * 1.000000000000), 6))")
		default: // sum, min or max: the only others recordquery gives
			columns = append(columns, "trim_scale("+m.Op+"("+typed(a, m.Field)+"))")
		}
	}
	text := with + "SELECT " + strings.Join(columns, ", ") + " FROM (SELECT row_number() OVER () AS n, body FROM matched) m"
	if q.List != "" {
		_, entries, _ := split(q.Where)
		// A left join, so that a record with no entries is still there to count: its entry is null. With a
		// condition on the entries, matched has only records with an entry that meets it.
		text += " LEFT JOIN LATERAL " + entriesOf(a, q.List) + " ON true WHERE " + conditions(a, entries)
	}
	if len(keys) > 0 {
		text += " GROUP BY " + strings.Join(keys, ", ") + " ORDER BY " + strings.Join(keys, " NULLS FIRST, ") + " NULLS FIRST"
	}
	return text + " LIMIT " + a.add(q.Limit+1)
}

// scanJSON scans first into dest, then n columns whose text is JSON. Null is JSON null.
func scanJSON(rows *sql.Rows, dest []any, n int) ([]json.RawMessage, error) {
	text := make([]sql.NullString, n)
	for i := range text {
		dest = append(dest, &text[i])
	}
	if err := rows.Scan(dest...); err != nil {
		return nil, err
	}
	out := make([]json.RawMessage, n)
	for i, t := range text {
		out[i] = json.RawMessage("null")
		if t.Valid {
			out[i] = json.RawMessage(t.String)
		}
	}
	return out, nil
}

// QueryRecords runs a query within the time limit.
func (s *Store) QueryRecords(ctx context.Context, q *recordquery.Query, limit time.Duration) (*QueryResult, error) {
	out := &QueryResult{Records: []QueriedRecord{}}
	err := s.read(ctx, q.Record, limit, func(ctx context.Context, tx *sql.Tx) error {
		var err error
		if out.Coverage, err = cover(ctx, tx, q.Record, q.Where); err != nil {
			return err
		}
		a := &sqlArgs{}
		text := querySQL(a, q)
		rows, err := tx.QueryContext(ctx, text, a.values...)
		if err != nil {
			return err
		}
		defer rows.Close()
		var last string
		for rows.Next() {
			if len(out.Records) == q.Limit {
				out.NextCursor = last
				break
			}
			var r QueriedRecord
			var system, id, typ string
			dest := []any{&r.RecordID, &r.Route, &r.RouteVersion, &r.ContractVersion, &r.IngestedAt, &system, &id, &typ}
			sorts := make([]*string, len(q.Sort))
			for i := range sorts {
				dest = append(dest, &sorts[i])
			}
			values, err := scanJSON(rows, dest, max(1, len(q.Fields)))
			if err != nil {
				return err
			}
			if len(q.Fields) == 0 {
				r.Body = values[0]
			} else {
				r.Fields = values
			}
			r.IngestedAt = r.IngestedAt.UTC()
			out.Records = append(out.Records, r)
			last = q.NextCursor(sorts, system, id, typ)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("query records: %w", err)
	}
	return out, nil
}

// querySQL orders by the sort fields with null last, then by the record's identity, so that the order is
// total and a cursor marks one place in it. It asks for one record more than the page has.
func querySQL(a *sqlArgs, q *recordquery.Query) string {
	text := matched(a, q.Record, q.Where) + `SELECT record_id, route, route_version, contract_version, ingested_at, src_system, src_id, src_type`
	const identity = `src_system COLLATE "C", src_id COLLATE "C", src_type COLLATE "C"`
	var order []string
	for _, s := range q.Sort {
		text += ", (" + typed(a, s.Field) + ")::text"
		direction := " ASC"
		if s.Desc {
			direction = " DESC"
		}
		order = append(order, typed(a, s.Field)+direction+" NULLS LAST")
	}
	if len(q.Fields) == 0 {
		text += ", body"
	}
	for _, f := range q.Fields {
		text += ", " + raw(a, f)
	}
	text += " FROM matched"
	if q.After != nil {
		text += " WHERE " + after(a, q, identity)
	}
	return text + " ORDER BY " + strings.Join(append(order, identity), ", ") + " LIMIT " + a.add(q.Limit+1)
}

// after is the records that come after the cursor: past it on one sort field and level with it on those
// before, or level on all of them and past it by identity.
func after(a *sqlArgs, q *recordquery.Query, identity string) string {
	level := "true"
	var ways []string
	for i, s := range q.Sort {
		value := q.After.Values[i]
		if value != nil { // nothing on this field comes after null
			past := " > "
			if s.Desc {
				past = " < "
			}
			ways = append(ways, "("+level+" AND ("+typed(a, s.Field)+past+a.add(*value)+"::"+sqlType(s.Field)+" OR "+typed(a, s.Field)+" IS NULL))")
		}
		level += " AND " + typed(a, s.Field) + " IS NOT DISTINCT FROM " + a.add(value) + "::" + sqlType(s.Field)
	}
	ways = append(ways, "("+level+" AND ("+identity+") > ("+a.add(q.After.System)+", "+a.add(q.After.ID)+", "+a.add(q.After.Type)+"))")
	return "(" + strings.Join(ways, " OR ") + ")"
}
