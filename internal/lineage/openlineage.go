package lineage

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// errEmitterStopped is returned by Emit after Stop has begun.
var errEmitterStopped = errors.New("openlineage emitter is stopped")

// OpenLineageEmitter publishes lineage events to Marquez via OpenLineage API (M1.7.2)
// Supports dead-letter routing for failed exports (M1.7.4, R20)
type OpenLineageEmitter struct {
	marquezURL   string
	httpClient   *http.Client
	eventCh      chan *OpenLineageEvent
	batchSize    int
	flushTicker  *time.Ticker
	deadLetterCh chan interface{} // Channel for failed export messages (M1.7.4, R20)

	// mu guards closed and eventCh's close. Emit holds it for reading across its send, so Stop can
	// close eventCh only when no send is in progress.
	mu     sync.RWMutex
	closed bool
	// started is set by Start; stopped is closed when the batch loop has flushed and exited.
	started atomic.Bool
	stopped chan struct{}
	// dropped counts events Emit refused because the queue was full.
	dropped int64
}

// OpenLineageEvent represents a lineage event in OpenLineage format
type OpenLineageEvent struct {
	EventType string `json:"eventType"` // START, COMPLETE, FAIL, ABORT
	EventTime string `json:"eventTime"` // RFC3339 format
	// SchemaURL names the OpenLineage spec version the event follows. Marquez refuses an event without it (422).
	SchemaURL string    `json:"schemaURL"`
	Run       *Run      `json:"run"`
	Job       *Job      `json:"job"`
	Inputs    []Dataset `json:"inputs,omitempty"`
	Outputs   []Dataset `json:"outputs,omitempty"`
	Producer  string    `json:"producer"` // e.g., "https://github.com/naren-chakraview/dim"
}

// Run represents a job run in OpenLineage
type Run struct {
	RunID  string                 `json:"runId"`
	Facets map[string]interface{} `json:"facets,omitempty"`
}

// Job represents a job in OpenLineage
type Job struct {
	Namespace string                 `json:"namespace"`
	Name      string                 `json:"name"`
	Facets    map[string]interface{} `json:"facets,omitempty"`
}

// Dataset represents an input or output dataset
type Dataset struct {
	Namespace string                 `json:"namespace"`
	Name      string                 `json:"name"`
	Facets    map[string]interface{} `json:"facets,omitempty"`
}

// SchemaDatasetFacet describes the schema of a dataset (M1.7.3)
type SchemaDatasetFacet struct {
	Producer  string        `json:"_producer"`  // Marquez refuses a facet without _producer (422)
	SchemaURL string        `json:"_schemaURL"` // ...or without _schemaURL
	Fields    []SchemaField `json:"fields"`
}

// SchemaField describes a field in a schema
type SchemaField struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
	Nullable    bool   `json:"nullable"`
}

// NewOpenLineageEmitter creates a new emitter (M1.7.2)
func NewOpenLineageEmitter(marquezURL string, batchSize int, flushIntervalMs int) *OpenLineageEmitter {
	return NewOpenLineageEmitterWithDeadLetter(marquezURL, batchSize, flushIntervalMs, nil)
}

// NewOpenLineageEmitterWithDeadLetter creates a new emitter with optional dead-letter routing (M1.7.4, R20)
func NewOpenLineageEmitterWithDeadLetter(marquezURL string, batchSize int, flushIntervalMs int, deadLetterCh chan interface{}) *OpenLineageEmitter {
	// A batch size or interval of zero or less takes the documented default. Any other value is used as
	// given: the loader refuses an explicit zero, so a value reaching here is a choice.
	if batchSize < 1 {
		batchSize = DefaultBatchSize
	}
	if flushIntervalMs < 1 {
		flushIntervalMs = DefaultFlushIntervalMs
	}

	return &OpenLineageEmitter{
		marquezURL:   marquezURL,
		httpClient:   &http.Client{Timeout: 10 * time.Second},
		eventCh:      make(chan *OpenLineageEvent, batchSize*2),
		batchSize:    batchSize,
		flushTicker:  time.NewTicker(time.Duration(flushIntervalMs) * time.Millisecond),
		deadLetterCh: deadLetterCh,
		stopped:      make(chan struct{}),
	}
}

// Documented export defaults, used when a setting is zero or less.
const (
	DefaultBatchSize       = 100
	DefaultFlushIntervalMs = 5000
)

// Emit queues an event for publishing. It never blocks: a full queue drops the event and counts it
// (Dropped). After Stop, Emit returns an error.
func (ole *OpenLineageEmitter) Emit(event *OpenLineageEvent) error {
	ole.mu.RLock()
	defer ole.mu.RUnlock()
	if ole.closed {
		return errEmitterStopped
	}
	select {
	case ole.eventCh <- event:
		return nil
	default:
		atomic.AddInt64(&ole.dropped, 1)
		return fmt.Errorf("event queue full")
	}
}

// Dropped is the number of events Emit refused because the queue was full.
func (ole *OpenLineageEmitter) Dropped() int64 {
	return atomic.LoadInt64(&ole.dropped)
}

// Start begins the batch export loop.
func (ole *OpenLineageEmitter) Start(ctx context.Context) {
	ole.started.Store(true)
	go ole.batchExportLoop(ctx)
}

