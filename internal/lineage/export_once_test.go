package lineage

import (
	"context"
	"sync"
	"testing"
	"time"
)

// failFirstUploader fails its first Put and records the rest, like recordingUploader.
type failFirstUploader struct {
	mu       sync.Mutex
	failures int
	ok       int
}

func (u *failFirstUploader) Put(ctx context.Context, key string, body []byte) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.failures == 0 {
		u.failures++
		return errUploadRefused
	}
	u.ok++
	return nil
}

func (u *failFirstUploader) successes() int {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.ok
}

var errUploadRefused = errString("upload refused")

type errString string

func (e errString) Error() string { return string(e) }

func exportConfig(up Uploader) *S3ExportConfig {
	return &S3ExportConfig{
		Bucket: "audit", PathPrefix: "purge/", BatchSize: 1, FlushIntervalS: 1,
		Uploader: up,
	}
}

// waitFor polls until cond is true or the deadline passes.
func waitFor(t *testing.T, d time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(d)
	for !cond() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
}

// A restart does not export again an event the previous run already exported: the export is recorded in
// the store, not only in memory.
func TestRestartDoesNotExportAnEventAgain(t *testing.T) {
	s := openTestStore(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := s.RecordPurgeEvent(ctx, "p1", "manual_purge", "alice", "gdpr", 2, time.Now().Add(3*24*time.Hour)); err != nil {
		t.Fatal(err)
	}

	first := &recordingUploader{}
	r1 := NewPurgeLogReaper(s, 365*24*time.Hour, 7*24*time.Hour, 20*time.Millisecond, exportConfig(first))
	if err := r1.Start(ctx); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 5*time.Second, func() bool { return first.count() == 1 })
	if err := r1.Stop(); err != nil {
		t.Fatal(err)
	}

	// A new reaper on the same store is a restart: it must see the event as exported.
	second := &recordingUploader{}
	r2 := NewPurgeLogReaper(s, 365*24*time.Hour, 7*24*time.Hour, 20*time.Millisecond, exportConfig(second))
	if err := r2.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r2.Stop() }()
	time.Sleep(300 * time.Millisecond)

	if n := second.count(); n != 0 {
		t.Errorf("restarted reaper exported the event again: %d uploads", n)
	}
}

// An upload that fails is not counted as exported: the next tick queues the event again, and it is exported
// once it succeeds.
func TestFailedExportIsRetriedNotDropped(t *testing.T) {
	s := openTestStore(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := s.RecordPurgeEvent(ctx, "p2", "manual_purge", "bob", "r", 1, time.Now().Add(3*24*time.Hour)); err != nil {
		t.Fatal(err)
	}

	up := &failFirstUploader{}
	r := NewPurgeLogReaper(s, 365*24*time.Hour, 7*24*time.Hour, 20*time.Millisecond, exportConfig(up))
	if err := r.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Stop() }()

	waitFor(t, 5*time.Second, func() bool { return up.successes() == 1 })
	if n := up.successes(); n != 1 {
		t.Fatalf("successful exports = %d, want 1 after the retry", n)
	}
	// The reaper records the export after the upload returns, so the upload count can change before
	// the store does. Wait for the record rather than reading it at that instant.
	waitFor(t, 5*time.Second, func() bool {
		done, _ := s.IsPurgeExported(ctx, "p2")
		return done
	})
	if done, _ := s.IsPurgeExported(ctx, "p2"); !done {
		t.Error("the export succeeded but the store does not record it")
	}
}

// When the purge event expires, its export record goes with it. Records of events still held stay.
func TestExpiredEventDropsItsExportRecord(t *testing.T) {
	s := openTestStore(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := s.RecordPurgeEvent(ctx, "gone", "manual_purge", "carol", "r", 1, time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordPurgeEvent(ctx, "held", "manual_purge", "dan", "r", 1, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkPurgeExported(ctx, []string{"gone", "held"}); err != nil {
		t.Fatal(err)
	}

	if err := s.DeleteExpiredPurgeEvents(ctx, time.Now()); err != nil {
		t.Fatal(err)
	}
	if done, _ := s.IsPurgeExported(ctx, "gone"); done {
		t.Error("export record kept after its event expired")
	}
	if done, _ := s.IsPurgeExported(ctx, "held"); !done {
		t.Error("export record of a live event was removed")
	}
}
