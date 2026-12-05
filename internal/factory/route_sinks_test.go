package factory

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
)

// testSources defines one file source the tests route from. The tests never start sources, so nothing
// is read; it only stops the builder from adding its default http source, which binds a port.
func testSources(dir string) map[string]config.SourceSpec {
	return map[string]config.SourceSpec{"in": {Type: "file", Path: filepath.Join(dir, "in")}}
}

func mergeSinks(a, b map[string]config.SinkSpec) map[string]config.SinkSpec {
	for k, v := range b {
		a[k] = v
	}
	return a
}

// passThrough is a step that lets every message through: a route with no steps delivers nothing.
func passThrough() []config.StepSpec {
	return []config.StepSpec{{Filter: &config.FilterSpec{Expr: "true"}}}
}

// fileSinks defines a file sink for each name, writing into dir.
func fileSinks(dir string, names ...string) map[string]config.SinkSpec {
	out := make(map[string]config.SinkSpec, len(names))
	for _, n := range names {
		out[n] = config.SinkSpec{Type: "file", Path: filepath.Join(dir, n+".jsonl")}
	}
	return out
}

// deliver starts the sinks, runs the executor, and sends one message. The sinks run until the
// returned function is called, so the caller reads the files before it stops them.
func deliver(t *testing.T, ctx context.Context, exec *engine.Executor, in *engine.Channel, sinks []SinkAdapter) func() {
	t.Helper()
	for _, s := range sinks {
		if err := s.Start(ctx); err != nil {
			t.Fatal(err)
		}
	}
	go exec.Run(ctx)
	msg := engine.NewMessage(map[string]interface{}{"number": "INV-1"}, "r", "v1")
	if err := in.Send(ctx, msg); err != nil {
		t.Fatal(err)
	}
	return func() {
		for _, s := range sinks {
			s.Stop()
		}
	}
}

// errorsSink is the error sink every test route names, so a message a step rejects is kept where
// the test can read it.
func errorsSink(dir string) map[string]config.SinkSpec {
	return fileSinks(dir, "errors")
}

