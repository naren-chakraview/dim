package lineage

import (
	"strings"
	"testing"
)

func TestSubjectHashIsKeyedAndStable(t *testing.T) {
	a := SubjectHash([]byte("key-one"), "user-42")
	if a != SubjectHash([]byte("key-one"), "user-42") {
		t.Fatal("the same key and subject gave different hashes")
	}
	if a == SubjectHash([]byte("key-two"), "user-42") {
		t.Fatal("a different key gave the same hash: the hash is not keyed")
	}
	if a == SubjectHash([]byte("key-one"), "user-43") {
		t.Fatal("different subjects gave the same hash")
	}
	if len(a) != 64 {
		t.Fatalf("hash length %d, want 64 hex characters", len(a))
	}
}

func TestSubjectHashDoesNotContainTheSubject(t *testing.T) {
	if h := SubjectHash([]byte("k"), "alice@example.com"); strings.Contains(h, "alice") {
		t.Fatalf("hash %q contains the subject", h)
	}
}
