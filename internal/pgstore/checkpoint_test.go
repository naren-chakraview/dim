package pgstore

import (
	"context"
	"testing"
)

func TestCursorRoundTripAndOverwrite(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	src := s.Source("xero-invoices")

	if _, ok, err := src.Cursor(ctx); err != nil || ok {
		t.Fatalf("fresh source: ok=%v err=%v, want no cursor", ok, err)
	}
	if err := src.SetCursor(ctx, "2026-01-05T10:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if err := src.SetCursor(ctx, "2026-01-06T10:00:00Z"); err != nil {
		t.Fatal(err)
	}
	c, ok, err := src.Cursor(ctx)
	if err != nil || !ok || c != "2026-01-06T10:00:00Z" {
		t.Fatalf("cursor = %q ok=%v err=%v, want the latest write", c, ok, err)
	}
}

// Sources are isolated: one source's cursor and seen records never affect another's.
func TestSourcesAreIsolated(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	a, b := s.Source("a"), s.Source("b")

	if err := a.SetCursor(ctx, "cursor-a"); err != nil {
		t.Fatal(err)
	}
	if err := a.MarkEmitted(ctx, "1", "m1"); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := b.Cursor(ctx); ok {
		t.Fatal("source b sees source a's cursor")
	}
	if done, _ := b.AlreadyEmitted(ctx, "1", "m1"); done {
		t.Fatal("source b sees source a's emitted record")
	}
}

// Dedupe is by version: the same id and modified time is already emitted; a new modified time
// is not, and recording it replaces the version.
func TestAlreadyEmittedIsPerVersion(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	src := s.Source("s")

	if done, err := src.AlreadyEmitted(ctx, "42", "t1"); err != nil || done {
		t.Fatalf("unseen record: done=%v err=%v", done, err)
	}
	if err := src.MarkEmitted(ctx, "42", "t1"); err != nil {
		t.Fatal(err)
	}
	if done, _ := src.AlreadyEmitted(ctx, "42", "t1"); !done {
		t.Fatal("same version not recognised as emitted")
	}
	if done, _ := src.AlreadyEmitted(ctx, "42", "t2"); done {
		t.Fatal("changed record (new modified time) treated as emitted")
	}
	if err := src.MarkEmitted(ctx, "42", "t2"); err != nil {
		t.Fatal(err)
	}
	if done, _ := src.AlreadyEmitted(ctx, "42", "t2"); !done {
		t.Fatal("re-marked version not recognised")
	}
}

// The gate's primitive: removing a source's checkpoint row makes the next read report no cursor,
// so the caller re-reads from its configured start rather than from a stale position.
func TestDeletedCheckpointReadsAsNoCursor(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	src := s.Source("gate")
	if err := src.SetCursor(ctx, "2026-02-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM source_checkpoints WHERE source = 'gate'`); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := src.Cursor(ctx); err != nil || ok {
		t.Fatalf("after the checkpoint row was deleted: ok=%v err=%v, want no cursor", ok, err)
	}
}
