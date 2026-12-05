package file

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/naren-chakraview/dim/internal/engine"
)

// FileSink reads messages from an input channel and writes them to a local file in JSONL format.
// It applies backpressure: the channel read blocks the sink until capacity is available.
// The sink spawns a goroutine that continuously reads from the channel and appends JSON lines to the file.
type FileSink struct {
	path      string          // filesystem path to the output file
	inChan    *engine.Channel // input channel to drain
	file      *os.File        // open file handle
	done      chan struct{}   // signal to stop the main loop
	closeOnce sync.Once       // ensure Close() can be called multiple times safely

	// onWritten, when set, runs after each message is written. Its error is reported, not fatal:
	// the message is already in the file.
	onWritten func(context.Context, *engine.Message) error

	mu       sync.Mutex
	stopRecv context.CancelFunc // stops receiving; the loop then writes what is queued
	stopped  chan struct{}      // closed when the loop has returned
}

// OnWritten sets the function that runs after each successful write. Call it before Start.
func (s *FileSink) OnWritten(fn func(context.Context, *engine.Message) error) {
	s.onWritten = fn
}

// NewFileSink creates a new file sink that will write to the given path.
// It creates the file if it doesn't exist, and appends if it does.
// Parent directories are created if they don't exist.
// Returns an error if the path cannot be opened or directories cannot be created.
func NewFileSink(path string, inChan *engine.Channel) (*FileSink, error) {
	if inChan == nil {
		return nil, fmt.Errorf("input channel cannot be nil")
	}

	// Ensure parent directories exist
	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create parent directories for %q: %w", path, err)
		}
	}

	// Open the file for writing: create if it doesn't exist, append if it does
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %q: %w", path, err)
	}

	return &FileSink{
		path:   path,
		inChan: inChan,
		file:   file,
		done:   make(chan struct{}),
	}, nil
}

// Start begins the main sink loop in a background goroutine.
// It reads messages from the input channel, marshals them to JSON, and writes them as JSONL to the file.
// The loop continues until ctx is cancelled or an error occurs.
// Start returns immediately; the goroutine runs in the background.
func (s *FileSink) Start(ctx context.Context) {
	recvCtx, cancel := context.WithCancel(ctx)
	stopped := make(chan struct{})
	s.mu.Lock()
	s.stopRecv, s.stopped = cancel, stopped
	s.mu.Unlock()
	go func() {
		defer close(stopped)
		s.run(ctx, recvCtx)
	}()
}

// Drain stops the sink taking new messages and writes the ones already queued, then returns. It
// returns when the queue is written, or when ctx ends first. Call it before Close: Close does not
// write what is queued.
func (s *FileSink) Drain(ctx context.Context) error {
	s.mu.Lock()
	cancel, stopped := s.stopRecv, s.stopped
	s.mu.Unlock()
	if cancel == nil {
		return nil // never started
	}
	cancel()
	select {
	case <-stopped:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// run is the main loop that processes messages from the channel.
// It blocks until the context is cancelled.
func (s *FileSink) run(ctx, recvCtx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.done:
			return
		default:
		}

		// Try to receive a message (this blocks until a message is available or ctx is cancelled)
		msg, err := s.inChan.Recv(recvCtx)
		if err != nil {
			// Receiving stopped: a drain, or shutdown. A drain writes what is queued; a cancelled
			// context means shutdown is abandoning the queue.
			if ctx.Err() == nil {
				for m := s.inChan.TryRecv(); m != nil; m = s.inChan.TryRecv() {
					if !s.write(ctx, m) {
						return
					}
				}
			}
			return
		}

		// If the channel is closed, msg will be nil
		if msg == nil {
			return
		}

		if !s.write(ctx, msg) {
			return
		}
	}
}

// write appends one message as a JSON line. It returns false when the file cannot be written,
// which ends the loop.
func (s *FileSink) write(ctx context.Context, msg *engine.Message) bool {
	// Marshal the message to JSON
	data, err := json.Marshal(msg)
	if err != nil {
		// Log the error but continue processing (don't crash the sink)
		fmt.Fprintf(os.Stderr, "failed to marshal message to JSON: %v\n", err)
		return true
	}
	// Write the JSON data and a newline to the file
	if _, err := s.file.Write(data); err != nil {
		fmt.Fprintf(os.Stderr, "failed to write to file: %v\n", err)
		return false
	}
	if _, err := s.file.Write([]byte("\n")); err != nil {
		fmt.Fprintf(os.Stderr, "failed to write newline to file: %v\n", err)
		return false
	}
	if s.onWritten != nil {
		if err := s.onWritten(ctx, msg); err != nil {
			fmt.Fprintf(os.Stderr, "record not kept (correlation_id=%s): %v\n", msg.Metadata.CorrelationID, err)
		}
	}
	return true
}

// Close gracefully shuts down the sink, closes the done channel, and closes the file.
// It should be called before the context is cancelled to ensure all buffered data is flushed.
// Safe to call multiple times.
func (s *FileSink) Close() error {
	var closeErr error
	s.closeOnce.Do(func() {
		close(s.done)
		closeErr = s.file.Close()
	})
	return closeErr
}
