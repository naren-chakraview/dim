package lineage

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// LineageRecord represents a single message lineage entry
type LineageRecord struct {
	ID              string    `json:"id"`
	RouteName       string    `json:"route_name"`
	SubjectID       string    `json:"subject_id"`
	MessageBody     string    `json:"message_body"`
	MessageHeaders  string    `json:"message_headers"`
	Metadata        string    `json:"metadata"`
	RouteVersion    string    `json:"route_version"`
	ContractVersion string    `json:"contract_version"`
	Principal       string    `json:"principal"`
	RetentionPolicy string    `json:"retention_policy"`
	CreatedAt       time.Time `json:"created_at"`
	ProcessedAt     time.Time `json:"processed_at"`
	ExpiresAt       time.Time `json:"expires_at"`
}

// PurgeEvent represents a purge/reap event for evidence logging
type PurgeEvent struct {
	ID          string    `json:"id"`
	EventType   string    `json:"event_type"` // "manual_purge", "auto_reap"
	SubjectID   string    `json:"subject_id"` // NULL if bulk purge
	PurgedCount int       `json:"purged_count"`
	Reason      string    `json:"reason"`
	PurgedAt    time.Time `json:"purged_at"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// writeRequest is an internal type for queueing write operations
type writeRequest struct {
	op     string                 // "insert_lineage_metadata", "delete_expired_lineage", "insert_purge_event"
	data   map[string]interface{} // operation parameters
	respCh chan error             // return error to caller
}

// Store manages embedded SQLite lineage storage with single-writer pattern
type Store struct {
	dbPath    string
	db        *sql.DB
	writeQ    chan writeRequest // Single-writer queue
	writeDone chan struct{}     // Signal writer goroutine to stop
	writeErr  chan error        // Capture writer goroutine errors
	wg        sync.WaitGroup
}

// NewStore initializes the lineage store with embedded SQLite
func NewStore(dbPath string) (*Store, error) {
	// Open database with WAL mode for concurrent reads + single writer
	db, err := sql.Open("sqlite", fmt.Sprintf("file:%s?cache=shared&mode=rwc&_journal=WAL", dbPath))
	if err != nil {
		return nil, fmt.Errorf("failed to open SQLite database: %w", err)
	}

	// Set connection pool parameters
	db.SetMaxOpenConns(1) // Single writer enforced here
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	// Initialize schema
	if err := initSchema(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	s := &Store{
		dbPath:    dbPath,
		db:        db,
		writeQ:    make(chan writeRequest, 100), // Buffered queue
		writeDone: make(chan struct{}),
		writeErr:  make(chan error, 1),
	}

	// Start single-writer goroutine
	s.wg.Add(1)
	go s.writerLoop()

	return s, nil
}

// initSchema creates the schema if it doesn't exist
func initSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS lineage_records (
		id TEXT PRIMARY KEY,
		route_name TEXT NOT NULL,
		subject_id TEXT,
		message_body TEXT NOT NULL,
		message_headers TEXT,
		metadata TEXT,
		route_version TEXT NOT NULL,
		contract_version TEXT,
		principal TEXT,
		retention_policy TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		processed_at DATETIME NOT NULL,
		expires_at DATETIME NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_route_time ON lineage_records (route_name, created_at DESC);
	CREATE INDEX IF NOT EXISTS idx_subject_id ON lineage_records (subject_id);
	CREATE INDEX IF NOT EXISTS idx_expires_at ON lineage_records (expires_at);
	CREATE INDEX IF NOT EXISTS idx_subject_id_route ON lineage_records (subject_id, route_name);

	CREATE TABLE IF NOT EXISTS purge_events (
		id TEXT PRIMARY KEY,
		event_type TEXT NOT NULL,
		subject_id TEXT,
		purged_count INT,
		reason TEXT,
		purged_at DATETIME NOT NULL,
		expires_at DATETIME NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_purge_purged_at ON purge_events (purged_at);
	CREATE INDEX IF NOT EXISTS idx_purge_expires_at ON purge_events (expires_at);

	-- A purge event whose evidence has been written to the export. Kept in the store so a restart does not
	-- export it again. A mark is removed with its event.
	CREATE TABLE IF NOT EXISTS purge_exports (
		event_id TEXT PRIMARY KEY,
		exported_at DATETIME NOT NULL
	);
	`

	if _, err := db.Exec(schema); err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}

	return nil
}

