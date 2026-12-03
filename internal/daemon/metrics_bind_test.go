package daemon

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/observability"
)

// The metrics listener is bound before startMetricsServer returns, so a scraper can connect at
// once without the old fixed 100 ms sleep. A port already in use is an error the caller sees, not
// a log line followed by a server that never listens.
func TestMetricsListenerBoundWhenStartReturns(t *testing.T) {
	addr := freeAddr(t)
	srv, err := startMetricsServer(context.Background(), addr, observability.NewMetricsCollector(addr))
	if err != nil {
		t.Fatalf("startMetricsServer: %v", err)
	}
	defer srv.Close()

	// No retry, no sleep: the listener must already accept.
	conn, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		t.Fatalf("metrics port not listening as soon as start returned: %v", err)
	}
	conn.Close()
}

func TestMetricsPortInUseIsReturned(t *testing.T) {
	addr := freeAddr(t)
	first, err := startMetricsServer(context.Background(), addr, observability.NewMetricsCollector(addr))
	if err != nil {
		t.Fatalf("first start: %v", err)
	}
	defer first.Close()

	second, err := startMetricsServer(context.Background(), addr, observability.NewMetricsCollector(addr))
	if err == nil {
		second.Close()
		t.Fatal("second start on an occupied port returned no error")
	}
}

func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	return addr
}
