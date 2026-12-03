package factory

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// A message that the HTTP output sink cannot deliver is retried, then lands in the route's
// error file. This runs the real daemon wiring: HTTP ingest, executor, HTTP output sink,
// error sink. The endpoint is a real listener that always answers 503.
func TestFailedHTTPOutputLandsInErrorFileThroughRoute(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	errPath := filepath.Join(t.TempDir(), "err.jsonl")
	r := startLiveRoute(t,
		"type: http\nurl: "+srv.URL+"\nmax_attempts: 3\ninitial_backoff_ms: 1\nmax_backoff_ms: 5",
		"type: file\npath: "+errPath)

	id := "retry-" + liveSuffix()
	r.sendOK(id)

	waitUntil(t, "error file records the undeliverable message", func() bool {
		return fileContains(errPath, id)
	})
	if n := atomic.LoadInt32(&hits); n != 3 {
		t.Errorf("endpoint saw %d attempts, want 3 (max_attempts)", n)
	}
	data, _ := os.ReadFile(errPath)
	if !strings.Contains(string(data), "gave up after 3 attempts") {
		t.Errorf("error file does not say the attempts ran out:\n%s", data)
	}
	if !strings.Contains(string(data), `"failed_step_type":"sink:output"`) {
		t.Errorf("error file does not name the failing sink:\n%s", data)
	}
}