// waitLines waits until the file holds at least one line, and returns its lines.
func waitLines(t *testing.T, path string) []string {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		b, _ := os.ReadFile(path)
		if lines := strings.Split(strings.TrimSpace(string(b)), "\n"); len(b) > 0 {
			return lines
		}
		if time.Now().After(deadline) {
			errs, _ := os.ReadFile(filepath.Join(filepath.Dir(path), "errors.jsonl"))
			entries, _ := os.ReadDir(filepath.Dir(path))
			var names []string
			for _, e := range entries {
				names = append(names, e.Name())
			}
			t.Fatalf("%s: no message written; dir=%v errors: %s", path, names, errs)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// A route that names sinks delivers its output to each of them, and not to output.
func TestRouteWithSinksDeliversToEachNamedSink(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.RouteConfig{
		Sources: testSources(dir),
		Sinks:   mergeSinks(fileSinks(dir, "output", "a", "b"), errorsSink(dir)),
		Routes: map[string]config.RouteSpec{
			"r": {From: "in", Auth: "none", Steps: passThrough(), Sinks: []string{"a", "b"}},
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pipe, err := BuildRuntimePipeline(ctx, cfg, nil, nil)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	stop := deliver(t, ctx, pipe.Gens["r"].GetActiveGeneration().Executor, pipe.Gens["r"].GetActiveGeneration().Executor.GetInputChannel(), pipe.Sinks)
	defer stop()

	for _, name := range []string{"a", "b"} {
		lines := waitLines(t, filepath.Join(dir, name+".jsonl"))
		if len(lines) != 1 || !strings.Contains(lines[0], "INV-1") {
			t.Fatalf("sink %s: lines = %q, want the one message", name, lines)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "output.jsonl")); !os.IsNotExist(err) {
		t.Fatalf("output sink was written to by a route that names other sinks (stat err = %v)", err)
	}
}

// A route with no sinks key delivers to output, as before.
func TestRouteWithoutSinksDeliversToOutput(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.RouteConfig{
		Sources: testSources(dir),
		Sinks:   mergeSinks(fileSinks(dir, "output"), errorsSink(dir)),
		Routes: map[string]config.RouteSpec{
			"r": {From: "in", Auth: "none", Steps: passThrough(), ErrorPath: &config.ErrorPathSpec{Target: "errors"}},
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pipe, err := BuildRuntimePipeline(ctx, cfg, nil, nil)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	stop := deliver(t, ctx, pipe.Gens["r"].GetActiveGeneration().Executor, pipe.Gens["r"].GetActiveGeneration().Executor.GetInputChannel(), pipe.Sinks)
	defer stop()

	lines := waitLines(t, filepath.Join(dir, "output.jsonl"))
	if len(lines) != 1 || !strings.Contains(lines[0], "INV-1") {
		t.Fatalf("output: lines = %q, want the one message", lines)
	}
}

// The single-route builder (dimctl run, the agent) honours sinks too.
func TestSingleRouteWithSinksDeliversToEachNamedSink(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.RouteConfig{
		Sources: testSources(dir),
		Sinks:   mergeSinks(fileSinks(dir, "a", "b"), errorsSink(dir)),
		Routes: map[string]config.RouteSpec{
			"r": {From: "in", Auth: "none", Steps: passThrough(), Sinks: []string{"a", "b"}},
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	exec, in, _, _, _, sinks, err := BuildSingleRoutePipelineWithTracing(ctx, cfg, nil, nil)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	stop := deliver(t, ctx, exec, in, sinks)
	defer stop()

	for _, name := range []string{"a", "b"} {
		lines := waitLines(t, filepath.Join(dir, name+".jsonl"))
		if len(lines) != 1 || !strings.Contains(lines[0], "INV-1") {
			t.Fatalf("sink %s: lines = %q, want the one message", name, lines)
		}
	}
}

// A route added at runtime that names a sink not running is refused, and says it needs a restart.
func TestAddRouteRefusesASinkThatIsNotRunning(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.RouteConfig{
		Sources: testSources(dir),
		Sinks:   mergeSinks(fileSinks(dir, "output"), errorsSink(dir)),
		Routes: map[string]config.RouteSpec{
			"r": {From: "in", Auth: "none", Steps: passThrough(), ErrorPath: &config.ErrorPathSpec{Target: "errors"}},
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pipe, err := BuildRuntimePipeline(ctx, cfg, nil, nil)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	_, err = pipe.AddRoute(ctx, "added", config.RouteSpec{From: "in", Auth: "none", Steps: passThrough(), Sinks: []string{"ghost"}})
	if err == nil || !strings.Contains(err.Error(), `sink "ghost", which is not running`) {
		t.Fatalf("AddRoute naming a sink not running: err = %v", err)
	}
}

// A route that names sinks and keeps records keeps them: the record store is written as the message
// is delivered to a named sink, so a route with sinks keeps records as one without does.
func TestRouteWithSinksKeepsRecords(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.RouteConfig{
		Sources: testSources(dir),
		Sinks:   mergeSinks(fileSinks(dir, "a", "b"), errorsSink(dir)),
		Routes: map[string]config.RouteSpec{
			"r": {From: "in", Auth: "none", Steps: passThrough(), ErrorPath: &config.ErrorPathSpec{Target: "errors"},
				Sinks: []string{"a", "b"}, Records: &config.RecordsSpec{RetentionDays: 30}},
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var mu sync.Mutex
	var got []Record
	ctx = WithRecords(ctx, func(_ context.Context, rec Record) error {
		mu.Lock()
		defer mu.Unlock()
		got = append(got, rec)
		return nil
	})

	pipe, err := BuildRuntimePipeline(ctx, cfg, nil, nil)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	exec := pipe.Gens["r"].GetActiveGeneration().Executor
	stop := deliver(t, ctx, exec, exec.GetInputChannel(), pipe.Sinks)
	defer stop()
	waitLines(t, filepath.Join(dir, "a.jsonl"))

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
	if len(got) == 0 {
		t.Fatal("route with named sinks kept no record")
	}
	if got[0].Route != "r" {
		t.Fatalf("record route = %q, want r", got[0].Route)
	}
}
