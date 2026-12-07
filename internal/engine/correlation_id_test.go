package engine

import (
	"testing"

	"github.com/google/uuid"
)

// Messages created back to back must have different correlation IDs. The IDs were timestamps, and the lineage
// store keeps one row per ID, so messages created in the same clock tick lost their rows: 99,999 of 100,000
// back-to-back messages shared one ID on the machine this was found on.
func TestCorrelationIDsAreUniqueUUIDs(t *testing.T) {
	seen := make(map[string]bool, 10000)
	for i := 0; i < 10000; i++ {
		id := NewMessage(nil, "r", "v").Metadata.CorrelationID
		if seen[id] {
			t.Fatalf("correlation ID %q repeated at message %d", id, i)
		}
		seen[id] = true
		if _, err := uuid.Parse(id); err != nil {
			t.Fatalf("correlation ID %q is not a UUID: %v", id, err)
		}
	}
}
