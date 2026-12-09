package lineage

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

// recordingMarquez answers every POST and records the events it was sent.
type recordingMarquez struct {
	mu     sync.Mutex
	events []map[string]interface{}
}

func (r *recordingMarquez) handler(w http.ResponseWriter, req *http.Request) {
	// Marquez takes one event per POST: the body is the event.
	body, _ := io.ReadAll(req.Body)
	var ev map[string]interface{}
	_ = json.Unmarshal(body, &ev)
	r.mu.Lock()
	r.events = append(r.events, ev)
	r.mu.Unlock()
	w.WriteHeader(http.StatusOK)
}

func (r *recordingMarquez) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.events)
}

func newRunEvent(id string) *OpenLineageEvent {
	return &OpenLineageEvent{EventType: "COMPLETE", EventTime: time.Now().UTC().Format(time.RFC3339),
		Producer: "https://github.com/naren-chakraview/dim", Run: &Run{RunID: id}, Job: &Job{Namespace: "dim", Name: "r"}}
}

// Stop exports events that were accepted and still queued, not only those already in a batch.
func TestStopExportsQueuedEvents(t *testing.T) {
	rec := &recordingMarquez{}
	srv := httptest.NewServer(http.HandlerFunc(rec.handler))
	defer srv.Close()

	// A long flush interval and a large batch: nothing is exported until Stop.
	em := NewOpenLineageEmitter(srv.URL, 100, 60000)
	em.Start(context.Background())
	for i := 0; i < 3; i++ {
		if err := em.Emit(newRunEvent("run")); err != nil {
			t.Fatal(err)
		}
	}
	if err := em.Stop(context.Background()); err != nil {
		t.Fatalf("stop: %v", err)
	}
	if n := rec.count(); n != 3 {
		t.Fatalf("exported %d events at stop, want 3", n)
	}
}

// Emit after Stop returns an error. It must not panic on the closed queue.
func TestEmitAfterStopReturnsAnError(t *testing.T) {
	em := NewOpenLineageEmitter("http://127.0.0.1:1", 10, 60000)
	em.Start(context.Background())
	if err := em.Stop(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := em.Emit(newRunEvent("late")); err == nil {
		t.Fatal("Emit after Stop returned nil")
	}
}

// Stop may be called twice.
func TestStopTwiceIsSafe(t *testing.T) {
	em := NewOpenLineageEmitter("http://127.0.0.1:1", 10, 60000)
	em.Start(context.Background())
	if err := em.Stop(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := em.Stop(context.Background()); err != nil {
		t.Fatalf("second stop: %v", err)
	}
}

// A full queue drops the event, counts it, and does not block.
func TestFullQueueDropsAndCounts(t *testing.T) {
	// Not started, so nothing drains the queue. Batch 1 gives a queue of 2.
	em := NewOpenLineageEmitter("http://127.0.0.1:1", 1, 60000)
	var refused int
	for i := 0; i < 5; i++ {
		if err := em.Emit(newRunEvent("q")); err != nil {
			refused++
		}
	}
	if refused != 3 {
		t.Fatalf("refused %d of 5, want 3", refused)
	}
	if d := em.Dropped(); d != 3 {
		t.Fatalf("Dropped() = %d, want 3", d)
	}
}

// A flush interval below 100 ms is used as given, not replaced: the export still happens on time.
func TestShortFlushIntervalIsUsed(t *testing.T) {
	rec := &recordingMarquez{}
	srv := httptest.NewServer(http.HandlerFunc(rec.handler))
	defer srv.Close()

	em := NewOpenLineageEmitter(srv.URL, 100, 20)
	em.Start(context.Background())
	defer em.Stop(context.Background())
	_ = em.Emit(newRunEvent("fast"))
	deadline := time.Now().Add(2 * time.Second)
	for rec.count() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if rec.count() != 1 {
		t.Fatal("event was not exported within 2s at a 20ms flush interval")
	}
}

// R14, the "or logged" branch: events that cannot be exported at shutdown are each logged, so none is lost
// silently. The endpoint is closed, so every export fails.
func TestStopLogsEventsItCannotExport(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()

	var logs bytes.Buffer
	log.SetOutput(&logs)
	defer log.SetOutput(os.Stderr)

	em := NewOpenLineageEmitter(url, 100, 60000) // nothing is exported until Stop
	em.Start(context.Background())
	for _, id := range []string{"run-x", "run-y"} {
		if err := em.Emit(newRunEvent(id)); err != nil {
			t.Fatal(err)
		}
	}
	if err := em.Stop(context.Background()); err != nil {
		t.Fatalf("stop: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("log lines = %d, want 2 (one per unsent event):\n%s", len(lines), logs.String())
	}
	for _, id := range []string{"run-x", "run-y"} {
		if !strings.Contains(logs.String(), id) {
			t.Fatalf("no log line names unsent run %s:\n%s", id, logs.String())
		}
	}
}
