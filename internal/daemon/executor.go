package daemon

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/naren-chakraview/dim/internal/observability"
)

func truncateVersion(version string) string {
	if len(version) > 16 {
		return version[:16]
	}
	return version
}

// startMetricsServer binds the Prometheus metrics listener and serves it in the background. The
// listener is bound before it returns, so a scraper can connect at once; a port already in use is
// returned as an error.
func startMetricsServer(ctx context.Context, addr string, mc *observability.MetricsCollector) (*http.Server, error) {
	// Its own mux: registering on the default mux panics on a second start in the same process.
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		w.Write([]byte(mc.GetMetrics()))
	})
	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("metrics listener on %s: %w", addr, err)
	}
	go func() {
		if err := server.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("[WARN] metrics server error: %v", err)
		}
	}()
	return server, nil
}

// runMultiRoute runs a multi-route configuration with coordinated lifecycle and hot reload support.
// M0.2.10: Added SIGHUP handler for hot reload with graceful in-flight message draining.
