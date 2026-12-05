package pgstore

import (
	"context"
	"reflect"
	"sync"
	"testing"
)

var wantTables = []string{
	"connections", "function_modules", "function_pins", "function_successes", "function_upgrade_attempts", "function_usage",
	"function_versions", "functions", "model_call_reports", "records", "route_status", "routes", "schema_migrations",
	"source_checkpoints", "source_seen",
}

// A fresh database gets every table; a second run applies nothing and changes nothing.
func TestMigrateCreatesSchemaAndIsIdempotent(t *testing.T) {
	db := liveDB(t)
	ctx := context.Background()

	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("first migrate: %v", err)
	}
	if got := tableNames(t, db); !reflect.DeepEqual(got, wantTables) {
		t.Fatalf("tables = %v, want %v", got, wantTables)
	}

	var before int
	if err := db.QueryRow(`SELECT count(*) FROM schema_migrations`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	want := expectedMigrations(t)
	if before != want {
		t.Fatalf("schema_migrations rows = %d after first run, want %d", before, want)
	}

	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	var after int
	if err := db.QueryRow(`SELECT count(*) FROM schema_migrations`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("second run recorded %d migrations, want %d", after, before)
	}
}

// Several daemons starting at once all succeed, and each migration is applied exactly once.
func TestMigrateConcurrentStartsApplyOnce(t *testing.T) {
	db := liveDB(t)
	ctx := context.Background()

	var wg sync.WaitGroup
	errs := make(chan error, 6)
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- Migrate(ctx, db)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent migrate: %v", err)
		}
	}

	var rows int
	if err := db.QueryRow(`SELECT count(*) FROM schema_migrations`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if want := expectedMigrations(t); rows != want {
		t.Fatalf("schema_migrations rows = %d after concurrent starts, want %d", rows, want)
	}
}

// The migration files load in order and version numbers are unique.
func TestMigrationsLoadInOrder(t *testing.T) {
	migs, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	if len(migs) == 0 {
		t.Fatal("no migrations embedded")
	}
	for i := 1; i < len(migs); i++ {
		if migs[i].version <= migs[i-1].version {
			t.Fatalf("migrations out of order: %s after %s", migs[i].name, migs[i-1].name)
		}
	}
}

// expectedMigrations is the number of embedded migration files: one row each once applied.
func expectedMigrations(t *testing.T) int {
	t.Helper()
	migs, err := loadMigrations()
	if err != nil {
		t.Fatal(err)
	}
	return len(migs)
}
