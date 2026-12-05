// Package csvfile reads and writes CSV files as dim messages: a source emits one message per data
// row, a sink writes one row per message. The file's first row is its header.
//
// The sink takes its columns from the first message it writes, in sorted key order, unless the
// file already has a header, in which case that header is used. A message whose fields are not
// exactly the columns is refused (the route sends it to its error path); it is never written with
// blanks or dropped columns.
package csvfile

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/naren-chakraview/dim/internal/engine"
)

// Sink writes each message as one CSV row.
type Sink struct {
	path    string
	mu      sync.Mutex
	f       *os.File
	w       *csv.Writer
	columns []string // nil until the header is known
}

// NewSink opens path for appending, creating it if needed. If the file already has a header row,
// that header is the sink's columns.
func NewSink(path string) (*Sink, error) {
	if path == "" {
		return nil, errors.New("csv sink: path is required")
	}
	cols, err := readHeader(path)
	if err != nil {
		return nil, fmt.Errorf("csv sink %s: %w", path, err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, fmt.Errorf("csv sink %s: %w", path, err)
	}
	return &Sink{path: path, f: f, w: csv.NewWriter(f), columns: cols}, nil
}

// readHeader returns the first row of an existing non-empty file, or nil when there is none.
func readHeader(path string) ([]string, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	row, err := csv.NewReader(f).Read()
	if errors.Is(err, io.EOF) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading header: %w", err)
	}
	return row, nil
}

// Write appends one message as a row. It returns an error, and writes nothing, when the body is
// not an object or its fields are not the file's columns.
func (s *Sink) Write(_ context.Context, msg *engine.Message) error {
	body, ok := msg.Body.(map[string]interface{})
	if !ok {
		return fmt.Errorf("csv sink: the body must be an object, got %T", msg.Body)
	}
	if len(body) == 0 {
		return errors.New("csv sink: the body has no fields")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.columns == nil {
		cols := make([]string, 0, len(body))
		for k := range body {
			cols = append(cols, k)
		}
		sort.Strings(cols)
		s.columns = cols
		if err := s.w.Write(cols); err != nil {
			return err
		}
	} else if !sameFields(body, s.columns) {
		keys := make([]string, 0, len(body))
		for k := range body {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		return fmt.Errorf("csv sink: message fields %v do not match the file's columns %v", keys, s.columns)
	}

	row := make([]string, len(s.columns))
	for i, c := range s.columns {
		cell, err := cellText(body[c])
		if err != nil {
			return fmt.Errorf("csv sink: column %q: %w", c, err)
		}
		row[i] = cell
	}
	if err := s.w.Write(row); err != nil {
		return err
	}
	s.w.Flush()
	return s.w.Error()
}

func sameFields(body map[string]interface{}, columns []string) bool {
	if len(body) != len(columns) {
		return false
	}
	for _, c := range columns {
		if _, ok := body[c]; !ok {
			return false
		}
	}
	return true
}

// cellText renders one field. Strings are written as they are, numbers and booleans in their plain
// form, null as an empty cell, and objects or arrays as JSON.
func cellText(v interface{}) (string, error) {
	switch x := v.(type) {
	case nil:
		return "", nil
	case string:
		return x, nil
	case bool:
		return strconv.FormatBool(x), nil
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64), nil
	case int:
		return strconv.Itoa(x), nil
	case int64:
		return strconv.FormatInt(x, 10), nil
	default:
		b, err := json.Marshal(x)
		if err != nil {
			return "", err
		}
		return string(b), nil
	}
}

// Close flushes and closes the file.
func (s *Sink) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.w.Flush()
	if err := s.w.Error(); err != nil {
		s.f.Close()
		return err
	}
	return s.f.Close()
}

// Source emits one message per data row of a CSV file, with the header's names as keys and the
// cells as strings. It polls the file every schedule for rows appended since the last read. Rows
// already read are remembered in memory only: a restart reads the file again from the top.
//
// A row whose cell count differs from the header stops the read at that row; it is logged and
// retried on the next poll, so a row still being written is not emitted half-written.
type Source struct {
	path     string
	schedule time.Duration
	out      *engine.Channel
	emitted  int // data rows already sent
}

// NewSource returns a source for path, polling every schedule (default 5s when zero).
func NewSource(path string, schedule time.Duration, out *engine.Channel) (*Source, error) {
	if path == "" {
		return nil, errors.New("csv source: path is required")
	}
	if schedule <= 0 {
		schedule = 5 * time.Second
	}
	return &Source{path: path, schedule: schedule, out: out}, nil
}

// Start reads the file now and then every schedule, until ctx is done.
func (s *Source) Start(ctx context.Context) error {
	if err := s.readNew(ctx); err != nil {
		return err
	}
	ticker := time.NewTicker(s.schedule)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := s.readNew(ctx); err != nil {
				return err
			}
		}
	}
}

func (s *Source) readNew(ctx context.Context) error {
	f, err := os.Open(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil // not written yet; the next poll looks again
	}
	if err != nil {
		return fmt.Errorf("csv source %s: %w", s.path, err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err != nil {
		log.Printf("[WARN] csv source %s: header not readable yet: %v", s.path, err)
		return nil
	}

	for i := 0; ; i++ {
		row, err := r.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			log.Printf("[WARN] csv source %s: row %d not readable yet, retrying: %v", s.path, i+1, err)
			return nil
		}
		if i < s.emitted {
			continue
		}
		if len(row) != len(header) {
			log.Printf("[WARN] csv source %s: row %d has %d cells, header has %d; retrying on the next poll", s.path, i+1, len(row), len(header))
			return nil
		}
		body := make(map[string]interface{}, len(header))
		for j, name := range header {
			body[name] = row[j]
		}
		if err := s.out.Send(ctx, engine.NewMessage(body, "csv-source", "")); err != nil {
			return err
		}
		s.emitted++
	}
}

// Close is a no-op: the file is opened and closed on each read.
func (s *Source) Close() error { return nil }
