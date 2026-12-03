package daemon

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/management"
	"github.com/naren-chakraview/dim/internal/pgstore"
)

const runtimeToken = "runtime-test-credential"

// runtimeConfigYAML is the file the daemon starts from: one file route, plus the source and sinks
// every route in this test is wired to. Routes created through the API reuse them.
const runtimeConfigYAML = `version: 1
sources:
  in:
    type: http
    auth: none
    url: http://localhost/ingest
sinks:
  output:
    type: file
    path: %[1]s
  errors:
    type: file
    path: %[2]s
routes:
  rt-file:
    from: in
    auth: none
    error_path:
      target: errors
    steps:
      - translate:
          expr: "{\"stage\": \"file\"}"
`

// runtimeRouteDoc is a route document as the API receives it. It defines one route and the sinks it
// uses, and the stage it writes is the only thing that differs between versions.
func runtimeRouteDoc(name, stage, outPath, errPath string) string {
	return fmt.Sprintf(`version: 1
sources:
  in:
    type: http
    auth: none
    url: http://localhost/ingest
sinks:
  output:
    type: file
    path: %[2]s
  errors:
    type: file
    path: %[3]s
routes:
  %[1]s:
    from: in
    auth: none
    error_path:
      target: errors
    steps:
      - translate:
          expr: "{\"stage\": \"%[4]s\"}"
`, name, outPath, errPath, stage)
}

// The acceptance test for M8.3. A route created through the management API is processed by the
// running daemon, with no SIGHUP and no restart. A change and a disable made the same way take
// effect the same way.
func TestRouteCreatedThroughAPIIsProcessedWithoutRestart(t *testing.T) {
	dsn := os.Getenv("DIM_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("DIM_TEST_DATABASE_URL not set: runtime route test skipped")
	}
	ctx := context.Background()
	st, err := pgstore.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	names := []string{"rt-file", "rt-api"}
	clean := func() {
		for _, n := range names {
			db.Exec(`DELETE FROM route_status WHERE route_name = $1`, n)
			db.Exec(`DELETE FROM routes WHERE name = $1`, n)
		}
	}
	clean()
	t.Cleanup(clean)

	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := probe.Addr().(*net.TCPAddr).Port
	probe.Close()
	t.Setenv("DIM_HTTP_PORT", strconv.Itoa(port))
	t.Setenv(RoutePollIntervalEnv, "100ms")

	dir := t.TempDir()
	outPath := filepath.Join(dir, "out.jsonl")
	errPath := filepath.Join(dir, "errors.jsonl")
	cfgPath := filepath.Join(dir, "routes.yaml")
	if err := os.WriteFile(cfgPath, []byte(fmt.Sprintf(runtimeConfigYAML, outPath, errPath)), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadRouteConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}

	runErr := make(chan error, 1)
	go func() {
		runErr <- Run(Options{ConfigPath: cfgPath, Config: cfg, Store: st})
	}()
	// Once the file route answers, the daemon is up.
	waitFor(t, 10*time.Second, "file route to process a message", func() bool {
		post(port, "rt-file", `{"sku":"boot"}`)
		return countContaining(outPath, `"stage":"file"`) > 0
	})

	api := httptest.NewServer(management.Handler(management.NewService(st), func(context.Context) (string, error) {
		return runtimeToken, nil
	}))
	defer api.Close()
	authed := func(method, path, body string) {
		t.Helper()
		req, _ := http.NewRequest(method, api.URL+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+runtimeToken)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s %s: status %d", method, path, resp.StatusCode)
		}
	}

	// Created through the API: it must be processed without a restart.
	authed("PUT", "/v1/routes/rt-api", runtimeRouteDoc("rt-api", "api-v1", outPath, errPath))
	waitFor(t, 10*time.Second, "API-created route to process a message", func() bool {
		post(port, "rt-api", `{"sku":"new"}`)
		return countContaining(outPath, `"stage":"api-v1"`) > 0
	})

	// Changed through the API: the new version must be the one that processes.
	authed("PUT", "/v1/routes/rt-api", runtimeRouteDoc("rt-api", "api-v2", outPath, errPath))
	waitFor(t, 10*time.Second, "changed route to process with its new version", func() bool {
		post(port, "rt-api", `{"sku":"changed"}`)
		return countContaining(outPath, `"stage":"api-v2"`) > 0
	})

	// Disabled through the API: it stops receiving. Give the poll time to act, then check that a
	// message to it produces no output.
	authed("POST", "/v1/routes/rt-api/disable", "")
	time.Sleep(500 * time.Millisecond)
	before := countContaining(outPath, `"stage":"api-v2"`)
	post(port, "rt-api", `{"sku":"after-disable"}`)
	time.Sleep(1 * time.Second)
	if after := countContaining(outPath, `"stage":"api-v2"`); after != before {
		t.Fatalf("disabled route still processed: %d → %d output lines", before, after)
	}

	select {
	case err := <-runErr:
		t.Fatalf("daemon stopped on its own: %v", err)
	default:
	}
	// Shut down the way an operator does: a termination signal to the process.
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-runErr:
		if err != nil {
			t.Fatalf("Run returned %v after shutdown", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("daemon did not shut down")
	}
}

func post(port int, route, body string) {
	req, _ := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d/ingest", port), strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Route", route)
	if resp, err := http.DefaultClient.Do(req); err == nil {
		resp.Body.Close()
	}
}

func countContaining(path, sub string) int {
	b, _ := os.ReadFile(path)
	return strings.Count(string(b), sub)
}

func waitFor(t *testing.T, d time.Duration, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(d)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(100 * time.Millisecond)
	}
}
