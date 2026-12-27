package pgstore

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// The lineage and the rows of an answer come from two statements. A record kept between them must not be
// in one and missing from the other.
func TestAReadSeesTheRecordsAtOneMoment(t *testing.T) {
	s := openStore(t)
	now := time.Now().UTC()
	if err := s.PutRecord(context.Background(), sampleRecord("invoices", "r1", now, time.Hour)); err != nil {
		t.Fatal(err)
	}
	err := s.read(context.Background(), "invoice.v1", time.Minute, func(ctx context.Context, tx *sql.Tx) error {
		count := func() (n int) {
			if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM records`).Scan(&n); err != nil {
				t.Fatal(err)
			}
			return n
		}
		before := count()
		if err := s.PutRecord(context.Background(), sampleRecord("invoices", "r2", now, time.Hour)); err != nil {
			t.Fatal(err)
		}
		if after := count(); before != 1 || after != 1 {
			t.Errorf("one read saw %d and then %d records, want 1 both times", before, after)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
