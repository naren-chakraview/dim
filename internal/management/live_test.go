package management

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/pgstore"
)

// liveService opens the instance database named by DIM_TEST_DATABASE_URL, or skips. Names used
// by these tests carry a "mg-" prefix and are removed afterwards.
func liveService(t *testing.T) (*Service, *pgstore.Store) {
	t.Helper()
	dsn := os.Getenv("DIM_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("DIM_TEST_DATABASE_URL not set: live management tests skipped")
	}
	st, err := pgstore.Open(context.Background(), dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	return NewService(st), st
}

// cleanupDB is a second connection to the same database, used only to remove this test's rows.
func cleanupDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("postgres", os.Getenv("DIM_TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// The API writes route versions through the same recording a file load uses: a route is a new
// version only when its definition changes, and disable/re-enable keeps its history.
func TestRouteWritesAreVersionedAndDisableIsKept(t *testing.T) {
	svc, st := liveService(t)
	ctx := context.Background()
	const name = "mg-stock-update"
	t.Cleanup(func() { cleanupRoute(t, st, name) })

	r1, _, err := svc.PutRoute(ctx, name, []byte(replace(validRoute, "stock-update", name)))
	if err != nil || r1.Version != 1 || r1.State != "active" {
		t.Fatalf("first put = %+v, %v; want v1 active", r1, err)
	}
	r1again, _, err := svc.PutRoute(ctx, name, []byte(replace(validRoute, "stock-update", name)))
	if err != nil || r1again.Version != 1 {
		t.Fatalf("unchanged put = %+v, %v; want still v1", r1again, err)
	}
	r2, _, err := svc.PutRoute(ctx, name, []byte(replace(replace(validRoute, "stock-update", name), "body.quantity_change != 0", "body.quantity_change > 0")))
	if err != nil || r2.Version != 2 {
		t.Fatalf("changed put = %+v, %v; want v2", r2, err)
	}
	if err := svc.DisableRoute(ctx, name); err != nil {
		t.Fatal(err)
	}
	if rec, _ := st.GetRoute(ctx, name); rec.State != "disabled" || rec.Version != 2 {
		t.Fatalf("after disable = %+v; want v2 disabled", rec)
	}
	r3, _, err := svc.PutRoute(ctx, name, []byte(replace(replace(validRoute, "stock-update", name), "body.quantity_change != 0", "body.quantity_change > 0")))
	if err != nil || r3.State != "active" || r3.Version != 2 {
		t.Fatalf("re-put after disable = %+v, %v; want v2 active", r3, err)
	}
}

// A refused route is not written: the store keeps the last good version.
func TestRefusedRouteLeavesTheStoredVersionAlone(t *testing.T) {
	svc, st := liveService(t)
	ctx := context.Background()
	const name = "mg-refused"
	t.Cleanup(func() { cleanupRoute(t, st, name) })

	good := replace(validRoute, "stock-update", name)
	if _, _, err := svc.PutRoute(ctx, name, []byte(good)); err != nil {
		t.Fatal(err)
	}
	bad := replace(good, "from: events", "from: nowhere")
	if _, _, err := svc.PutRoute(ctx, name, []byte(bad)); !IsValidation(err) {
		t.Fatalf("refused put err = %v, want a validation refusal", err)
	}
	if rec, _ := st.GetRoute(ctx, name); rec.Version != 1 {
		t.Fatalf("after refusal version = %d, want 1", rec.Version)
	}
}

// A connection is stored with its settings and can be disabled without being deleted. A literal
// credential is refused before anything is written.
func TestConnectionWritesAndDisable(t *testing.T) {
	svc, st := liveService(t)
	ctx := context.Background()
	const name = "mg-xero"
	t.Cleanup(func() { cleanupConnection(t, st, name) })

	if err := svc.PutConnection(ctx, name, "rest", json.RawMessage(`{"url":"https://api.xero.com","api_key":"${SECRET:xero-key}"}`)); err != nil {
		t.Fatal(err)
	}
	c, err := st.GetConnection(ctx, name)
	if err != nil || c.Kind != "rest" || c.Disabled {
		t.Fatalf("stored = %+v, %v", c, err)
	}
	if err := svc.PutConnection(ctx, name, "rest", json.RawMessage(`{"api_key":"sk_live_plain"}`)); !IsValidation(err) {
		t.Fatalf("literal credential err = %v, want a refusal", err)
	}
	if c, _ := st.GetConnection(ctx, name); !strings.Contains(string(c.Settings), "${SECRET:xero-key}") {
		t.Fatalf("a refused write changed the stored settings: %s", c.Settings)
	}
	if err := svc.DisableConnection(ctx, name); err != nil {
		t.Fatal(err)
	}
	if c, _ := st.GetConnection(ctx, name); !c.Disabled {
		t.Fatal("connection not disabled")
	}
	if err := svc.DisableConnection(ctx, "mg-absent"); !errors.Is(err, pgstore.ErrNotFound) {
		t.Fatalf("disable absent = %v, want not found", err)
	}
}

func cleanupRoute(t *testing.T, st *pgstore.Store, name string) {
	t.Helper()
	cleanup(t, st, name, `DELETE FROM route_status WHERE route_name = $1`, `DELETE FROM routes WHERE name = $1`)
}

func cleanupConnection(t *testing.T, st *pgstore.Store, name string) {
	t.Helper()
	cleanup(t, st, name, `DELETE FROM connections WHERE name = $1`)
}

func cleanup(t *testing.T, _ *pgstore.Store, name string, stmts ...string) {
	t.Helper()
	db := cleanupDB(t)
	for _, q := range stmts {
		if _, err := db.Exec(q, name); err != nil {
			t.Fatalf("cleanup %s: %v", name, err)
		}
	}
}

// Over HTTP, with the credential, a write reaches the instance database; without it, nothing is
// written.
func TestAuthenticatedRESTWriteReachesThePostgres(t *testing.T) {
	svc, st := liveService(t)
	ctx := context.Background()
	const name = "mg-http-route"
	t.Cleanup(func() { cleanupRoute(t, st, name) })

	srv := httptest.NewServer(Handler(svc, static(testToken, nil)))
	defer srv.Close()
	doc := replace(validRoute, "stock-update", name)

	if code, _ := do(t, srv, "PUT", "/v1/routes/"+name, "Bearer wrong", doc); code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated write status %d", code)
	}
	if _, err := st.GetRoute(ctx, name); !errors.Is(err, pgstore.ErrNotFound) {
		t.Fatalf("an unauthenticated write reached the database: %v", err)
	}

	code, body := do(t, srv, "PUT", "/v1/routes/"+name, "Bearer "+testToken, doc)
	if code != http.StatusOK || !strings.Contains(body, `"version":1`) {
		t.Fatalf("authenticated write status %d: %s", code, body)
	}
	if rec, err := st.GetRoute(ctx, name); err != nil || rec.Version != 1 || rec.State != "active" {
		t.Fatalf("stored = %+v, %v; want v1 active", rec, err)
	}
	if code, _ := do(t, srv, "POST", "/v1/routes/"+name+"/disable", "Bearer "+testToken, ""); code != http.StatusOK {
		t.Fatalf("disable status %d", code)
	}
	if rec, _ := st.GetRoute(ctx, name); rec.State != "disabled" {
		t.Fatalf("after HTTP disable state = %s", rec.State)
	}
}
