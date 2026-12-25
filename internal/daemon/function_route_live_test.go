package daemon

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	_ "github.com/lib/pq"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/functions"
	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/naren-chakraview/dim/internal/registry"
	"github.com/naren-chakraview/dim/schemas"
)

const fnRoute = "fnroute"
const fnName = "fnroute-total"

// fnRouteYAML is a route that runs the pinned function and then a translate step, so the sink shows
// what the function's output carried into the next step. Records are kept so the test can read the
// hash each message ran under.
const fnRouteYAML = `version: 1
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
  fnroute:
    from: in
    auth: none
    error_path:
      target: errors
    records:
      retention_days: 1
    steps:
      - function:
          name: fnroute-total
      - translate:
          expr: "{\"number\": body.number, \"via\": \"function\"}"
`

func fnInvoiceJSON(number string) string {
	b, _ := json.Marshal(map[string]interface{}{
		"source":            map[string]interface{}{"system": "erp", "id": "inv-" + number},
		"number":            number,
		"status":            "open",
		"issue_date":        "2026-12-01",
		"currency":          "GBP",
		"customer":          map[string]interface{}{"system": "erp", "id": "c-1", "name": "Acme"},
		"lines":             []interface{}{map[string]interface{}{"description": "work", "quantity": 1, "unit_amount_minor": 1000, "amount_minor": 1000}},
		"subtotal_minor":    1000,
		"tax_minor":         200,
		"total_minor":       1200,
		"amount_paid_minor": 0,
		"amount_due_minor":  1200,
	})
	return string(b)
}

