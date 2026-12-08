package daemon

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
)

// R16, single-daemon half: a daemon started from a route with an openlineage: block exports the route's
// delivered message to Marquez, under this instance's namespace. The daemon is started and stopped the way
// a deployment runs it, through Run and a termination signal.
func TestDaemonExportsOpenLineageToMarquez(t *testing.T) {
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := probe.Addr().(*net.TCPAddr).Port
	probe.Close()
	t.Setenv("DIM_HTTP_PORT", strconv.Itoa(port))
	t.Setenv("DIMD_INSTANCE_ID", "daemon-e2e")

	// A recording Marquez: answers every POST and keeps each event.
	var mu sync.Mutex
	var events []map[string]interface{}
	marquez := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var ev map[string]interface{}
		if json.Unmarshal(b, &ev) == nil {
			mu.Lock()
			events = append(events, ev)
			mu.Unlock()
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer marquez.Close()

	dir := t.TempDir()
	outPath := filepath.Join(dir, "out.jsonl")
	cfgPath := filepath.Join(dir, "routes.yaml")
	doc := fmt.Sprintf(`version: 1
sources:
  in:
    type: http
    auth: none
    url: http://localhost/ingest
sinks:
  output:
    type: file
    path: %s
  errors:
    type: file
    path: %s
routes:
  ingest:
    from: in
    auth: none
    sinks: [output]
    error_path:
      target: errors
    steps:
      - filter:
          expr: "true"
    openlineage:
      enabled: true
      marquez_url: %s
      flush_interval_ms: 50
      batch_size: 1
`, outPath, filepath.Join(dir, "errors.jsonl"), marquez.URL)
	if err := os.WriteFile(cfgPath, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadRouteConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}

	runErr := make(chan error, 1)
	go func() { runErr <- Run(Options{ConfigPath: cfgPath, Config: cfg}) }()

	// Post one message once the daemon answers.
	client := &http.Client{Timeout: 2 * time.Second}
	delivered := false
	for i := 0; i < 200 && !delivered; i++ {
		req, _ := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d/ingest", port),
			strings.NewReader(`{"amount": 42}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Route", "ingest")
		if resp, err := client.Do(req); err == nil {
			resp.Body.Close()
			delivered = resp.StatusCode/100 == 2
		}
		if !delivered {
			time.Sleep(20 * time.Millisecond)
		}
	}
	if !delivered {
		t.Fatal("daemon did not accept the message")
	}

	// Wait for the COMPLETE event to reach Marquez.
	var got map[string]interface{}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) && got == nil {
		mu.Lock()
		for _, ev := range events {
			if ev["eventType"] == "COMPLETE" {
				got = ev
			}
		}
		mu.Unlock()
		if got == nil {
			time.Sleep(20 * time.Millisecond)
		}
	}

	// Stop the daemon the way a deployment does, and wait for it to return.
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-runErr:
		if err != nil {
			t.Fatalf("Run returned %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("daemon did not shut down")
	}

	if got == nil {
		t.Fatalf("no COMPLETE event reached Marquez; events received: %d", len(events))
	}
	job, _ := got["job"].(map[string]interface{})
	if job["namespace"] != "daemon-e2e" || job["name"] != "ingest" {
		t.Fatalf("job = %v, want namespace daemon-e2e and name ingest", job)
	}
	outputs, _ := got["outputs"].([]interface{})
	if len(outputs) != 1 {
		t.Fatalf("outputs = %v, want the route's one sink", got["outputs"])
	}
}
