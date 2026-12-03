// Package ops serves the endpoints an orchestrator and an operator use to run a dim instance:
// liveness, readiness, and build version. They are unauthenticated, read-only, and never carry
// connection details or credentials.
package ops

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"runtime"
	"runtime/debug"
	"sync"
	"time"
)

// Version, Commit and BuildDate identify the build. Set them at link time:
//
//	-ldflags "-X github.com/naren-chakraview/dim/internal/ops.Version=1.2.3 -X ...Commit=abc123"
//
// Unset, the version is "dev" and the commit is taken from the Go build info when present.
var (
	Version   = "dev"
	Commit    = ""
	BuildDate = ""
)

// readyTimeout bounds each readiness check, so a hung dependency reads as not ready.
const readyTimeout = 2 * time.Second

// Checker reports the instance's state. The zero value is ready and has no database to check.
type Checker struct {
	// DB, if set, is the instance database's ping. Readiness fails when it fails.
	DB func(ctx context.Context) error

	mu       sync.Mutex
	draining bool
}

// StartDraining marks the instance as shutting down: it stops being ready, so traffic moves away
// while its accepted messages finish. It stays live.
func (c *Checker) StartDraining() {
	c.mu.Lock()
	c.draining = true
	c.mu.Unlock()
}

// Draining reports whether StartDraining has been called.
func (c *Checker) Draining() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.draining
}

// Mount registers the probe endpoints on mux.
func (c *Checker) Mount(mux *http.ServeMux) {
	mux.HandleFunc("/health", c.live)
	mux.HandleFunc("/ready", c.ready)
	mux.HandleFunc("/version", version)
}

// live answers while the process can answer at all. It does not depend on the database or on
// draining: a live instance that cannot reach its database should be left running, not restarted.
func (c *Checker) live(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "healthy"})
}

// ready answers whether the instance should receive work. It fails while draining, and when the
// instance cannot reach its own database. The response names which check failed, never the cause:
// a database error can carry the host or the credential's user.
func (c *Checker) ready(w http.ResponseWriter, r *http.Request) {
	checks := map[string]string{}
	status := http.StatusOK
	state := "ready"

	if c.Draining() {
		checks["lifecycle"] = "draining"
		status, state = http.StatusServiceUnavailable, "not ready"
	} else {
		checks["lifecycle"] = "running"
	}

	if c.DB != nil {
		ctx, cancel := context.WithTimeout(r.Context(), readyTimeout)
		err := c.DB(ctx)
		cancel()
		if err != nil {
			log.Printf("[WARN] readiness: instance database check failed: %v", err)
			checks["database"] = "unreachable"
			status, state = http.StatusServiceUnavailable, "not ready"
		} else {
			checks["database"] = "ok"
		}
	}
	writeJSON(w, status, map[string]any{"status": state, "checks": checks})
}

// version reports the build.
func version(w http.ResponseWriter, _ *http.Request) {
	commit := Commit
	if commit == "" {
		if info, ok := debug.ReadBuildInfo(); ok {
			for _, s := range info.Settings {
				if s.Key == "vcs.revision" {
					commit = s.Value
				}
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"version":    Version,
		"commit":     commit,
		"build_date": BuildDate,
		"go_version": runtime.Version(),
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
