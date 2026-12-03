package ops

import (
	"fmt"
	"log"
	"net"
	"net/http"
)

// Listen binds the probe listener and serves the probe endpoints on it. The listener is bound
// before Listen returns; a port already in use is an error. This listener serves only the probes.
// Debug routes are on the debug listener, which is separate (see viewer.StartServer).
func Listen(addr string, c *Checker) (*http.Server, error) {
	mux := http.NewServeMux()
	c.Mount(mux)

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("probe listener on %s: %w", addr, err)
	}
	server := &http.Server{Handler: mux}
	go func() {
		if err := server.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("[WARN] probe listener error: %v", err)
		}
	}()
	return server, nil
}
