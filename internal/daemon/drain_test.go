package daemon

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
)

// The acceptance test for graceful drain: a termination signal arrives while messages are in
// flight. Every message the ingest accepted (2xx) must reach the sink exactly once: none lost,
// none doubled. Messages refused after the source closed are the client's to retry.
func TestShutdownMidProcessingLosesNoAcceptedMessage(t *testing.T) {
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := probe.Addr().(*net.TCPAddr).Port
	probe.Close()
	t.Setenv("DIM_HTTP_PORT", strconv.Itoa(port))

	// A slow sink: each delivery takes a while, so messages are queued and in flight at shutdown.
	var mu sync.Mutex
	seen := map[string]int{}
	sinkSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		time.Sleep(60 * time.Millisecond)
		mu.Lock()
		for _, id := range regexp.MustCompile(`m-?\d+`).FindAllString(string(b), -1) {
			seen[id]++
			break
		}
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer sinkSrv.Close()

	dir := t.TempDir()
	errPath := filepath.Join(dir, "errors.jsonl")
	cfgPath := filepath.Join(dir, "routes.yaml")
	doc := fmt.Sprintf(`version: 1
sources:
  in:
    type: http
    auth: none
    url: http://localhost/ingest
sinks:
  output:
    type: http
    url: %s
  errors:
    type: file
    path: %s
routes:
  drain:
    from: in
    auth: none
    error_path:
      target: errors
    steps:
      - filter:
          expr: "true"
`, sinkSrv.URL, errPath)
	if err := os.WriteFile(cfgPath, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadRouteConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}

	runErr := make(chan error, 1)
	go func() { runErr <- Run(Options{ConfigPath: cfgPath, Config: cfg}) }()

	client := &http.Client{Timeout: 2 * time.Second}
	var accepted []string
	var mtx sync.Mutex
	send := func(i int) bool {
		id := fmt.Sprintf("m%d", i)
		req, _ := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d/ingest", port), strings.NewReader(fmt.Sprintf(`{"id":"%s"}`, id)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Route", "drain")
		resp, err := client.Do(req)
		if err != nil {
			return false
		}
		resp.Body.Close()
		if resp.StatusCode/100 != 2 {
			return false
		}
		mtx.Lock()
		accepted = append(accepted, id)
		mtx.Unlock()
		return true
	}

	// Wait for the daemon to answer, then send steadily. Signal once several are accepted.
	for i := 0; ; i++ {
		if send(-1 - i) {
			break
		}
		if i > 200 {
			t.Fatal("daemon did not start")
		}
		time.Sleep(20 * time.Millisecond)
	}
	var wg sync.WaitGroup
	stop := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			send(i)
			time.Sleep(5 * time.Millisecond)
		}
	}()
	time.Sleep(400 * time.Millisecond)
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
	close(stop)
	wg.Wait()

	mu.Lock()
	defer mu.Unlock()
	mtx.Lock()
	defer mtx.Unlock()
	var lost, doubled []string
	for _, id := range accepted {
		switch seen[id] {
		case 0:
			lost = append(lost, id)
		case 1:
		default:
			doubled = append(doubled, id)
		}
	}
	if len(accepted) < 3 {
		t.Fatalf("only %d messages were accepted before shutdown; the test did not exercise in-flight work", len(accepted))
	}
	if len(lost) > 0 || len(doubled) > 0 {
		t.Fatalf("of %d accepted messages: %d lost %v, %d doubled %v", len(accepted), len(lost), lost, len(doubled), doubled)
	}
}