// writerLoop is the single-writer goroutine that processes all write operations
func (s *Store) writerLoop() {
	defer s.wg.Done()
	defer log.Printf("[DEBUG] lineage store writer goroutine exiting")

	for {
		select {
		case <-s.writeDone:
			// Drain remaining requests on close
			for {
				select {
				case req := <-s.writeQ:
					req.respCh <- fmt.Errorf("store closed")
				default:
					return
				}
			}

		case req := <-s.writeQ:
			err := s.executeWrite(req)
			req.respCh <- err
		}
	}
}

// executeWrite performs the actual write operation
func (s *Store) executeWrite(req writeRequest) error {
	switch req.op {
	case "delete_by_subject":
		return s.deleteBySubjectDB(req.data["subject_id"].(string))

	case "insert_lineage_metadata":
		return s.insertLineageMetadata(
			req.data["id"].(string),
			req.data["route_name"].(string),
			req.data["subject_hash"].(string),
			req.data["route_version"].(string),
			req.data["contract_version"].(string),
			req.data["retention_policy"].(string),
			req.data["created_at"].(time.Time),
			req.data["processed_at"].(time.Time),
			req.data["expires_at"].(time.Time),
		)

	case "delete_expired_lineage":
		return s.deleteExpired("lineage_records", req.data["now"].(time.Time))

	case "delete_expired_purge_events":
		if err := s.deleteExpired("purge_events", req.data["now"].(time.Time)); err != nil {
			return err
		}
		_, err := s.db.Exec("DELETE FROM purge_exports WHERE event_id NOT IN (SELECT id FROM purge_events)")
		return err

	case "rehash_purge_subjects":
		return s.rehashPurgeSubjectsDB(req.data["moves"].([]purgeSubjectMove))

	case "mark_purge_exported":
		ids := req.data["ids"].([]string)
		now := time.Now().UTC()
		for _, id := range ids {
			if _, err := s.db.Exec("INSERT OR IGNORE INTO purge_exports (event_id, exported_at) VALUES (?, ?)", id, now); err != nil {
				return err
			}
		}
		return nil

	case "insert_purge_event":
		return s.insertPurgeEventDB(
			req.data["id"].(string),
			req.data["event_type"].(string),
			req.data["subject_id"].(string),
			req.data["purged_count"].(int),
			req.data["reason"].(string),
			req.data["purged_at"].(time.Time),
			req.data["expires_at"].(time.Time),
		)

	default:
		return fmt.Errorf("unknown write operation: %s", req.op)
	}
}

// MetadataRecord is one delivered message as lineage keeps it: where the message came from, and the
// hash of its subject. It holds no body and no headers.
type MetadataRecord struct {
	ID              string // the correlation ID
	Route           string
	RouteVersion    string
	ContractVersion string
	RetentionPolicy string
	SubjectHash     string // "" when the message has no subject
	IngestedAt      time.Time
	ExpiresAt       time.Time
}

// RecordLineageMetadata stores one metadata row. A message delivered to several sinks produces the same row
// more than once; the first write stands (the ID is the primary key).
func (s *Store) RecordLineageMetadata(ctx context.Context, rec MetadataRecord) error {
	req := writeRequest{
		op: "insert_lineage_metadata",
		data: map[string]interface{}{
			"id":               rec.ID,
			"route_name":       rec.Route,
			"subject_hash":     rec.SubjectHash,
			"route_version":    rec.RouteVersion,
			"contract_version": rec.ContractVersion,
			"retention_policy": rec.RetentionPolicy,
			"created_at":       rec.IngestedAt.UTC(),
			"processed_at":     time.Now().UTC(),
			"expires_at":       rec.ExpiresAt.UTC(),
		},
		respCh: make(chan error, 1),
	}
	select {
	case s.writeQ <- req:
		return <-req.respCh
	case <-ctx.Done():
		return ctx.Err()
	}
}

