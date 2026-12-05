package daemon

import (
	"context"
	"net"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/factory"
	"github.com/naren-chakraview/dim/internal/tenant"
)

// A running route whose sinks change is not taken over: its sinks are bound to channels when it
// starts, so the change needs a restart. The refusal comes before anything is rebuilt.
func TestTakeoverRefusesAChangeOfSinks(t *testing.T) {
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DIM_HTTP_PORT", strconv.Itoa(probe.Addr().(*net.TCPAddr).Port))
	probe.Close()

	dir := t.TempDir()
	routePath := filepath.Join(dir, "route.yaml")
	writeRoute(t, routePath, filepath.Join(dir, "out.jsonl"), "v1")
	cfg, err := config.LoadRouteConfig(routePath)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pipe, err := factory.BuildRuntimePipeline(ctx, cfg, nil, tenant.NewManager())
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	state := &reloadState{
		cfg:     cfg,
		pipe:    pipe,
		gens:    pipe.Gens,
		exits:   make(chan exitResult, 16),
		cancels: make(map[*engine.Executor]context.CancelFunc),
	}

	spec := cfg.Routes["r1"]
	spec.Sinks = []string{"output"}
	err = state.takeOver(ctx, "r1", spec)
	if err == nil || !strings.Contains(err.Error(), "sinks changed: requires restart") {
		t.Fatalf("takeover with changed sinks: err = %v, want the restart refusal", err)
	}
}
