package pgstore

import (
	"context"
	"database/sql"
	"fmt"
)

// Store is the instance database. Methods are safe for concurrent use.
type Store struct {
	db *sql.DB
}

// Open connects to the instance database at dsn and brings its schema up to date. A daemon
// that cannot migrate its database does not start.
func Open(ctx context.Context, dsn string) (*Store, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	if err := Migrate(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

// Close releases the database connections.
func (s *Store) Close() error { return s.db.Close() }

// Ping reports whether the instance database answers now. Readiness checks use it.
func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }
