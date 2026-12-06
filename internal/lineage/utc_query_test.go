package lineage

import (
	"context"
	"testing"
	"time"
)

// Rows are stored in UTC, and the times a query is given can carry any zone. The same instant must match
// whichever zone it is written in. Before the fix, a local zone compared as text and found nothing.
func TestQueriesMatchTheSameInstantInAnyZone(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	pst := time.FixedZone("PST", -8*3600)

	at := time.Date(2026, 12, 6, 15, 0, 0, 0, time.UTC)
	if err := s.RecordLineageMetadata(ctx, MetadataRecord{
		ID: "m1", Route: "orders", RetentionPolicy: "default", SubjectHash: "h",
		IngestedAt: at, ExpiresAt: at.Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordPurgeEvent(ctx, "p1", "manual_purge", "h", "r", 1, at.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	// 15:00 UTC is 07:00 PST: a window in PST that holds 15:00 UTC must find the row.
	since := time.Date(2026, 12, 6, 6, 0, 0, 0, pst)
	until := time.Date(2026, 12, 6, 8, 0, 0, 0, pst)
	rows, err := s.QueryByRoute(ctx, "orders", since, until)
	if err != nil || len(rows) != 1 {
		t.Errorf("QueryByRoute in PST found %d rows (err %v), want 1", len(rows), err)
	}
	// Purge events are stamped with the current time, so their window is around now, in PST.
	now := time.Now().In(pst)
	events, err := s.QueryPurgeEvents(ctx, now.Add(-time.Hour), now.Add(time.Hour))
	if err != nil || len(events) != 1 {
		t.Errorf("QueryPurgeEvents in PST found %d (err %v), want 1", len(events), err)
	}

	// At 16:00 UTC the row expires at 16:00 UTC; 09:00 PST is 17:00 UTC, so it is expired by then.
	expired, err := s.QueryExpiredRecords(ctx, time.Date(2026, 12, 6, 9, 0, 0, 0, pst))
	if err != nil || len(expired) != 1 {
		t.Errorf("QueryExpiredRecords in PST found %d (err %v), want 1", len(expired), err)
	}
}
