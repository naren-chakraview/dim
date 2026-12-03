package daemon

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/naren-chakraview/dim/internal/observability"
)

func truncateVersion(version string) string {
	if len(version) > 16 {
		return version[:16]
	}
	return version
}

// startMetricsServer starts the Prometheus metrics HTTP server
func startMetricsServer(ctx context.Context, addr string, mc *observability.MetricsCollector) *http.Server {
	server := &http.Server{
		Addr: addr,
	}

	// Register metrics endpoint
	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		w.Write([]byte(mc.GetMetrics()))
	})

	// Start server in a goroutine
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("[WARN] metrics server error: %v", err)
		}
	}()

	// Give server time to start
	time.Sleep(100 * time.Millisecond)

	return server
}

// runMultiRoute runs a multi-route configuration with coordinated lifecycle and hot reload support.
// M0.2.10: Added SIGHUP handler for hot reload with graceful in-flight message draining.
