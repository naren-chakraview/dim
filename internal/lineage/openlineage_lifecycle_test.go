package lineage

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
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
	body, _ := io.ReadAll(req.Body)
	var payload struct {
		Events []map[string]interface{} `json:"events"`
	}
	_ = json.Unmarshal(body, &payload)
	r.mu.Lock()
	r.events = append(r.events, payload.Events...)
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
