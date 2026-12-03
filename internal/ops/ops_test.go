package ops

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/pgstore"
)

func get(t *testing.T, c *Checker, path string) (int, map[string]any) {
	t.Helper()
	mux := http.NewServeMux()
	c.Mount(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	resp, err := http.Get(srv.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&body)
	return resp.StatusCode, body
}

func ok(context.Context) error { return nil }

// Readiness follows the instance: it passes when the instance is running and its database answers.
func TestReadyWhenRunningAndDatabaseAnswers(t *testing.T) {
	c := &Checker{DB: ok}
	if code, body := get(t, c, "/ready"); code != http.StatusOK || body["status"] != "ready" {
		t.Fatalf("ready = %d %v, want 200 ready", code, body)
	}
}

// An instance that cannot reach its own database is not ready, and the response says which check
// failed without saying why: the cause can carry a host or a user name.
func TestReadyFailsWhenDatabaseUnreachableAndHidesTheCause(t *testing.T) {
	c := &Checker{DB: func(context.Context) error {
		return errors.New("dial tcp db-prod-3.internal:5432: connect: connection refused (user dim_app)")
	}}
	code, body := get(t, c, "/ready")
	if code != http.StatusServiceUnavailable {
		t.Fatalf("ready = %d, want 503", code)
	}
	checks, _ := body["checks"].(map[string]any)
	if checks["database"] != "unreachable" {
		t.Fatalf("checks = %v, want database unreachable", checks)
	}
	raw, _ := json.Marshal(body)
	if strings.Contains(string(raw), "db-prod") || strings.Contains(string(raw), "dim_app") {
		t.Fatalf("readiness response leaked the cause: %s", raw)
	}
}

// A database that hangs is a failed check, reported promptly, not a hung request.
func TestReadyBoundsAHungDatabaseCheck(t *testing.T) {
	c := &Checker{DB: func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}}
	start := time.Now()
	code, _ := get(t, c, "/ready")
	if code != http.StatusServiceUnavailable {
		t.Fatalf("ready = %d, want 503", code)
	}
	if d := time.Since(start); d > readyTimeout+time.Second {
		t.Fatalf("readiness took %s; the check must be bounded by %s", d, readyTimeout)
	}
}

// Draining takes the instance out of rotation, but it is still alive: an orchestrator that restarts
// a draining instance would cut off the messages it is finishing.
func TestDrainingIsNotReadyButStaysLive(t *testing.T) {
	c := &Checker{DB: ok}
	c.StartDraining()
	if code, body := get(t, c, "/ready"); code != http.StatusServiceUnavailable || body["status"] != "not ready" {
		t.Fatalf("ready while draining = %d %v, want 503", code, body)
	}
	if code, body := get(t, c, "/health"); code != http.StatusOK || body["status"] != "healthy" {
		t.Fatalf("live while draining = %d %v, want 200", code, body)
	}
}

// Liveness does not depend on the database: a live process that cannot reach it should not be
// restarted by its orchestrator.
func TestLivenessIgnoresTheDatabase(t *testing.T) {
	c := &Checker{DB: func(context.Context) error { return errors.New("down") }}
	if code, _ := get(t, c, "/health"); code != http.StatusOK {
		t.Fatalf("live with database down = %d, want 200", code)
	}
}

func TestVersionReportsTheBuild(t *testing.T) {
	Version, Commit = "1.2.3", "abc1234"
	defer func() { Version, Commit = "dev", "" }()
	_, body := get(t, &Checker{}, "/version")
	if body["version"] != "1.2.3" || body["commit"] != "abc1234" || body["go_version"] == "" {
		t.Fatalf("version = %v", body)
	}
}

// The real database check: a live instance database answers readiness, and a closed one does not.
func TestReadyFollowsTheRealInstanceDatabase(t *testing.T) {
	dsn := os.Getenv("DIM_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("DIM_TEST_DATABASE_URL not set: live readiness test skipped")
	}
	st, err := pgstore.Open(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	c := &Checker{DB: st.Ping}
	if code, body := get(t, c, "/ready"); code != http.StatusOK {
		t.Fatalf("ready with a live database = %d %v", code, body)
	}
	st.Close()
	if code, body := get(t, c, "/ready"); code != http.StatusServiceUnavailable {
		t.Fatalf("ready with the database closed = %d %v, want 503", code, body)
	}
}
