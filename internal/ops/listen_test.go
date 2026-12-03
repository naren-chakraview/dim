package ops

import (
	"net"
	"net/http"
	"testing"
)

func freePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	return addr
}

// The probe listener answers liveness, readiness and version, and nothing else. Debug routes live on
// the viewer listener and must not be reachable here.
func TestProbeListenerServesProbesOnly(t *testing.T) {
	addr := freePort(t)
	srv, err := Listen(addr, &Checker{})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	for path, want := range map[string]int{"/health": 200, "/ready": 200, "/version": 200, "/debug/routes": 404} {
		resp, err := http.Get("http://" + addr + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("GET %s = %d, want %d", path, resp.StatusCode, want)
		}
	}
}

// Listening on an occupied port is an error the caller sees, not a silent server that never answers.
func TestProbeListenerPortInUseIsReturned(t *testing.T) {
	addr := freePort(t)
	first, err := Listen(addr, &Checker{})
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	if second, err := Listen(addr, &Checker{}); err == nil {
		second.Close()
		t.Fatal("second listen on an occupied port returned no error")
	}
}
