package lineage

import (
	"context"
	"strings"
	"testing"
	"time"
)

// A subject purge refuses to run without the key: the store holds hashes, so a raw ID matches nothing.
// purgeEventRows returns each stored purge event's ID and subject, read straight from the table.
func purgeEventRows(t *testing.T, s *Store) map[string]string {
	t.Helper()
	rows, err := s.db.Query("SELECT id, subject_id FROM purge_events")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var id, subj string
		if err := rows.Scan(&id, &subj); err != nil {
			t.Fatal(err)
		}
		out[id] = subj
	}
	return out
}

func TestPurgeRefusesWithoutKey(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	if _, err := Purge(ctx, s, PurgeOpts{SubjectID: "carol"}); err == nil {
		t.Fatal("purge without a key succeeded")
	}
	if n := len(purgeEventRows(t, s)); n != 0 {
		t.Errorf("a refused purge recorded %d events", n)
	}
}

// A subject purge deletes by hash and records the hash: no raw subject ID is stored in the event.
func TestPurgeStoresTheHashNotTheSubject(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	key := []byte("instance-key")
	if err := s.RecordLineageMetadata(ctx, MetadataRecord{
		ID: "m1", Route: "r", RouteVersion: "v1", RetentionPolicy: "default",
		SubjectHash: SubjectHash(key, "carol"), IngestedAt: time.Now(), ExpiresAt: time.Now().Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}

	count, err := Purge(ctx, s, PurgeOpts{SubjectID: "carol", SubjectKey: key})
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("purged %d records, want 1", count)
	}

	events := purgeEventRows(t, s)
	if len(events) != 1 {
		t.Fatalf("purge events = %d, want 1", len(events))
	}
	for id, subj := range events {
		if subj != SubjectHash(key, "carol") {
			t.Errorf("event subject = %q, want the hash", subj)
		}
		if strings.Contains(id, "carol") || strings.Contains(subj, "carol") {
			t.Errorf("event holds the raw subject: id=%q subject=%q", id, subj)
		}
	}
}

// Legacy purge events with raw subject IDs are rewritten to hashes, their export marks follow them, and a
// second run changes nothing.
func TestRehashPurgeSubjectsMovesLegacyEvents(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	key := []byte("instance-key")
	hash := SubjectHash(key, "dan")

	if err := s.RecordPurgeEvent(ctx, "purge-123-dan", "manual_purge", "dan", "Manual purge", 2, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := s.RecordPurgeEvent(ctx, "purge-456-"+hash, "manual_purge", hash, "Manual purge", 1, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkPurgeExported(ctx, []string{"purge-123-dan"}); err != nil {
		t.Fatal(err)
	}

	n, err := s.RehashPurgeSubjects(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("rehashed %d events, want 1 (the already-hashed event is left alone)", n)
	}

	seen := purgeEventRows(t, s)
	if subj, ok := seen["purge-123-"+hash]; !ok || subj != hash {
		t.Errorf("legacy event not rewritten: %v", seen)
	}
	if _, ok := seen["purge-123-dan"]; ok {
		t.Error("legacy event still stored under its raw-subject ID")
	}
	if done, _ := s.IsPurgeExported(ctx, "purge-123-"+hash); !done {
		t.Error("export mark did not follow the rewritten event")
	}
	if done, _ := s.IsPurgeExported(ctx, "purge-123-dan"); done {
		t.Error("export mark kept under the old ID")
	}

	again, err := s.RehashPurgeSubjects(ctx, key)
	if err != nil || again != 0 {
		t.Errorf("second run rehashed %d (err %v), want 0", again, err)
	}
}
