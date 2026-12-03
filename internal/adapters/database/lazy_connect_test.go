package database

import (
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/engine"
)

// deadDSN points at a port nothing listens on. Building an adapter against it must not dial: an
// idle instance should not connect to a database it has not yet been asked to use.
func deadDSN(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	return fmt.Sprintf("postgres://dim:dim@127.0.0.1:%d/dim?sslmode=disable&connect_timeout=1", port)
}

func TestDatabaseSourceBuildsWithoutConnecting(t *testing.T) {
	out := engine.NewChannel("out", 1)
	src, err := NewDatabaseSource(&SourceConfig{
		Driver:          "postgres",
		DSN:             deadDSN(t),
		Query:           "SELECT id, updated_at FROM t WHERE updated_at > $1",
		WatermarkColumn: "updated_at",
		WatermarkType:   "timestamp",
		Schedule:        time.Hour,
	}, out)
	if err != nil {
		t.Fatalf("building a source against an unreachable database failed; it must wait until Start: %v", err)
	}
	if src == nil {
		t.Fatal("nil source")
	}
}

func TestDatabaseSinkBuildsWithoutConnecting(t *testing.T) {
	sink, err := NewDatabaseSink(&SinkConfig{
		Driver:        "postgres",
		DSN:           deadDSN(t),
		Table:         "t",
		InsertColumns: []string{"id"},
	})
	if err != nil {
		t.Fatalf("building a sink against an unreachable database failed; it must connect on first write: %v", err)
	}
	sink.Close()
}