// batchExportLoop accumulates events and flushes them periodically. It exits when the event channel is
// closed (Stop) or the context is done; either way the events it holds, and those still queued, are
// flushed first.
func (ole *OpenLineageEmitter) batchExportLoop(ctx context.Context) {
	defer close(ole.stopped)
	batch := make([]*OpenLineageEvent, 0, ole.batchSize)

	for {
		select {
		case event, ok := <-ole.eventCh:
			if !ok {
				ole.flushRemaining(batch)
				return
			}
			batch = append(batch, event)
			if len(batch) >= ole.batchSize {
				_ = ole.flushBatch(ctx, batch)
				batch = make([]*OpenLineageEvent, 0, ole.batchSize)
			}

		case <-ole.flushTicker.C:
			if len(batch) > 0 {
				_ = ole.flushBatch(ctx, batch)
				batch = make([]*OpenLineageEvent, 0, ole.batchSize)
			}

		case <-ctx.Done():
			ole.flushRemaining(batch)
			return
		}
	}
}

// flushRemaining exports the held batch and every event still queued, in batches. It runs when the loop
// exits, so an event that was accepted by Emit is exported or dead-lettered, not discarded.
func (ole *OpenLineageEmitter) flushRemaining(batch []*OpenLineageEvent) {
	for {
		select {
		case event, ok := <-ole.eventCh:
			if ok {
				batch = append(batch, event)
				if len(batch) >= ole.batchSize {
					_ = ole.flushBatch(context.Background(), batch)
					batch = make([]*OpenLineageEvent, 0, ole.batchSize)
				}
				continue
			}
		default:
		}
		break
	}
	if len(batch) > 0 {
		_ = ole.flushBatch(context.Background(), batch)
	}
}

// flushBatch publishes accumulated events to Marquez
// Routes permanently-failed events to dead-letter if configured (M1.7.4, R20)
func (ole *OpenLineageEmitter) flushBatch(ctx context.Context, events []*OpenLineageEvent) error {
	// Marquez takes one OpenLineage event per POST to /api/v1/lineage (a batch envelope is refused with 422),
	// so each event is sent on its own. An event that cannot be sent is dead-lettered alone; the others in
	// the batch are still sent.
	url := fmt.Sprintf("%s/api/v1/lineage", ole.marquezURL)
	var firstErr error
	for _, evt := range events {
		payload, err := json.Marshal(evt)
		if err == nil {
			err = ole.postWithRetry(ctx, url, payload)
		}
		if err == nil {
			continue
		}
		if firstErr == nil {
			firstErr = err
		}
		// One line per failed event, so an export that is failing is visible even with no dead-letter sink (R11).
		log.Printf("[ERROR] openlineage: export failed (event %s, run %s, job %s): %v", evt.EventType, runIDOf(evt), jobNameOf(evt), err)
		// Permanent failure for this event: route it to dead-letter for analysis (M1.7.4, R20)
		if ole.deadLetterCh != nil {
			select {
			case ole.deadLetterCh <- evt:
			default:
				fmt.Printf("[WARN] dead-letter queue full, dropping failed event\n")
			}
		}
	}
	return firstErr
}

// runIDOf and jobNameOf name an event in its log line. Either may be missing on a malformed event.
func runIDOf(evt *OpenLineageEvent) string {
	if evt.Run == nil {
		return ""
	}
	return evt.Run.RunID
}

func jobNameOf(evt *OpenLineageEvent) string {
	if evt.Job == nil {
		return ""
	}
	return evt.Job.Name
}

// postWithRetry posts to Marquez with retry logic
func (ole *OpenLineageEmitter) postWithRetry(ctx context.Context, url string, payload []byte) error {
	const maxRetries = 3
	const backoffMs = 500

	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff
			backoff := time.Duration(backoffMs*(1<<uint(attempt-1))) * time.Millisecond
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		// POST request
		req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payload))
		if err != nil {
			lastErr = err
			continue
		}

		req.Header.Set("Content-Type", "application/json")

		resp, err := ole.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		defer resp.Body.Close()

		// Check status
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			// Success
			return nil
		}

		// Read error response
		body, _ := io.ReadAll(resp.Body)
		lastErr = fmt.Errorf("marquez returned %d: %s", resp.StatusCode, string(body))

		// Non-retryable error (e.g., 400, 404)
		if resp.StatusCode >= 400 && resp.StatusCode < 500 {
			return lastErr
		}
	}

	return lastErr
}

// Stop shuts the emitter down: Emit refuses from now on, queued events are exported, and Stop returns when
// the export has finished or ctx is done. Calling Stop more than once is safe.
func (ole *OpenLineageEmitter) Stop(ctx context.Context) error {
	ole.mu.Lock()
	if ole.closed {
		ole.mu.Unlock()
	} else {
		ole.closed = true
		ole.flushTicker.Stop()
		close(ole.eventCh)
		ole.mu.Unlock()
	}

	if !ole.started.Load() {
		// No loop to flush: export what is queued here.
		ole.flushRemaining(nil)
		return nil
	}
	select {
	case <-ole.stopped:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("shutdown timeout: %w", ctx.Err())
	}
}
