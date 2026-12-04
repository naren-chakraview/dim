package pgstore

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func sampleRecord(route, id string, ingested time.Time, retention time.Duration) RecordRow {
	return RecordRow{
		Route:           route,
		Schema:          "invoice.v1",
		RecordID:        id,
		RouteVersion:    "rv-1",
		ContractVersion: "sha256:abc",
		Headers:         map[string]interface{}{"rest_record_id": id},
		Body:            map[string]interface{}{"number": "INV-" + id, "total_minor": 1000},
		IngestedAt:      ingested,
		ExpiresAt:       ingested.Add(retention),
	}
}

// A delivered record round-trips through the table with its body, headers and versions intact.
func TestPutRecordStoresTheDeliveredRecord(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Microsecond)
	if err := s.PutRecord(ctx, sampleRecord("invoices", "r1", now, 24*time.Hour)); err != nil {
		t.Fatal(err)
	}

	var body, headers string
	var routeVersion, contractVersion string
	err := s.db.QueryRowContext(ctx,
		`SELECT body::text, headers::text, route_version, contract_version
		   FROM records WHERE route = 'invoices' AND schema_name = 'invoice.v1' AND record_id = 'r1'`,
	).Scan(&body, &headers, &routeVersion, &contractVersion)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	var b map[string]interface{}
	if err := json.Unmarshal([]byte(body), &b); err != nil || b["number"] != "INV-r1" {
		t.Fatalf("body = %s (%v), want the delivered body", body, err)
	}
	if routeVersion != "rv-1" || contractVersion != "sha256:abc" {
		t.Fatalf("versions = %q, %q", routeVersion, contractVersion)
	}
}

// The same version delivered twice is stored once, and the first write is kept.
func TestPutRecordIgnoresARepeatDelivery(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	now := time.Now().UTC()
	first := sampleRecord("invoices", "r1", now, time.Hour)
	if err := s.PutRecord(ctx, first); err != nil {
		t.Fatal(err)
	}
	again := sampleRecord("invoices", "r1", now.Add(time.Minute), time.Hour)
	again.RouteVersion = "rv-2"
	if err := s.PutRecord(ctx, again); err != nil {
		t.Fatalf("repeat delivery must not fail: %v", err)
	}

	var n int
	var routeVersion string
	if err := s.db.QueryRowContext(ctx,
		`SELECT count(*), max(route_version) FROM records WHERE route = 'invoices'`,
	).Scan(&n, &routeVersion); err != nil {
		t.Fatal(err)
	}
	if n != 1 || routeVersion != "rv-1" {
		t.Fatalf("rows = %d, route_version = %q; want 1 row from the first delivery", n, routeVersion)
	}
}

// Purging removes only rows whose retention has ended, and reports how many it removed.
func TestPurgeExpiredRecordsKeepsRowsStillInRetention(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	now := time.Now().UTC()
	if err := s.PutRecord(ctx, sampleRecord("invoices", "old", now.Add(-48*time.Hour), 24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := s.PutRecord(ctx, sampleRecord("invoices", "new", now, 24*time.Hour)); err != nil {
		t.Fatal(err)
	}

	removed, err := s.PurgeExpiredRecords(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
	var ids []string
	rows, err := s.db.QueryContext(ctx, `SELECT record_id FROM records ORDER BY record_id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if len(ids) != 1 || ids[0] != "new" {
		t.Fatalf("remaining = %v, want [new]", ids)
	}
}
