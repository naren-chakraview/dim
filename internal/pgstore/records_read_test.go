package pgstore

import (
	"context"
	"testing"
	"time"
)

func putRec(t *testing.T, s *Store, route, schema, id string, ingested time.Time, retention time.Duration) {
	t.Helper()
	r := sampleRecord(route, id, ingested, retention)
	r.Schema = schema
	if err := s.PutRecord(context.Background(), r); err != nil {
		t.Fatal(err)
	}
}

// Listing returns only the requested schema, oldest first, and honours the route filter.
func TestListRecordsFiltersBySchemaAndRoute(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	putRec(t, s, "invoices", "invoice.v1", "b", now.Add(-time.Minute), time.Hour)
	putRec(t, s, "invoices", "invoice.v1", "a", now.Add(-2*time.Minute), time.Hour)
	putRec(t, s, "payments", "invoice.v1", "c", now, time.Hour)
	putRec(t, s, "invoices", "payment.v1", "d", now, time.Hour)

	all, err := s.ListRecords(ctx, "invoice.v1", "", now.Add(-time.Hour), 100)
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(all); got != "a,b,c" {
		t.Fatalf("all invoice.v1 = %s, want a,b,c (oldest first, schema filtered)", got)
	}
	one, err := s.ListRecords(ctx, "invoice.v1", "invoices", now.Add(-time.Hour), 100)
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(one); got != "a,b" {
		t.Fatalf("invoices route = %s, want a,b", got)
	}
}

// since is inclusive, and limit bounds the page.
func TestListRecordsSinceAndLimit(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	putRec(t, s, "invoices", "invoice.v1", "a", now.Add(-2*time.Minute), time.Hour)
	putRec(t, s, "invoices", "invoice.v1", "b", now.Add(-time.Minute), time.Hour)
	putRec(t, s, "invoices", "invoice.v1", "c", now, time.Hour)

	since, err := s.ListRecords(ctx, "invoice.v1", "", now.Add(-time.Minute), 100)
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(since); got != "b,c" {
		t.Fatalf("since = %s, want b,c", got)
	}
	page, err := s.ListRecords(ctx, "invoice.v1", "", now.Add(-time.Hour), 2)
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(page); got != "a,b" {
		t.Fatalf("limit 2 = %s, want a,b", got)
	}
}

// A record past its retention is not returned, even before the purge deletes it.
func TestReadsNeverReturnExpiredRecords(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	now := time.Now().UTC()
	putRec(t, s, "invoices", "invoice.v1", "gone", now.Add(-48*time.Hour), 24*time.Hour)
	putRec(t, s, "invoices", "invoice.v1", "kept", now, 24*time.Hour)

	list, err := s.ListRecords(ctx, "invoice.v1", "", now.Add(-72*time.Hour), 100)
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(list); got != "kept" {
		t.Fatalf("list = %s, want only kept", got)
	}
	byID, err := s.RecordsByID(ctx, "gone")
	if err != nil {
		t.Fatal(err)
	}
	if len(byID) != 0 {
		t.Fatalf("expired record returned by id: %d rows", len(byID))
	}
}

// Lookup by ID returns the record's route, versions and body, so lineage can say where it came from.
func TestRecordsByIDReturnsProvenance(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	now := time.Now().UTC()
	putRec(t, s, "invoices", "invoice.v1", "r1", now, time.Hour)

	rows, err := s.RecordsByID(ctx, "r1")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(rows))
	}
	r := rows[0]
	if r.Route != "invoices" || r.RouteVersion != "rv-1" || r.ContractVersion != "sha256:abc" {
		t.Fatalf("provenance = %+v", r)
	}
	if body, ok := r.Body.(map[string]interface{}); !ok || body["number"] != "INV-r1" {
		t.Fatalf("body = %#v", r.Body)
	}
}

func ids(rs []StoredRecord) string {
	out := ""
	for i, r := range rs {
		if i > 0 {
			out += ","
		}
		out += r.RecordID
	}
	return out
}

// A record remembers the function that produced it, and every read returns that hash. A record
// with no producing function has an empty hash, not a missing one.
func TestRecordsCarryTheFunctionHash(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	now := time.Now().UTC()
	const hash = "sha256:" + "ab12ab12ab12ab12ab12ab12ab12ab12ab12ab12ab12ab12ab12ab12ab12ab12"

	produced := sampleRecord("invoices", "fn-1", now, time.Hour)
	produced.Schema = "invoice.v1"
	produced.FunctionHash = hash
	if err := s.PutRecord(ctx, produced); err != nil {
		t.Fatal(err)
	}
	putRec(t, s, "invoices", "invoice.v1", "fn-2", now, time.Hour)

	byID, err := s.RecordsByID(ctx, "fn-1")
	if err != nil || len(byID) != 1 {
		t.Fatalf("RecordsByID = %+v, %v", byID, err)
	}
	if byID[0].FunctionHash != hash {
		t.Fatalf("RecordsByID hash = %q, want %q", byID[0].FunctionHash, hash)
	}

	listed, err := s.ListRecords(ctx, "invoice.v1", "invoices", time.Time{}, 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range listed {
		want := ""
		if r.RecordID == "fn-1" {
			want = hash
		}
		if r.FunctionHash != want {
			t.Errorf("ListRecords %s hash = %q, want %q", r.RecordID, r.FunctionHash, want)
		}
	}

	plain, err := s.RecordsByID(ctx, "fn-2")
	if err != nil || len(plain) != 1 || plain[0].FunctionHash != "" {
		t.Fatalf("record with no producing function: %+v, %v", plain, err)
	}
}
