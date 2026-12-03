package rest

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/pgstore"
)

// The release gate, against the real state: the REST source keeps its cursor and dedupe records
// in the instance database. Deleting the checkpoint row out from under a running instance must
// make it re-read from start_from without skipping or duplicating. Needs DIM_TEST_DATABASE_URL;
// without it the test skips.
func TestPostgresCheckpointRowDeletedRereadsWithoutSkipping(t *testing.T) {
	dsn := os.Getenv("DIM_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("DIM_TEST_DATABASE_URL is not set: live state gate skipped")
	}
	ctx := context.Background()
	store, err := pgstore.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	// A unique source name keeps this test's rows apart from any other run's.
	name := fmt.Sprintf("gate-%d", time.Now().UnixNano())
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	defer func() {
		_, _ = db.Exec(`DELETE FROM source_checkpoints WHERE source = $1`, name)
		_, _ = db.Exec(`DELETE FROM source_seen WHERE source = $1`, name)
	}()

	v := newVendor(t, "cursor")
	seed(v, 3, base)
	state := store.Source(name)
	r := startRun(t, name, config(v, state, Pagination{Mode: "cursor", NextField: "meta.next_cursor", CursorParam: "cursor"}))
	r.waitFor(t, 3)

	if _, err := db.Exec(`DELETE FROM source_checkpoints WHERE source = $1`, name); err != nil {
		t.Fatalf("delete checkpoint row: %v", err)
	}
	v.add("inv-04", base.Add(10*time.Minute))
	r.waitFor(t, 4)
	r.stop()

	if !requestedFrom(v, "2026-01-01T00:00:00Z") {
		t.Fatalf("after the checkpoint row was deleted, no request used start_from; updated_since values: %v", v.sinceValues())
	}
	got := r.emitted()
	if len(got) != 4 || len(uniqueCount(got)) != 4 {
		t.Errorf("emitted %v: want 4 records, each exactly once", got)
	}
}