// insertLineageMetadata inserts a metadata row, ignoring one whose ID is already kept.
func (s *Store) insertLineageMetadata(id, routeName, subjectHash, routeVersion, contractVersion, retentionPolicy string, createdAt, processedAt, expiresAt time.Time) error {
	query := `
	INSERT OR IGNORE INTO lineage_records (
		id, route_name, subject_id, message_body, message_headers, metadata,
		route_version, contract_version, principal, retention_policy,
		created_at, processed_at, expires_at
	) VALUES (?, ?, ?, '', '', '{}', ?, ?, '', ?, ?, ?, ?)
	`
	_, err := s.db.Exec(query, id, routeName, subjectHash, routeVersion, contractVersion, retentionPolicy, createdAt, processedAt, expiresAt)
	return err
}

// DeleteExpiredLineage removes lineage rows whose expiry has passed.
func (s *Store) DeleteExpiredLineage(ctx context.Context, now time.Time) error {
	return s.writeExpiry(ctx, "delete_expired_lineage", now)
}

// DeleteExpiredPurgeEvents removes purge evidence whose expiry has passed.
func (s *Store) DeleteExpiredPurgeEvents(ctx context.Context, now time.Time) error {
	return s.writeExpiry(ctx, "delete_expired_purge_events", now)
}

func (s *Store) writeExpiry(ctx context.Context, op string, now time.Time) error {
	req := writeRequest{op: op, data: map[string]interface{}{"now": now.UTC()}, respCh: make(chan error, 1)}
	select {
	case s.writeQ <- req:
		return <-req.respCh
	case <-ctx.Done():
		return ctx.Err()
	}
}

// deleteExpired removes the rows of table whose expires_at is before now. Both tables store UTC times.
func (s *Store) deleteExpired(table string, now time.Time) error {
	_, err := s.db.Exec("DELETE FROM "+table+" WHERE expires_at < ?", now)
	return err
}

// deleteBySubjectDB performs the actual delete by subject
func (s *Store) deleteBySubjectDB(subjectID string) error {
	_, err := s.db.Exec("DELETE FROM lineage_records WHERE subject_id = ?", subjectID)
	return err
}

