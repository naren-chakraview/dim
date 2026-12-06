package lineage

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := NewStore(filepath.Join(t.TempDir(), "lineage.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func (s *Store) countRows(t *testing.T, table string) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// A metadata row holds no body and no headers, and a repeat delivery of the same message keeps the first row.
func TestMetadataRecordHoldsNoBodyAndIsIdempotent(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	rec := MetadataRecord{
		ID: "msg-1", Route: "orders", RouteVersion: "v1", ContractVersion: "c1",
		RetentionPolicy: "default", SubjectHash: "abc",
		IngestedAt: time.Now(), ExpiresAt: time.Now().Add(time.Hour),
	}
	for i := 0; i < 2; i++ {
		if err := s.RecordLineageMetadata(ctx, rec); err != nil {
			t.Fatalf("RecordLineageMetadata #%d: %v", i+1, err)
		}
	}
	if n := s.countRows(t, "lineage_records"); n != 1 {
		t.Fatalf("rows = %d, want 1 after a repeat delivery", n)
	}
	var body, headers, subject string
	if err := s.db.QueryRow("SELECT message_body, message_headers, subject_id FROM lineage_records WHERE id = 'msg-1'").Scan(&body, &headers, &subject); err != nil {
		t.Fatal(err)
	}
	if body != "" || headers != "" {
		t.Errorf("body=%q headers=%q, want both empty: metadata only", body, headers)
	}
	if subject != "abc" {
		t.Errorf("subject_id = %q, want the hash", subject)
	}
}

// Expired lineage rows and purge evidence are deleted; rows that have not expired stay.
func TestExpiredRowsAreDeleted(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	past := time.Now().Add(-time.Hour)
	future := time.Now().Add(time.Hour)
	if err := s.RecordLineageMetadata(ctx, MetadataRecord{ID: "old", Route: "r", RouteVersion: "v", IngestedAt: past, ExpiresAt: past}); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordLineageMetadata(ctx, MetadataRecord{ID: "new", Route: "r", RouteVersion: "v", IngestedAt: past, ExpiresAt: future}); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordPurgeEvent(ctx, "p-old", "manual_purge", "x", "r", 1, past); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordPurgeEvent(ctx, "p-new", "manual_purge", "x", "r", 1, future); err != nil {
		t.Fatal(err)
	}
	// The write queue is asynchronous; a no-op read is not needed, since the deletes queue behind the writes.
	if err := s.DeleteExpiredLineage(ctx, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteExpiredPurgeEvents(ctx, time.Now()); err != nil {
		t.Fatal(err)
	}
	if n := s.countRows(t, "lineage_records"); n != 1 {
		t.Errorf("lineage rows = %d, want 1 (the unexpired one)", n)
	}
	if n := s.countRows(t, "purge_events"); n != 1 {
		t.Errorf("purge events = %d, want 1 (the unexpired one)", n)
	}
}

type recordingUploader struct {
	mu    sync.Mutex
	calls []string
	keys  []string
}

func (u *recordingUploader) Put(ctx context.Context, key string, body []byte) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.keys = append(u.keys, key)
	u.calls = append(u.calls, string(body))
	return nil
}

func (u *recordingUploader) count() int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return len(u.calls)
}

// Evidence that is close to expiring is exported once, with the subject hashed, not raw.
func TestReaperExportsEachEventOnceWithHashedSubject(t *testing.T) {
	s := openTestStore(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	key := []byte("instance-key")
	up := &recordingUploader{}
	cfg := &S3ExportConfig{
		Bucket: "audit", PathPrefix: "purge/", BatchSize: 1, FlushIntervalS: 1,
		Uploader: up,
	}
	// Purge stores the hash of the subject, so the event holds the hash.
	if err := s.RecordPurgeEvent(ctx, "p1", "manual_purge", SubjectHash(key, "alice"), "gdpr", 3, time.Now().Add(3*24*time.Hour)); err != nil {
		t.Fatal(err)
	}

	r := NewPurgeLogReaper(s, 365*24*time.Hour, 7*24*time.Hour, 20*time.Millisecond, cfg)
	if err := r.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Stop() }()

	deadline := time.Now().Add(5 * time.Second)
	for up.count() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	// Several more ticks pass inside the warning window; the event must not be exported again.
	time.Sleep(300 * time.Millisecond)

	if n := up.count(); n != 1 {
		t.Fatalf("uploads = %d, want exactly 1 for one event", n)
	}
	body := up.calls[0]
	if strings.Contains(body, "alice") {
		t.Errorf("export contains the raw subject: %s", body)
	}
	if !strings.Contains(body, SubjectHash(key, "alice")) {
		t.Errorf("export does not contain the subject hash: %s", body)
	}
}

// The reaper deletes purge evidence past its expiry.
func TestReaperDeletesExpiredEvidence(t *testing.T) {
	s := openTestStore(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := s.RecordPurgeEvent(ctx, "gone", "manual_purge", "bob", "r", 1, time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	r := NewPurgeLogReaper(s, time.Hour, time.Hour, 20*time.Millisecond, nil)
	if err := r.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Stop() }()

	deadline := time.Now().Add(5 * time.Second)
	for s.countRows(t, "purge_events") != 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := s.countRows(t, "purge_events"); n != 0 {
		t.Fatalf("expired evidence still kept: %d rows", n)
	}
}
