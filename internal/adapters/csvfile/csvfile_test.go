package csvfile

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/engine"
)

func msg(body interface{}) *engine.Message { return engine.NewMessage(body, "r", "") }

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The header is the first message's keys in sorted order, and each message is one row.
func TestSinkWritesTheFirstMessagesKeysAsHeaderThenRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.csv")
	s, err := NewSink(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if err := s.Write(ctx, msg(map[string]interface{}{"name": "Ada", "id": 1.0})); err != nil {
		t.Fatal(err)
	}
	if err := s.Write(ctx, msg(map[string]interface{}{"id": 2.0, "name": "Grace"})); err != nil {
		t.Fatal(err)
	}
	want := "id,name\n1,Ada\n2,Grace\n"
	if got := read(t, path); got != want {
		t.Fatalf("file = %q, want %q", got, want)
	}
}

// A message whose fields differ from the columns is refused and writes nothing.
func TestSinkRefusesAMessageWithOtherFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.csv")
	s, _ := NewSink(path)
	defer s.Close()
	ctx := context.Background()
	_ = s.Write(ctx, msg(map[string]interface{}{"id": "1", "name": "Ada"}))
	for _, body := range []map[string]interface{}{
		{"id": "2"},
		{"id": "2", "name": "Grace", "extra": "x"},
		{"id": "2", "other": "x"},
	} {
		if err := s.Write(ctx, msg(body)); err == nil {
			t.Fatalf("body %v was written", body)
		}
	}
	if got := read(t, path); got != "id,name\n1,Ada\n" {
		t.Fatalf("file changed by refused messages: %q", got)
	}
}

func TestSinkRefusesANonObjectBodyAndAnEmptyObject(t *testing.T) {
	s, _ := NewSink(filepath.Join(t.TempDir(), "out.csv"))
	defer s.Close()
	if err := s.Write(context.Background(), msg("text")); err == nil {
		t.Fatal("a string body was written")
	}
	if err := s.Write(context.Background(), msg(map[string]interface{}{})); err == nil {
		t.Fatal("an empty object was written")
	}
}

// An existing file keeps its header: a restarted sink writes in that column order.
func TestSinkReusesTheHeaderOfAnExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.csv")
	if err := os.WriteFile(path, []byte("b,a\nx,y\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := NewSink(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Write(context.Background(), msg(map[string]interface{}{"a": "1", "b": "2"})); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != "b,a\nx,y\n2,1\n" {
		t.Fatalf("file = %q", got)
	}
}

func TestSinkCellText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.csv")
	s, _ := NewSink(path)
	defer s.Close()
	body := map[string]interface{}{
		"n":    nil,
		"b":    true,
		"f":    2.5,
		"i":    int64(7),
		"obj":  map[string]interface{}{"k": "v"},
		"text": "a,b",
	}
	if err := s.Write(context.Background(), msg(body)); err != nil {
		t.Fatal(err)
	}
	want := "b,f,i,n,obj,text\ntrue,2.5,7,,\"{\"\"k\"\":\"\"v\"\"}\",\"a,b\"\n"
	if got := read(t, path); got != want {
		t.Fatalf("file = %q, want %q", got, want)
	}
}

func TestSourceEmitsRowsAndTheRowsAppendedLater(t *testing.T) {
	path := filepath.Join(t.TempDir(), "in.csv")
	if err := os.WriteFile(path, []byte("id,name\n1,Ada\n2,Grace\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := engine.NewChannel("csv-test", 10)
	src, err := NewSource(path, 20*time.Millisecond, out)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go src.Start(ctx)

	recv := func() map[string]interface{} {
		rctx, rc := context.WithTimeout(ctx, 3*time.Second)
		defer rc()
		m, err := out.Recv(rctx)
		if err != nil {
			t.Fatalf("no message: %v", err)
		}
		return m.Body.(map[string]interface{})
	}
	if b := recv(); b["id"] != "1" || b["name"] != "Ada" {
		t.Fatalf("first row = %v", b)
	}
	if b := recv(); b["id"] != "2" || b["name"] != "Grace" {
		t.Fatalf("second row = %v", b)
	}

	f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	f.WriteString("3,Edsger\n")
	f.Close()
	if b := recv(); b["id"] != "3" || b["name"] != "Edsger" {
		t.Fatalf("appended row = %v", b)
	}
}

// A row with the wrong number of cells is not emitted, and nothing after it is either, until it is
// complete. A half-written row is never sent as if it were whole.
func TestSourceHoldsAtAMalformedRow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "in.csv")
	if err := os.WriteFile(path, []byte("id,name\n1,Ada\n2\n3,Edsger\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := engine.NewChannel("csv-test", 10)
	src, _ := NewSource(path, 20*time.Millisecond, out)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go src.Start(ctx)

	rctx, rc := context.WithTimeout(ctx, 3*time.Second)
	defer rc()
	m, err := out.Recv(rctx)
	if err != nil || m.Body.(map[string]interface{})["name"] != "Ada" {
		t.Fatalf("first row not emitted: %v", err)
	}
	// Nothing further should arrive while row 2 is short.
	nctx, nc := context.WithTimeout(ctx, 200*time.Millisecond)
	defer nc()
	if m, err := out.Recv(nctx); err == nil {
		t.Fatalf("a row past the malformed one was emitted: %v", m.Body)
	}
}
