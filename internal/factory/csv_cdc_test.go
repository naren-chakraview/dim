package factory

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/expr"
)

// runPipeline starts the pipeline's sinks, executors, sources and router, in the daemon's order, under ctx.
func runPipeline(ctx context.Context, pipe *Pipeline) {
	for _, s := range pipe.Sinks {
		go s.Start(ctx) // a channel sink's Start is its receive loop
	}
	for _, g := range pipe.Gens {
		go g.GetActiveGeneration().Executor.Run(ctx)
	}
	for _, s := range pipe.Sources {
		go s.Start(ctx)
	}
	if err := pipe.Router.Start(ctx); err != nil {
		panic(err)
	}
}

// waitCSVLines polls path until pred accepts its lines, and returns them, or fails the test.
func waitCSVLines(t *testing.T, path string, pred func([]string) bool) []string {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	var lines []string
	for time.Now().Before(deadline) {
		b, _ := os.ReadFile(path)
		lines = strings.Split(strings.TrimSpace(string(b)), "\n")
		if len(b) > 0 && pred(lines) {
			return lines
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("%s: lines = %q", path, lines)
	return nil
}

// A CSV file read by a csv source is written, row by row, to a csv sink, through a pass-through step.
func TestCSVRouteCopiesEachInputRowToTheOutputCSV(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.csv")
	out := filepath.Join(dir, "out.csv")
	if err := os.WriteFile(in, []byte("id,name\n1,Ada\n2,Grace\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.RouteConfig{
		Sources: map[string]config.SourceSpec{"in": {Type: "csv", Path: in, Extra: map[string]interface{}{"schedule": "50ms"}}},
		Sinks:   mergeSinks(map[string]config.SinkSpec{"out": {Type: "csv", Path: out}}, errorsSink(dir)),
		Routes: map[string]config.RouteSpec{
			"r": {From: "in", Auth: "none", Steps: passThrough(), ErrorPath: &config.ErrorPathSpec{Target: "errors"}, Sinks: []string{"out"}},
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pipe, err := BuildRuntimePipeline(ctx, cfg, nil, nil)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	runPipeline(ctx, pipe)

	lines := waitCSVLines(t, out, func(l []string) bool { return len(l) == 3 })
	// The route's workers run concurrently, so the order rows arrive in is not guaranteed. The
	// test checks the header and that each row is there once.
	if lines[0] != "id,name" {
		t.Fatalf("out.csv header = %q", lines[0])
	}
	rows := append([]string(nil), lines[1:]...)
	sort.Strings(rows)
	if rows[0] != "1,Ada" || rows[1] != "2,Grace" {
		t.Fatalf("out.csv rows = %q", rows)
	}
}

// A row the csv sink refuses (its fields are not the file's columns) goes to the route's error sink,
// and the file keeps only the rows that matched.
func TestCSVRowThatDoesNotMatchTheColumnsGoesToTheErrorPath(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.csv")
	out := filepath.Join(dir, "out.csv")
	if err := os.WriteFile(in, []byte("id,name\n1,Ada\n2,Grace\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// The file already has its header, so the columns do not depend on which message arrives first.
	if err := os.WriteFile(out, []byte("id,name\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	steps := []config.StepSpec{{Translate: &config.TranslateSpec{Expr: `body.name = "Grace" ? $merge([body, {"extra": "x"}]) : body`}}}
	cfg := &config.RouteConfig{
		Sources: map[string]config.SourceSpec{"in": {Type: "csv", Path: in, Extra: map[string]interface{}{"schedule": "50ms"}}},
		Sinks:   mergeSinks(map[string]config.SinkSpec{"out": {Type: "csv", Path: out}}, errorsSink(dir)),
		Routes: map[string]config.RouteSpec{
			"r": {From: "in", Auth: "none", Steps: steps, ErrorPath: &config.ErrorPathSpec{Target: "errors"}, Sinks: []string{"out"}},
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pipe, err := BuildRuntimePipeline(ctx, cfg, nil, nil)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	runPipeline(ctx, pipe)

	waitCSVLines(t, filepath.Join(dir, "errors.jsonl"), func(l []string) bool { return len(l) >= 1 && strings.Contains(l[0], "Grace") })
	lines := waitCSVLines(t, out, func(l []string) bool { return len(l) >= 2 })
	if lines[0] != "id,name" || lines[1] != "1,Ada" || len(lines) != 2 {
		t.Fatalf("out.csv = %q, want only the matching row", lines)
	}
}

// database-cdc needs a mode, and the log-based mode builds its adapter from its own options.
func TestDatabaseCDCNeedsAModeAndBuildsEachMode(t *testing.T) {
	out := engine.NewChannel("cdc-test", 1)
	ctx := context.Background()

	if _, err := buildSourceAdapter(ctx, "c", config.SourceSpec{Type: "database-cdc", Extra: map[string]interface{}{}}, out, "", nil); err == nil || !strings.Contains(err.Error(), "log-based or trigger-based") {
		t.Fatalf("no mode: err = %v, want a refusal naming the two modes", err)
	}
	if _, err := buildSourceAdapter(ctx, "c", config.SourceSpec{Type: "database-cdc", Extra: map[string]interface{}{"mode": "weekly"}}, out, "", nil); err == nil {
		t.Fatal("an unknown mode was built")
	}

	logBased := map[string]interface{}{
		"mode": "log-based", "brokers": []interface{}{"localhost:9092"}, "topic": "debezium.public.users", "consumer_group": "g",
	}
	if a, err := buildSourceAdapter(ctx, "c", config.SourceSpec{Type: "database-cdc", Extra: logBased}, out, "", nil); err != nil || a == nil {
		t.Fatalf("log-based: err = %v", err)
	}
	// The log-based source needs a topic; the factory passes the option through and the adapter refuses.
	noTopic := map[string]interface{}{"mode": "log-based", "brokers": []interface{}{"localhost:9092"}, "consumer_group": "g"}
	if _, err := buildSourceAdapter(ctx, "c", config.SourceSpec{Type: "database-cdc", Extra: noTopic}, out, "", nil); err == nil {
		t.Fatal("log-based without a topic was built")
	}

	// The trigger-based source connects to its database when it is built, so its construction is
	// covered by the adapter's own tests, not here.
}

// The four rewritten examples load, pass the loader's checks and the factory's checks.
func TestRewrittenExamplesLoadAndValidate(t *testing.T) {
	for _, f := range []string{
		"database-source-example.yaml",
		"database-sink-example.yaml",
		"database-cdc-trigger-example.yaml",
		"database-cdc-kafka-example.yaml",
	} {
		t.Run(f, func(t *testing.T) {
			cfg, err := config.LoadRouteConfig(filepath.Join("..", "..", "examples", f))
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			if err := ValidateRouteConfig(cfg); err != nil {
				t.Fatalf("factory check: %v", err)
			}
		})
	}
}

// The SCD Type 2 steps in the CDC examples, run on the event shapes the CDC adapters emit. A step's
// expression reads body.*, so the context is {body: event}.
func runExampleStep(t *testing.T, file, route string, event map[string]interface{}) map[string]interface{} {
	t.Helper()
	cfg, err := config.LoadRouteConfig(filepath.Join("..", "..", "examples", file))
	if err != nil {
		t.Fatalf("load %s: %v", file, err)
	}
	spec := cfg.Routes[route]
	if len(spec.Steps) != 1 || spec.Steps[0].Translate == nil {
		t.Fatalf("%s/%s: want one translate step", file, route)
	}
	ev, err := expr.CompileExpression(spec.Steps[0].Translate.Expr)
	if err != nil {
		t.Fatalf("compile %s/%s: %v", file, route, err)
	}
	// The adapters emit the event as JSON-typed values; round-trip so the shapes are the same.
	b, _ := json.Marshal(map[string]interface{}{"body": event})
	var in interface{}
	json.Unmarshal(b, &in)
	out, err := ev.Eval(in)
	if err != nil {
		t.Fatalf("eval %s/%s: %v", file, route, err)
	}
	row, ok := out.(map[string]interface{})
	if !ok {
		t.Fatalf("%s/%s: result is %T, want an object", file, route, out)
	}
	return row
}

func TestDebeziumExampleWritesSCD2ChangeRows(t *testing.T) {
	const route = "consume-debezium-users"
	const file = "database-cdc-kafka-example.yaml"

	// An UPDATE carries before and after; the row is current, from the change time.
	upd := runExampleStep(t, file, route, map[string]interface{}{
		"table": "users", "operation": "UPDATE", "timestamp": int64(1767528000123),
		"before": map[string]interface{}{"id": 1, "name": "Ada"},
		"after":  map[string]interface{}{"id": 1, "name": "Ada L"},
	})
	if upd["business_key"] != "1" || upd["operation"] != "UPDATE" || upd["name"] != "Ada L" ||
		upd["is_current"] != true || !isJSONNull(upd["valid_to"]) || upd["valid_from"] != "2026-01-04T12:00:00.123Z" {
		t.Fatalf("UPDATE row = %v", upd)
	}

	// A DELETE has only before; the row is closed at the delete and is not current.
	del := runExampleStep(t, file, route, map[string]interface{}{
		"table": "users", "operation": "DELETE", "timestamp": int64(1767528000999),
		"before": map[string]interface{}{"id": 2, "name": "Grace"},
	})
	if del["business_key"] != "2" || del["operation"] != "DELETE" || del["name"] != "Grace" ||
		del["is_current"] != false || del["valid_to"] != del["valid_from"] || isJSONNull(del["valid_to"]) {
		t.Fatalf("DELETE row = %v", del)
	}
}

func TestMaxwellExampleReadsSecondsNotMilliseconds(t *testing.T) {
	row := runExampleStep(t, "database-cdc-kafka-example.yaml", "consume-maxwell-cdc", map[string]interface{}{
		"table": "maxwell", "operation": "insert", "timestamp": int64(1767528000),
		"after": map[string]interface{}{"id": 9, "total": 5},
	})
	if row["business_key"] != "9" || row["operation"] != "INSERT" || row["valid_from"] != "2026-01-04T12:00:00.000Z" || row["is_current"] != true {
		t.Fatalf("maxwell INSERT row = %v", row)
	}
}

func TestTriggerExampleKeysByRecordIDAndTheChangeTime(t *testing.T) {
	row := runExampleStep(t, "database-cdc-trigger-example.yaml", "capture-user-changes-triggers", map[string]interface{}{
		"table": "users", "operation": "UPDATE", "record_id": "42", "changed_at": "2026-02-01T09:30:00Z",
		"before": map[string]interface{}{"id": 42, "email": "a@example.com"},
		"after":  map[string]interface{}{"id": 42, "email": "b@example.com"},
	})
	if row["business_key"] != "42" || row["email"] != "b@example.com" || row["valid_from"] != "2026-02-01T09:30:00Z" || row["is_current"] != true {
		t.Fatalf("trigger UPDATE row = %v", row)
	}
}

// isJSONNull reports whether v is JSON null, as the CSV sink writes it (an empty cell).
func isJSONNull(v interface{}) bool {
	b, _ := json.Marshal(v)
	return string(b) == "null"
}