// The end-to-end check for a function route in the running daemon:
//   - a message goes through the function step and the next step to the output sink, and its record
//     names the module that ran;
//   - a pin moved while a slow message is in flight: that message finishes on the old module, no
//     message is lost or duplicated, and a message after the rebuild runs the new module.
//
// isolatedDSN gives this test its own schema on the test server. The daemon loads every route in the
// database it is pointed at, so routes other packages write to the shared database would reach this
// daemon, and this test's daemon would see them.
func isolatedDSN(t *testing.T, base string) string {
	t.Helper()
	admin, err := sql.Open("postgres", base)
	if err != nil {
		t.Fatalf("open admin: %v", err)
	}
	t.Cleanup(func() { admin.Close() })
	schema := fmt.Sprintf("fnroute_%d", time.Now().UnixNano())
	if _, err := admin.Exec(`CREATE SCHEMA ` + schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() { _, _ = admin.Exec(`DROP SCHEMA ` + schema + ` CASCADE`) })
	u, err := url.Parse(base)
	if err != nil {
		t.Fatalf("parse DIM_TEST_DATABASE_URL: %v", err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	return u.String()
}

func TestFunctionRouteRunsThroughTheDaemonAndFollowsAPinChange(t *testing.T) {
	base := os.Getenv("DIM_TEST_DATABASE_URL")
	if base == "" {
		t.Skip("DIM_TEST_DATABASE_URL not set: function route test skipped")
	}
	dsn := isolatedDSN(t, base)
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
	clean := func() {
		db.Exec(`DELETE FROM records WHERE route = $1`, fnRoute)
		db.Exec(`DELETE FROM function_pins WHERE name LIKE 'fnroute-%'`)
		db.Exec(`DELETE FROM function_versions WHERE name LIKE 'fnroute-%'`)
		db.Exec(`DELETE FROM functions WHERE name LIKE 'fnroute-%'`)
		db.Exec(`DELETE FROM function_modules WHERE hash NOT IN (SELECT module_hash FROM function_versions)`)
	}
	clean()
	t.Cleanup(clean)

	// Two signed versions: the slow one is pinned first; the fast one is the upgrade target.
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	trust, err := functions.ParseTrust("ed25519:" + base64.StdEncoding.EncodeToString(priv.Public().(ed25519.PublicKey)))
	if err != nil {
		t.Fatal(err)
	}
	install := func(manifest string, module []byte) string {
		t.Helper()
		b, err := functions.Sign(priv, []byte(manifest), module, schemas.CanonicalIDs())
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(b)
		a, err := registry.Install(ctx, st, raw, trust)
		if err != nil {
			t.Fatalf("install: %v", err)
		}
		return a.ModuleHash
	}
	const manifest = `{"name":"fnroute-total","version":"1.0.0","description":"Echo the invoice",` +
		`"input":"invoice.v1","output":"invoice.v1","side_effects":"pure","risk_class":"low","scope":"shared",` +
		`"origin":{"kind":"author"}}`
	slow, err := os.ReadFile("testdata/slow_echo.wasm")
	if err != nil {
		t.Fatal(err)
	}
	fast, err := os.ReadFile("testdata/echo_variant.wasm") // echo, with a different heap start
	if err != nil {
		t.Fatal(err)
	}
	v1 := install(manifest, slow)
	v2 := install(strings.Replace(manifest, `"1.0.0"`, `"1.0.1"`, 1), fast)
	if _, err := st.ResolvePin(ctx, fnRoute, fnName); err == nil {
		t.Fatal("the route pins a function before the test pins it")
	}
	if err := st.PinFunction(ctx, fnRoute, fnName, v1); err != nil {
		t.Fatalf("pin v1: %v", err)
	}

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
	if err := os.WriteFile(cfgPath, []byte(fmt.Sprintf(fnRouteYAML, outPath, errPath)), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadRouteConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}

	runErr := make(chan error, 1)
	go func() { runErr <- Run(Options{ConfigPath: cfgPath, Config: cfg, Store: st}) }()

	// The number of times a message's number appears in the output.
	delivered := func(number string) int {
		return countContaining(outPath, `"number":"`+number+`"`)
	}
	// The hash each record for a message number names, per number.
	recordHash := func(number string) string {
		var h sql.NullString
		db.QueryRow(`SELECT function_hash FROM records WHERE route = $1 AND body->>'number' = $2`, fnRoute, number).Scan(&h)
		return h.String
	}
	recorded := func(number string) bool {
		var n int
		db.QueryRow(`SELECT count(*) FROM records WHERE route = $1 AND body->>'number' = $2`, fnRoute, number).Scan(&n)
		return n > 0
	}

	// Phase A: the slow v1 module, before any change. The daemon may still be starting, so retry.
	_ = recorded
	// The daemon may still be starting. Warm-up messages, each with its own number and not counted
	// below, find out when the route accepts work; A1 is then posted exactly once.
	warm := 0
	waitFor(t, 30*time.Second, "function route to accept work", func() bool {
		warm++
		// DIAG (temporary): what the warm-up POSTs get back, and whether the port accepts connections.
		if warm <= 3 {
			req, _ := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d/ingest", port), strings.NewReader(fnInvoiceJSON(fmt.Sprintf("W%d", warm))))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Route", fnRoute)
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Logf("DIAG warm %d: post error: %v", warm, err)
			} else {
				t.Logf("DIAG warm %d: post status %s", warm, resp.Status)
				resp.Body.Close()
			}
		} else {
			post(port, fnRoute, fnInvoiceJSON(fmt.Sprintf("W%d", warm)))
		}
		if warm == 10 || warm == 100 {
			c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), time.Second)
			t.Logf("DIAG warm %d: dial port %d: err=%v", warm, port, err)
			if c != nil {
				c.Close()
			}
			t.Logf("DIAG warm %d: outputs containing W: %d, file size %d", warm, countContaining(outPath, `"number":"W`), fileSize(outPath))
		}
		time.Sleep(100 * time.Millisecond)
		return countContaining(outPath, `"number":"W`) > 0
	})
	post(port, fnRoute, fnInvoiceJSON("A1"))
	waitFor(t, 30*time.Second, "A1 to be delivered", func() bool { return delivered("A1") > 0 })
	waitFor(t, 10*time.Second, "A1's record", func() bool { return recorded("A1") })
	if got := recordHash("A1"); got != v1 {
		t.Fatalf("A1 ran under %q, want v1 %q", got, v1)
	}
	if delivered("A1") != 1 {
		t.Fatalf("A1 delivered %d times, want 1", delivered("A1"))
	}
	if n := countContaining(outPath, `"via":"function"`); n == 0 {
		t.Fatal("the translate step after the function did not run on its output")
	}

	// Phase B: messages in flight on v1 when the pin moves. The burst is accepted before the upgrade.
	burst := []string{"B1", "B2", "B3"}
	for _, n := range burst {
		post(port, fnRoute, fnInvoiceJSON(n))
	}
	if _, err := st.UpgradePin(ctx, fnRoute, fnName, v2); err != nil {
		t.Fatalf("upgrade pin: %v", err)
	}

	// Phase C: post until a message runs on v2. That proves the rebuilt route took over.
	var probeN int
	waitFor(t, 30*time.Second, "the rebuilt route to run v2", func() bool {
		probeN++
		n := fmt.Sprintf("C%d", probeN)
		post(port, fnRoute, fnInvoiceJSON(n))
		time.Sleep(150 * time.Millisecond)
		return recordHash(n) == v2
	})

	// Phase D: a message after the rebuild runs the new module.
	post(port, fnRoute, fnInvoiceJSON("D1"))
	waitFor(t, 30*time.Second, "D1 to be delivered", func() bool { return delivered("D1") > 0 })
	waitFor(t, 10*time.Second, "D1's record", func() bool { return recorded("D1") })
	if got := recordHash("D1"); got != v2 {
		t.Fatalf("D1 ran under %q, want v2 %q", got, v2)
	}

	// Every message reaches the sink exactly once, and each one names a module that ran.
	all := append([]string{"A1"}, burst...)
	for i := 1; i <= probeN; i++ {
		all = append(all, fmt.Sprintf("C%d", i))
	}
	all = append(all, "D1")
	waitFor(t, 60*time.Second, "every message to reach the sink", func() bool {
		for _, n := range all {
			if delivered(n) != 1 {
				return false
			}
		}
		return true
	})
	onOld := 0
	for _, n := range burst {
		switch recordHash(n) {
		case v1:
			onOld++
		case v2:
		default:
			t.Fatalf("%s has no recorded module that is v1 or v2: %q", n, recordHash(n))
		}
	}
	if onOld == 0 {
		t.Fatal("no in-flight message finished on v1: the old module did not run to completion after the pin moved")
	}
	if got := countContaining(errPath, `"number"`); got != 0 {
		t.Fatalf("%d messages went to the error path", got)
	}

	select {
	case err := <-runErr:
		t.Fatalf("daemon stopped on its own: %v", err)
	default:
	}
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-runErr:
		if err != nil {
			t.Fatalf("Run returned %v after shutdown", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("daemon did not shut down")
	}
	_ = pgstore.ErrNotPinned
}

// fileSize is temporary diagnostics.
func fileSize(path string) int64 {
	st, err := os.Stat(path)
	if err != nil {
		return -1
	}
	return st.Size()
}
