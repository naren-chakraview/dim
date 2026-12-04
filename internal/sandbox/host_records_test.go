package sandbox

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/functions"
	"github.com/naren-chakraview/dim/internal/policy"
)

// fakeRecords serves bodies by schema and record ID, and counts the reads it serves.
type fakeRecords struct {
	mu    sync.Mutex
	rows  map[string][]json.RawMessage
	err   error
	reads int
}

func (f *fakeRecords) RecordBodies(_ context.Context, schema, id string) ([]json.RawMessage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reads++
	if f.err != nil {
		return nil, f.err
	}
	return f.rows[schema+"/"+id], nil
}

func (f *fakeRecords) readCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reads
}

// recordEngine builds an engine over one fixture whose manifest output is outRef.
func recordEngine(t *testing.T, cfg Config, broker ToolBroker, reader RecordReader, name, outRef string) (*Engine, string) {
	t.Helper()
	b := fixture(t, name)
	sum := sha256.Sum256(b)
	h := "sha256:" + hex.EncodeToString(sum[:])
	m := manifestFor(name)
	m.Output = outRef
	src := memSource{fns: map[string]Function{h: {Module: b, Manifest: m}}}
	if cfg.Deadline == 0 {
		cfg.Deadline = 2 * time.Second
	}
	if cfg.MemoryMB == 0 {
		cfg.MemoryMB = 16
	}
	if cfg.Concurrency == 0 {
		cfg.Concurrency = 8
	}
	if cfg.PolicyTrust == nil {
		cfg.PolicyTrust, _ = functions.ParseTrust("none")
	}
	e, err := New(context.Background(), cfg, src, broker, WithRecords(reader))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { e.Close(context.Background()) })
	return e, h
}

// signedGrant returns a grant from a trusted key for runID, naming the tools given.
func signedGrant(t *testing.T, tools ...policy.GrantTool) (*policy.Grant, *functions.Trust) {
	t.Helper()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	trust, err := functions.ParseTrust("ed25519:" + base64.StdEncoding.EncodeToString(pub))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	g, err := policy.Sign(priv, policy.Body{GrantID: "g", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour),
		RunID: "r1", Tools: tools})
	if err != nil {
		t.Fatal(err)
	}
	return &g, trust
}

func invoiceRecords() *fakeRecords {
	return &fakeRecords{rows: map[string][]json.RawMessage{
		"invoice.v1/r1": {json.RawMessage(sampleInvoice)},
	}}
}

// Without a grant, get_record is denied and the store is not read.
func TestGetRecordWithoutGrantIsDenied(t *testing.T) {
	reader := invoiceRecords()
	e, h := recordEngine(t, Config{Ceiling: policy.NewCeiling("get_record")}, nil, reader, "get_record", "invoice.v1[]")
	_, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h, Input: json.RawMessage(sampleInvoice), RunID: "r1"})
	if !errors.Is(err, ErrDenied) || reader.readCount() != 0 {
		t.Fatalf("err = %v, reads = %d; want a denial and no store read", err, reader.readCount())
	}
}

// A grant that names get_record for this schema and ID, inside the ceiling, returns the record.
func TestGetRecordWithGrantReturnsTheRecord(t *testing.T) {
	reader := invoiceRecords()
	g, trust := signedGrant(t, policy.GrantTool{Name: "get_record", Args: map[string]interface{}{"schema": "invoice.v1", "id": "r1"}})
	e, h := recordEngine(t, Config{Ceiling: policy.NewCeiling("get_record"), PolicyTrust: trust}, nil, reader, "get_record", "invoice.v1[]")
	out, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h, Input: json.RawMessage(sampleInvoice), RunID: "r1", Grant: g})
	if err != nil {
		t.Fatalf("granted get_record: %v", err)
	}
	if string(out) != "["+sampleInvoice+"]" {
		t.Fatalf("output = %s", out)
	}
	if reader.readCount() != 1 {
		t.Fatalf("store reads = %d, want 1", reader.readCount())
	}
}