// insertPurgeEventDB performs the actual purge event insert
func (s *Store) insertPurgeEventDB(id, eventType, subjectID string, purgedCount int, reason string, purgedAt, expiresAt time.Time) error {
	query := `
	INSERT INTO purge_events (
		id, event_type, subject_id, purged_count, reason, purged_at, expires_at
	) VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	_, err := s.db.Exec(query, id, eventType, subjectID, purgedCount, reason, purgedAt, expiresAt)
	return err
}

// QueryBySubject queries lineage records by subject ID (read-only, no lock)
func (s *Store) QueryBySubject(ctx context.Context, subjectID string) ([]LineageRecord, error) {
	query := `
	SELECT id, route_name, subject_id, message_body, message_headers, metadata,
	       route_version, contract_version, principal, retention_policy,
	       created_at, processed_at, expires_at
	FROM lineage_records
	WHERE subject_id = ?
	ORDER BY created_at ASC
	`

	rows, err := s.db.QueryContext(ctx, query, subjectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []LineageRecord
	for rows.Next() {
		var r LineageRecord
		if err := rows.Scan(
			&r.ID, &r.RouteName, &r.SubjectID, &r.MessageBody, &r.MessageHeaders, &r.Metadata,
			&r.RouteVersion, &r.ContractVersion, &r.Principal, &r.RetentionPolicy,
			&r.CreatedAt, &r.ProcessedAt, &r.ExpiresAt,
		); err != nil {
			return nil, err
		}
		records = append(records, r)
	}

	return records, rows.Err()
}

// QueryByRoute queries lineage records by route within a time range
func (s *Store) QueryByRoute(ctx context.Context, routeName string, since, until time.Time) ([]LineageRecord, error) {
	query := `
	SELECT id, route_name, subject_id, message_body, message_headers, metadata,
	       route_version, contract_version, principal, retention_policy,
	       created_at, processed_at, expires_at
	FROM lineage_records
	WHERE route_name = ? AND created_at >= ? AND created_at <= ?
	ORDER BY created_at ASC
	`

	rows, err := s.db.QueryContext(ctx, query, routeName, since.UTC(), until.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []LineageRecord
	for rows.Next() {
		var r LineageRecord
		if err := rows.Scan(
			&r.ID, &r.RouteName, &r.SubjectID, &r.MessageBody, &r.MessageHeaders, &r.Metadata,
			&r.RouteVersion, &r.ContractVersion, &r.Principal, &r.RetentionPolicy,
			&r.CreatedAt, &r.ProcessedAt, &r.ExpiresAt,
		); err != nil {
			return nil, err
		}
		records = append(records, r)
	}

	return records, rows.Err()
}

// DeleteBySubject queues a delete by subject ID
func (s *Store) DeleteBySubject(ctx context.Context, subjectID string) (int, error) {
	// Get count before deletion for return value
	countQuery := "SELECT COUNT(*) FROM lineage_records WHERE subject_id = ?"
	var count int
	if err := s.db.QueryRowContext(ctx, countQuery, subjectID).Scan(&count); err != nil {
		return 0, err
	}

	// Queue deletion
	req := writeRequest{
		op: "delete_by_subject",
		data: map[string]interface{}{
			"subject_id": subjectID,
		},
		respCh: make(chan error, 1),
	}

	select {
	case s.writeQ <- req:
		if err := <-req.respCh; err != nil {
			return 0, err
		}
		return count, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

// QueryExpiredRecords queries records that have expired
func (s *Store) QueryExpiredRecords(ctx context.Context, until time.Time) ([]LineageRecord, error) {
	query := `
	SELECT id, route_name, subject_id, message_body, message_headers, metadata,
	       route_version, contract_version, principal, retention_policy,
	       created_at, processed_at, expires_at
	FROM lineage_records
	WHERE expires_at <= ?
	ORDER BY expires_at ASC
	`

	rows, err := s.db.QueryContext(ctx, query, until.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []LineageRecord
	for rows.Next() {
		var r LineageRecord
		if err := rows.Scan(
			&r.ID, &r.RouteName, &r.SubjectID, &r.MessageBody, &r.MessageHeaders, &r.Metadata,
			&r.RouteVersion, &r.ContractVersion, &r.Principal, &r.RetentionPolicy,
			&r.CreatedAt, &r.ProcessedAt, &r.ExpiresAt,
		); err != nil {
			return nil, err
		}
		records = append(records, r)
	}

	return records, rows.Err()
}

// RecordPurgeEvent queues a purge event record
func (s *Store) RecordPurgeEvent(ctx context.Context, eventID, eventType, subjectID, reason string, purgedCount int, expiresAt time.Time) error {
	req := writeRequest{
		op: "insert_purge_event",
		data: map[string]interface{}{
			"id":           eventID,
			"event_type":   eventType,
			"subject_id":   subjectID,
			"purged_count": purgedCount,
			"reason":       reason,
			"purged_at":    time.Now().UTC(),
			"expires_at":   expiresAt.UTC(), // stored and compared in UTC: a local offset breaks the expiry deletes
		},
		respCh: make(chan error, 1),
	}

	select {
	case s.writeQ <- req:
		return <-req.respCh
	case <-ctx.Done():
		return ctx.Err()
	}
}

// QueryPurgeEvents queries purge events within a time range
// QueryPurgeEventsExpiring returns purge evidence whose expiry falls in (after, before], oldest expiry first.
// The purge-log warning uses it to find evidence close to expiring.
func (s *Store) QueryPurgeEventsExpiring(ctx context.Context, after, before time.Time) ([]PurgeEvent, error) {
	query := `
	SELECT id, event_type, subject_id, purged_count, reason, purged_at, expires_at
	FROM purge_events
	WHERE expires_at > ? AND expires_at <= ?
	ORDER BY expires_at ASC
	`
	rows, err := s.db.QueryContext(ctx, query, after.UTC(), before.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []PurgeEvent
	for rows.Next() {
		var e PurgeEvent
		if err := rows.Scan(&e.ID, &e.EventType, &e.SubjectID, &e.PurgedCount, &e.Reason, &e.PurgedAt, &e.ExpiresAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (s *Store) QueryPurgeEvents(ctx context.Context, since, until time.Time) ([]PurgeEvent, error) {
	query := `
	SELECT id, event_type, subject_id, purged_count, reason, purged_at, expires_at
	FROM purge_events
	WHERE purged_at >= ? AND purged_at <= ?
	ORDER BY purged_at ASC
	`

	rows, err := s.db.QueryContext(ctx, query, since.UTC(), until.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []PurgeEvent
	for rows.Next() {
		var e PurgeEvent
		if err := rows.Scan(
			&e.ID, &e.EventType, &e.SubjectID, &e.PurgedCount, &e.Reason, &e.PurgedAt, &e.ExpiresAt,
		); err != nil {
			return nil, err
		}
		events = append(events, e)
	}

	return events, rows.Err()
}

// Close gracefully shuts down the store
func (s *Store) Close() error {
	close(s.writeDone)
	s.wg.Wait()

	if err := s.db.Close(); err != nil {
		return fmt.Errorf("failed to close database: %w", err)
	}

	return nil
}

// MarkPurgeExported records that the purge events with these IDs have been written to the export. Call it
// only after the upload succeeded.
func (s *Store) MarkPurgeExported(ctx context.Context, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	req := writeRequest{op: "mark_purge_exported", data: map[string]interface{}{"ids": ids}, respCh: make(chan error, 1)}
	select {
	case s.writeQ <- req:
		return <-req.respCh
	case <-ctx.Done():
		return ctx.Err()
	}
}

// IsPurgeExported reports whether the purge event with this ID is already recorded as exported.
func (s *Store) IsPurgeExported(ctx context.Context, eventID string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM purge_exports WHERE event_id = ?", eventID).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// purgeSubjectMove is one purge event whose stored subject is a raw ID, to be rewritten as its hash.
type purgeSubjectMove struct {
	oldID, newID, newSubject string
}

// isSubjectHash reports whether s has the shape of a SubjectHash: 64 lower-case hex digits.
func isSubjectHash(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

// RehashPurgeSubjects rewrites purge events stored before subjects were hashed. A stored subject that is not a
// hash is replaced by its keyed hash, and an event ID that ends in the raw subject is rewritten to end in the
// hash. Export marks follow their events. It returns how many events it rewrote, and is safe to run again.
func (s *Store) RehashPurgeSubjects(ctx context.Context, key []byte) (int, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, subject_id FROM purge_events WHERE subject_id IS NOT NULL AND subject_id != ''")
	if err != nil {
		return 0, err
	}
	var moves []purgeSubjectMove
	for rows.Next() {
		var id, subject string
		if err := rows.Scan(&id, &subject); err != nil {
			rows.Close()
			return 0, err
		}
		if isSubjectHash(subject) {
			continue
		}
		hash := SubjectHash(key, subject)
		newID := id
		// purge-<unix-nanos>-<subject>: replace the trailing raw subject, keep the rest
		if strings.HasPrefix(id, "purge-") && strings.HasSuffix(id, "-"+subject) {
			newID = strings.TrimSuffix(id, subject) + hash
		}
		moves = append(moves, purgeSubjectMove{oldID: id, newID: newID, newSubject: hash})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()
	if len(moves) == 0 {
		return 0, nil
	}

	req := writeRequest{op: "rehash_purge_subjects", data: map[string]interface{}{"moves": moves}, respCh: make(chan error, 1)}
	select {
	case s.writeQ <- req:
		if err := <-req.respCh; err != nil {
			return 0, err
		}
		return len(moves), nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

func (s *Store) rehashPurgeSubjectsDB(moves []purgeSubjectMove) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, m := range moves {
		if m.oldID != m.newID {
			if _, err := tx.Exec("UPDATE purge_exports SET event_id = ? WHERE event_id = ?", m.newID, m.oldID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec("UPDATE purge_events SET id = ?, subject_id = ? WHERE id = ?", m.newID, m.newSubject, m.oldID); err != nil {
			return err
		}
	}
	return tx.Commit()
}
