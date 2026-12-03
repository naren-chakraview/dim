package http

import (
	"net/http"
	"testing"
	"time"
)

func TestBackoffGrowsExponentiallyWithCapAndFullJitter(t *testing.T) {
	p := RetryPolicy{MaxAttempts: 10, InitialBackoff: 100 * time.Millisecond, MaxBackoff: 1 * time.Second}
	// With jitter at its maximum the delay is the ceiling: 100, 200, 400, 800, then capped at 1000.
	want := []time.Duration{100, 200, 400, 800, 1000, 1000}
	for i, w := range want {
		got := BackoffDelay(p, i+1, 0.999999)
		if got < w*time.Millisecond-time.Millisecond || got > w*time.Millisecond {
			t.Errorf("attempt %d: ceiling delay %v, want about %v", i+1, got, w*time.Millisecond)
		}
	}
	// Full jitter: any value in [0, ceiling) is allowed, and zero jitter gives zero delay.
	if d := BackoffDelay(p, 3, 0); d != 0 {
		t.Errorf("zero jitter gave %v, want 0", d)
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	if d, ok := ParseRetryAfter("7", now); !ok || d != 7*time.Second {
		t.Errorf("seconds: got %v %v, want 7s", d, ok)
	}
	if d, ok := ParseRetryAfter(now.Add(30*time.Second).Format(http.TimeFormat), now); !ok || d < 29*time.Second || d > 30*time.Second {
		t.Errorf("HTTP date: got %v %v, want about 30s", d, ok)
	}
	for _, bad := range []string{"", "soon", "-3"} {
		if _, ok := ParseRetryAfter(bad, now); ok {
			t.Errorf("ParseRetryAfter(%q) accepted an unusable value", bad)
		}
	}
}

func TestRetryableStatusClassification(t *testing.T) {
	for _, code := range []int{408, 425, 429, 500, 502, 503, 504} {
		if !RetryableStatus(code) {
			t.Errorf("%d should be retried", code)
		}
	}
	for _, code := range []int{400, 401, 403, 404, 409, 422} {
		if RetryableStatus(code) {
			t.Errorf("%d is permanent and must not be retried", code)
		}
	}
}

// A Retry-After value too large to represent must still be a long wait, not a wrapped
// negative or tiny one. A negative duration would make the sink retry immediately.
func TestParseRetryAfterHugeValuesSaturate(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	for _, v := range []string{"9999999999", "18446744074", "99999999999999999999"} {
		d, ok := ParseRetryAfter(v, now)
		if !ok || d < maxRetryAfter {
			t.Errorf("ParseRetryAfter(%q) = %v, %v; want a value at or beyond the cap", v, d, ok)
		}
	}
}
