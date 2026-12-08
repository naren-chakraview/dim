package factory

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/adapters/file"
	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
)

func recordsConfig(retention int) *config.RouteConfig {
	return &config.RouteConfig{Routes: map[string]config.RouteSpec{
		"invoices": {
			Records:   &config.RecordsSpec{RetentionDays: retention},
			Contracts: []config.ContractSpec{{ID: "invoice.v1"}},
		},
		"other": {},
	}}
}

// deliverOne sends one message through a channel sink with the recorder attached and returns what
// the record writer received.
func deliverOne(t *testing.T, ctx context.Context, cfg *config.RouteConfig, msg *engine.Message) []Record {
	t.Helper()
	var got []Record
	ctx = WithRecords(ctx, func(_ context.Context, rec Record) error {
		got = append(got, rec)
		return nil
	})
	cs := &channelSink{name: "output", in: engine.NewChannel("out", 1), write: func(context.Context, *engine.Message) error { return nil }}
	_ = attachDelivery(ctx, cs, cfg, "out")
	cs.deliver(ctx, msg)
	return got
}

// A delivered message from a records route is written with its identity, versions, schema and
// the retention window from the route.
func TestDeliveredRecordCarriesIdentityAndRetention(t *testing.T) {
	ingested := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	msg := engine.NewMessage(map[string]interface{}{"number": "INV-1"}, "invoices", "rv-7")
	msg.Metadata.CorrelationID = "corr-1"
	msg.Metadata.ContractVersion = "sha256:abc"
	msg.Metadata.IngestedAt = ingested
	msg.Metadata.FunctionHash = "sha256:fn"

	got := deliverOne(t, context.Background(), recordsConfig(30), msg)
	if len(got) != 1 {
		t.Fatalf("records written = %d, want 1", len(got))
	}
	r := got[0]
	if r.Route != "invoices" || r.Schema != "invoice.v1" || r.RecordID != "corr-1" {
		t.Errorf("identity = %q/%q/%q", r.Route, r.Schema, r.RecordID)
	}
	if r.FunctionHash != "sha256:fn" {
		t.Errorf("function hash = %q, want the hash the function step set", r.FunctionHash)
	}
	if r.RouteVersion != "rv-7" || r.ContractVersion != "sha256:abc" {
		t.Errorf("versions = %q, %q", r.RouteVersion, r.ContractVersion)
	}
	if want := ingested.Add(30 * 24 * time.Hour); !r.ExpiresAt.Equal(want) {
		t.Errorf("expires = %v, want %v", r.ExpiresAt, want)
	}
}

// A route that does not declare a records block keeps nothing, even when a writer is present.
func TestRouteWithoutRecordsBlockKeepsNothing(t *testing.T) {
	msg := engine.NewMessage(map[string]interface{}{}, "other", "rv-1")
	if got := deliverOne(t, context.Background(), recordsConfig(30), msg); len(got) != 0 {
		t.Fatalf("records written = %d, want 0", len(got))
	}
}

// A build without a record writer keeps nothing for a records route: the store is an
// instance-database feature, and a local build has none.
func TestNoWriterMeansNothingKept(t *testing.T) {
	cs := &channelSink{name: "output", in: engine.NewChannel("out", 1), write: func(context.Context, *engine.Message) error { return nil }}
	_ = attachDelivery(context.Background(), cs, recordsConfig(30), "out")
	if cs.onDelivered != nil {
		t.Fatal("recorder attached without a record writer")
	}
}

// A record that fails to store does not fail the delivery: the message reached the sink, so it
// is not dead-lettered; only its record is missing, and that is logged.
func TestRecordWriteFailureDoesNotFailDelivery(t *testing.T) {
	ctx := WithRecords(context.Background(), func(context.Context, Record) error {
		return errTest
	})
	delivered := 0
	cs := &channelSink{name: "output", in: engine.NewChannel("out", 1), write: func(context.Context, *engine.Message) error {
		delivered++
		return nil
	}}
	_ = attachDelivery(ctx, cs, recordsConfig(30), "out")
	cs.deliver(ctx, engine.NewMessage(map[string]interface{}{}, "invoices", "rv-1"))
	if delivered != 1 {
		t.Fatalf("delivered = %d, want 1", delivered)
	}
}

var errTest = errString("store down")

type errString string

func (e errString) Error() string { return string(e) }

// A route whose output is a file sink keeps its records too. The file sink is the common output,
// and it has no channel delivery path of its own, so it needs the same record hook.
func TestFileSinkRouteKeepsRecords(t *testing.T) {
	in := engine.NewChannel("out", 1)
	fs, err := file.NewFileSink(filepath.Join(t.TempDir(), "out.jsonl"), in)
	if err != nil {
		t.Fatal(err)
	}
	adapter := &FileSinkAdapter{sink: fs}

	var mu sync.Mutex
	var got []Record
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx = WithRecords(ctx, func(_ context.Context, rec Record) error {
		mu.Lock()
		defer mu.Unlock()
		got = append(got, rec)
		return nil
	})
	_ = attachDelivery(ctx, adapter, recordsConfig(30), "out")
	if err := adapter.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer adapter.Stop()

	msg := engine.NewMessage(map[string]interface{}{"number": "INV-1"}, "invoices", "rv-7")
	msg.Metadata.CorrelationID = "corr-1"
	msg.Metadata.FunctionHash = "sha256:fn"
	if err := in.Send(ctx, msg); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		n := len(got)
		mu.Unlock()
		if n > 0 || time.Now().After(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 1 {
		t.Fatalf("records written = %d, want 1 for a file-sink route", len(got))
	}
	if got[0].RecordID != "corr-1" || got[0].FunctionHash != "sha256:fn" {
		t.Fatalf("record = %+v, want the message's id and function hash", got[0])
	}
}