// A grant constrained to another record ID does not cover this call: the store is not read.
func TestGetRecordForAnotherRecordIsDenied(t *testing.T) {
	reader := invoiceRecords()
	g, trust := signedGrant(t, policy.GrantTool{Name: "get_record", Args: map[string]interface{}{"schema": "invoice.v1", "id": "r2"}})
	e, h := recordEngine(t, Config{Ceiling: policy.NewCeiling("get_record"), PolicyTrust: trust}, nil, reader, "get_record", "invoice.v1[]")
	_, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h, Input: json.RawMessage(sampleInvoice), RunID: "r1", Grant: g})
	if !errors.Is(err, ErrDenied) || reader.readCount() != 0 {
		t.Fatalf("err = %v, reads = %d; want a denial and no store read", err, reader.readCount())
	}
}

// The ceiling bounds get_record exactly as it bounds call_tool: a grant alone is not enough.
func TestGetRecordOutsideTheCeilingIsDenied(t *testing.T) {
	reader := invoiceRecords()
	g, trust := signedGrant(t, policy.GrantTool{Name: "get_record"})
	e, h := recordEngine(t, Config{Ceiling: policy.NewCeiling("lookup"), PolicyTrust: trust}, nil, reader, "get_record", "invoice.v1[]")
	_, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h, Input: json.RawMessage(sampleInvoice), RunID: "r1", Grant: g})
	if !errors.Is(err, ErrDenied) || reader.readCount() != 0 {
		t.Fatalf("err = %v, reads = %d; want a denial and no store read", err, reader.readCount())
	}
}

// No record reader is configured: get_record is denied, even with a grant.
func TestGetRecordWithoutAReaderIsDenied(t *testing.T) {
	g, trust := signedGrant(t, policy.GrantTool{Name: "get_record"})
	e, h := recordEngine(t, Config{Ceiling: policy.NewCeiling("get_record"), PolicyTrust: trust}, nil, nil, "get_record", "invoice.v1[]")
	_, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h, Input: json.RawMessage(sampleInvoice), RunID: "r1", Grant: g})
	if !errors.Is(err, ErrDenied) {
		t.Fatalf("err = %v, want ErrDenied", err)
	}
}

// A store failure surfaces as a tool error, not as an empty result.
func TestGetRecordStoreFailureIsAToolError(t *testing.T) {
	reader := &fakeRecords{err: errors.New("database unreachable")}
	g, trust := signedGrant(t, policy.GrantTool{Name: "get_record"})
	e, h := recordEngine(t, Config{Ceiling: policy.NewCeiling("get_record"), PolicyTrust: trust}, nil, reader, "get_record", "invoice.v1[]")
	_, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h, Input: json.RawMessage(sampleInvoice), RunID: "r1", Grant: g})
	if !errors.Is(err, ErrTool) {
		t.Fatalf("err = %v, want ErrTool", err)
	}
}

// The reserved name cannot be reached through call_tool, even with a grant and a ceiling for it:
// the broker is not called and the store is not read.
func TestCallToolCannotReachGetRecord(t *testing.T) {
	broker := &fakeBroker{res: json.RawMessage(sampleInvoice)}
	reader := invoiceRecords()
	g, trust := signedGrant(t, policy.GrantTool{Name: "get_record"})
	e, h := recordEngine(t, Config{Ceiling: policy.NewCeiling("get_record"), PolicyTrust: trust}, broker, reader, "call_tool_reserved", "invoice.v1")
	_, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h, Input: json.RawMessage(sampleInvoice), RunID: "r1", Grant: g})
	if !errors.Is(err, ErrDenied) || broker.count() != 0 || reader.readCount() != 0 {
		t.Fatalf("err = %v, broker calls = %v, reads = %d; want a denial with neither reached", err, broker.calls, reader.readCount())
	}
}
