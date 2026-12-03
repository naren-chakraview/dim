package http

import (
	"strings"
	"testing"
)

// The correlation ID is the idempotency key downstream, so two requests must never share
// one, even in the same microsecond.
func TestHTTPCorrelationIDsAreUnique(t *testing.T) {
	seen := make(map[string]bool, 50000)
	for i := 0; i < 50000; i++ {
		id := generateHTTPCorrelationID()
		if seen[id] {
			t.Fatalf("correlation ID %q issued twice after %d requests", id, i)
		}
		seen[id] = true
		if len(id) != 20 || strings.Trim(id, "0123456789") != "" {
			t.Fatalf("correlation ID %q is not the 20-digit timestamp form", id)
		}
	}
}
