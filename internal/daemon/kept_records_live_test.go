package daemon

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/functions"
	"github.com/naren-chakraview/dim/internal/lineage"
	"github.com/naren-chakraview/dim/internal/management"
	"github.com/naren-chakraview/dim/internal/secrets"
	"github.com/naren-chakraview/dim/schemas"
)

// These tests run the daemon as dimd does, with its management API, instance database and lineage store,
// and reach it only over the network.

type doc = map[string]any

const keptToken = "kept-records-credential"

type instance struct {
	t                      *testing.T
	dir, cfgPath           string
	api                    string
	port                   int
	db                     *sql.DB
	done                   chan error
	running                bool
	out, errs, lineagePath string
}

// freePorts gives n different free ports. They are below the ports that the system hands out by itself: with
// few of those, one asked for and released is soon given to something else, such as the next caller.
func freePorts(t *testing.T, n int) []int {
	t.Helper()
	var ports []int
	for try := 0; len(ports) < n; try++ {
		if try == 1000 {
			t.Fatal("no free ports")
		}
		l, err := net.Listen("tcp", fmt.Sprintf(":%d", 20000+rand.IntN(12000)))
		if err != nil {
			continue
		}
		defer l.Close() // all are held until the last is found, so that they differ
		ports = append(ports, l.Addr().(*net.TCPAddr).Port)
	}
	return ports
}

// newInstance sets up an instance with a database schema of its own. poll is how often the daemon looks for
// changed routes.
func newInstance(t *testing.T, poll string) *instance {
	t.Helper()
	base := os.Getenv("DIM_TEST_DATABASE_URL")
	if base == "" {
		t.Skip("DIM_TEST_DATABASE_URL not set: kept records test skipped")
	}
	dsn := isolatedDSN(t, base)
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	vault := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"data":{"data":{"value":"`+keptToken+`"}}}`)
	}))
	t.Cleanup(vault.Close)
	dir, ports := t.TempDir(), freePorts(t, 4)
	addr := func(i int) string { return fmt.Sprintf("127.0.0.1:%d", ports[i]) }
	in := &instance{t: t, dir: dir, cfgPath: filepath.Join(dir, "routes.yaml"), port: ports[0], db: db,
		out: filepath.Join(dir, "out.jsonl"), errs: filepath.Join(dir, "errors.jsonl"), lineagePath: filepath.Join(dir, "lineage.db")}
	api := addr(1)
	in.api = "http://" + api
	for name, value := range map[string]string{
		DatabaseURLEnv: dsn, functions.TrustEnv: "none", RoutePollIntervalEnv: poll,
		"DIM_HTTP_PORT": strconv.Itoa(in.port), OpsAddrEnv: addr(2), ViewerAddrEnv: addr(3),
		secrets.EnvProvider: "vault", secrets.EnvVaultAddr: vault.URL, secrets.EnvVaultToken: "vault-token",
		ManagementAddrEnv: api, ManagementTokenSecretEnv: "mgmt-token", ManagementDomainEnv: "acme",
		ManagementRolesEnv: management.RecordsReadRole,
		LineagePathEnv:     in.lineagePath, LineageDomainEnv: "acme", LineageKeySecretEnv: "lineage-key",
		LineageRetentionPoliciesEnv: "pci=365,short=7",
	} {
		t.Setenv(name, value)
	}
	t.Cleanup(func() {
		if in.running {
			in.stop()
		}
	})
	return in
}

// billRoute is a route that keeps bills the way it must. change edits it first.
func billRoute(t *testing.T, change func(r doc)) doc {
	t.Helper()
	raw, _ := schemas.CanonicalSchema("bill.v1")
	var schema doc
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	r := doc{"from": "in", "auth": "none", "error_path": doc{"target": "errors"}, "records": doc{"retention_days": 30},
		"contracts": []doc{{"id": "bill.v1", "version": "1.0.0", "strict": true, "schema": schema}},
		"steps":     []doc{{"contract": doc{"id": "bill.v1"}}}}
	if change != nil {
		change(r)
	}
	return r
}

func (in *instance) document(routes doc) []byte {
	in.t.Helper()
	http := doc{"type": "http", "auth": "none", "url": "http://localhost/ingest"}
	sources := doc{"in": http}
	sinks := doc{"output": doc{"type": "file", "path": in.out}, "errors": doc{"type": "file", "path": in.errs}}
	// A document may name what this instance does not run, and then defines it for itself.
	for _, r := range routes {
		if from, _ := r.(doc)["from"].(string); from != "in" {
			sources[from] = doc{"type": "csv", "path": filepath.Join(in.dir, from)}
		}
	}
	if text := fmt.Sprint(routes); strings.Contains(text, "archive") {
		sinks["archive"] = doc{"type": "file", "path": in.out + ".archive"}
	}
	b, err := yaml.Marshal(doc{"version": 1,
		"sources": sources,
		"sinks":   sinks,
		"routes":  routes})
	if err != nil {
		in.t.Fatal(err)
	}
	return b
}

func (in *instance) writeFile(routes doc) {
	in.t.Helper()
	if err := os.WriteFile(in.cfgPath, in.document(routes), 0o600); err != nil {
		in.t.Fatal(err)
	}
}

func (in *instance) start() {
	in.t.Helper()
	cfg, err := config.LoadRouteConfig(in.cfgPath)
	if err != nil {
		in.t.Fatal(err)
	}
	in.done = make(chan error, 1)
	done := in.done
	in.running = true
	go func() { done <- Serve(in.cfgPath, cfg) }()
	waitFor(in.t, 20*time.Second, "the sources to listen", func() bool {
		select {
		case err := <-done:
			in.running = false
			in.t.Fatalf("the daemon did not start: %v", err)
		default:
		}
		c, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", in.port))
		if err == nil {
			c.Close()
		}
		return err == nil
	})
}

func (in *instance) stop() {
	in.t.Helper()
	in.running = false
	// The daemon may not be listening for signals yet: a test that fails early stops it early. Without this,
	// the signal would end the whole test program, and the failure would not be shown.
	caught := make(chan os.Signal, 1)
	signal.Notify(caught, syscall.SIGTERM)
	defer signal.Stop(caught)
	deadline := time.After(30 * time.Second)
	for {
		if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
			in.t.Fatal(err)
		}
		select {
		case err := <-in.done:
			if err != nil {
				in.t.Fatalf("the daemon returned %v", err)
			}
			return
		case <-time.After(time.Second): // send it again
		case <-deadline:
			in.t.Fatal("the daemon did not stop")
		}
	}
}

func (in *instance) request(method, path string, body []byte) (int, []byte) {
	in.t.Helper()
	req, _ := http.NewRequest(method, in.api+path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+keptToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		in.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

func (in *instance) putRoute(name string, route doc) {
	in.t.Helper()
	if code, b := in.request("PUT", "/v1/routes/"+name, in.document(doc{name: route})); code != 200 {
		in.t.Fatalf("PUT %s: %d %s", name, code, b)
	}
}

// send gives one body to a route and returns the ID its record will have.
func (in *instance) send(route string, body any) string {
	in.t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d/ingest", in.port), bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Route", route)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		in.t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct {
		ID string `json:"correlation_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || resp.StatusCode != http.StatusAccepted {
		in.t.Fatalf("send to %s: %d, %v", route, resp.StatusCode, err)
	}
	return out.ID
}

func (in *instance) keptCount(id string) (n int) {
	in.t.Helper()
	if err := in.db.QueryRow(`SELECT count(*) FROM records WHERE record_id = $1`, id).Scan(&n); err != nil {
		in.t.Fatal(err)
	}
	return n
}

// totals asks for what is owed, over each transport.
func (in *instance) totals() map[string]string {
	in.t.Helper()
	const request = `{"record":"bill.v1","where":[{"field":"status","in":["open","partially_paid"]},{"field":"currency","equals":"USD"},{"field":"type","equals":"invoice"}],"measures":[{"sum":"amount_due_minor"},{"count":"*"}]}`
	_, rest := in.request("POST", "/v1/records/aggregate", []byte(request))
	_, mcp := in.request("POST", "/mcp", []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"aggregate_records","arguments":`+request+`}}`))
	_, a2a := in.request("POST", "/a2a", []byte(`{"jsonrpc":"2.0","id":1,"method":"SendMessage","params":{"message":{"messageId":"m1","parts":[{"data":{"operation":"aggregate_records","request":`+request+`}}]}}}`))
	rows := func(text string) string {
		var out struct {
			Rows  json.RawMessage
			Error string
		}
		if err := json.Unmarshal([]byte(text), &out); err != nil {
			return text
		}
		return string(out.Rows) + out.Error
	}
	type content struct {
		Content []struct{ Text string }
	}
	var m struct{ Result content }
	_ = json.Unmarshal(mcp, &m)
	var a struct {
		Result struct {
			Task struct {
				Artifacts []struct{ Parts []struct{ Data content } }
			}
		}
	}
	_ = json.Unmarshal(a2a, &a)
	if len(m.Result.Content) == 0 || len(a.Result.Task.Artifacts) == 0 {
		in.t.Fatalf("no answer: MCP %s, A2A %s", mcp, a2a)
	}
	return map[string]string{"REST": rows(string(rest)), "MCP": rows(m.Result.Content[0].Text),
		"A2A": rows(a.Result.Task.Artifacts[0].Parts[0].Data.Content[0].Text)}
}

func (in *instance) wantTotals(when string, sum, count int) {
	in.t.Helper()
	want := fmt.Sprintf(`[{"count":%d,"sum_amount_due_minor":%d}]`, count, sum)
	for transport, got := range in.totals() {
		var rows any
		_ = json.Unmarshal([]byte(got), &rows)
		if norm, _ := json.Marshal(rows); string(norm) != want {
			in.t.Errorf("%s, over %s: %s, want %s", when, transport, got, want)
		}
	}
}

func goldenBill(t *testing.T, name string) doc {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("../../templates/quickbooks-online/testdata", name+".golden.json"))
	if err != nil {
		t.Fatal(err)
	}
	var out doc
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// The case of issue #242: a route added through the management API keeps its records, and they are all in
// the totals after a restart, with a message that arrives as soon as the daemon is up again.
func TestARouteAddedThroughTheAPIKeepsItsRecordsAcrossARestart(t *testing.T) {
	// Seldom enough that a route which waits for the first check is not there in time after the restart.
	in := newInstance(t, "2s")
	in.writeFile(doc{"idle": doc{"from": "in", "auth": "none", "error_path": doc{"target": "errors"}, "steps": []doc{{"filter": doc{"expr": "true"}}}}})
	in.start()
	in.putRoute("api-bills", billRoute(t, func(r doc) { r["retention_policy"], r["subject_id_expr"] = "pci", "body.vendor.id" }))

	// The same bill until the route runs: it counts once, however often it is sent.
	first := goldenBill(t, "bill.dim-1")
	waitFor(t, 20*time.Second, "the route added through the API to keep a record", func() bool {
		id := in.send("api-bills", first)
		time.Sleep(100 * time.Millisecond)
		return in.keptCount(id) == 1
	})
	var last string
	for _, name := range []string{"bill.dim-2", "bill.dim-3", "bill.dim-4", "bill.dim-6", "bill.dim-7", "bill.sub-account", "bill.items-only", "vendor_credit.dim-5"} {
		last = in.send("api-bills", goldenBill(t, name))
		id := last
		waitFor(t, 10*time.Second, name+" to be kept", func() bool { return in.keptCount(id) == 1 })
	}
	unfit := goldenBill(t, "bill.dim-1")
	unfit["source"].(doc)["id"] = "902"
	delete(unfit, "status")
	unfitID := in.send("api-bills", unfit)
	waitFor(t, 10*time.Second, "the bill with no status to be refused", func() bool { return countContaining(in.errs, unfitID) > 0 })
	if in.keptCount(unfitID) != 0 {
		t.Error("a bill that does not fit bill.v1 was kept")
	}
	in.wantTotals("before the restart", 255000, 6)
	in.stop()

	// Reading the routes takes a second now. If the sources started before that was done, the first bill
	// after the restart would find no route.
	if _, err := in.db.Exec(`ALTER TABLE route_status RENAME TO route_status_table;
		CREATE VIEW route_status AS SELECT * FROM route_status_table WHERE pg_sleep(1)::text IS NOT NULL`); err != nil {
		t.Fatal(err)
	}
	in.start()
	next := goldenBill(t, "bill.dim-1")
	next["source"].(doc)["id"] = "901"
	id := in.send("api-bills", next) // once, as soon as the daemon listens
	waitFor(t, 5*time.Second, "the first bill after the restart to be kept", func() bool { return in.keptCount(id) == 1 })
	in.wantTotals("after the restart", 335000, 7)
	in.stop()

	st, err := lineage.NewStore(in.lineagePath)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	for when, c := range map[string]struct{ id, vendor string }{
		"before": {last, goldenBill(t, "vendor_credit.dim-5")["vendor"].(doc)["id"].(string)},
		"after":  {id, next["vendor"].(doc)["id"].(string)},
	} {
		in.wantLineage(st, when+" the restart", "api-bills", c.id, "pci", c.vendor)
	}
}

// lockedBuffer takes the log of a running daemon.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// captureLog collects the log until the test ends.
func captureLog(t *testing.T) *lockedBuffer {
	out := &lockedBuffer{}
	log.SetOutput(out)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return out
}

func noRecordsWarning(route string) string {
	return `[WARN] route "` + route + `" has a records block, but no records are kept: set ` + DatabaseURLEnv
}

func noLineageWarning(route string) string {
	return `[WARN] route "` + route + `" has lineage settings, but no lineage is kept: set ` + LineagePathEnv
}

// reloadUntil writes the file and has the daemon read it, until the reload has done something. The daemon's
// port opens before it listens for signals, so an early one is caught here and sent again.
func (in *instance) reloadUntil(routes doc, what string, done func() bool) {
	in.t.Helper()
	in.writeFile(routes)
	caught := make(chan os.Signal, 1)
	signal.Notify(caught, syscall.SIGHUP)
	defer signal.Stop(caught)
	waitFor(in.t, 15*time.Second, what, func() bool {
		if err := syscall.Kill(os.Getpid(), syscall.SIGHUP); err != nil {
			in.t.Fatal(err)
		}
		for i := 0; i < 20 && !done(); i++ {
			time.Sleep(50 * time.Millisecond)
		}
		return done()
	})
}

func (l *lockedBuffer) has(text string) func() bool {
	return func() bool { return strings.Contains(l.String(), text) }
}

// An instance runs a file with settings that keep nothing there, and says so for the store that is off:
// when it starts, and when a reload brings such a setting.
func TestTheDaemonWarnsOfSettingsThatKeepNothing(t *testing.T) {
	for _, lineageOn := range []bool{false, true} {
		t.Run(fmt.Sprintf("no database, lineage %v", lineageOn), func(t *testing.T) {
			in := newInstance(t, "")
			t.Setenv(DatabaseURLEnv, "")
			t.Setenv(ManagementAddrEnv, "")
			if !lineageOn {
				t.Setenv(LineagePathEnv, "")
			}
			plain := func(r doc) { delete(r, "records") }
			both := func(r doc) { r["retention_policy"] = "pci" }
			in.writeFile(doc{"at-start": billRoute(t, both), "later": billRoute(t, plain)})
			out := captureLog(t)
			in.start()
			waitFor(t, 10*time.Second, "the warning at start", out.has(noRecordsWarning("at-start")))
			if out.has(`route "later" has`)() {
				t.Error("warned about a route with no such settings")
			}
			in.reloadUntil(doc{"at-start": billRoute(t, both), "later": billRoute(t, both)}, "the reload to warn", out.has(noRecordsWarning("later")))
			in.stop()
			if out.has(noLineageWarning("at-start"))() == lineageOn {
				t.Errorf("the lineage warning at start is wrong with lineage %v", lineageOn)
			}
			if strings.Contains(out.String(), noLineageWarning("later")) == lineageOn {
				t.Errorf("the lineage warning after a reload is wrong with lineage %v", lineageOn)
			}
			if n := strings.Count(out.String(), noRecordsWarning("at-start")); n != 1 {
				t.Errorf("warned %d times about an unchanged route, want once", n)
			}
		})
	}
}

// Lineage is off on an instance that has a database. The API refuses lineage settings, and a route that has
// them already, from the database or a reloaded file, runs with a warning.
func TestAnInstanceWithoutLineageRefusesItsSettings(t *testing.T) {
	in := newInstance(t, "100ms")
	in.writeFile(doc{"file-bills": billRoute(t, nil)})
	in.start()
	in.putRoute("api-bills", billRoute(t, func(r doc) { r["retention_policy"] = "pci" }))
	in.stop()

	t.Setenv(LineagePathEnv, "")
	out := captureLog(t)
	in.start()
	waitFor(t, 10*time.Second, "the warning for the route from the database", out.has(noLineageWarning("api-bills")))
	for key, value := range map[string]string{"retention_policy": "default", "retention_policy_expr": `"default"`, "subject_id_expr": "body.vendor.id"} {
		route := billRoute(t, func(r doc) { r[key] = value })
		code, b := in.request("PUT", "/v1/routes/new-bills", in.document(doc{"new-bills": route}))
		if code != 422 || !strings.Contains(string(b), key) || !strings.Contains(string(b), LineagePathEnv) {
			t.Errorf("%s with no lineage: %d %s, want 422 that names it and %s", key, code, b, LineagePathEnv)
		}
	}
	in.reloadUntil(doc{"file-bills": billRoute(t, func(r doc) { r["subject_id_expr"] = "body.vendor.id" })}, "the reload to warn", out.has(noLineageWarning("file-bills")))
	in.stop()
	if strings.Contains(out.String(), "no records are kept") {
		t.Error("warned that no records are kept, on an instance with a database")
	}
	if n := strings.Count(out.String(), noLineageWarning("api-bills")); n != 1 {
		t.Errorf("warned %d times about one version of a route, want once", n)
	}
}

// The file wins at start, also with the repeated check of the database off.
func TestAChangedFileAppliesAtStartWithoutThePoll(t *testing.T) {
	in := newInstance(t, "0")
	in.writeFile(doc{"file-bills": billRoute(t, nil)})
	in.start()
	in.stop()
	in.writeFile(doc{"file-bills": billRoute(t, func(r doc) { r["records"] = doc{"retention_days": 45} })})
	in.start()
	id := in.send("file-bills", goldenBill(t, "bill.dim-1"))
	waitFor(t, 10*time.Second, "the bill to be kept", func() bool { return in.keptCount(id) == 1 })
	var days int
	if err := in.db.QueryRow(`SELECT EXTRACT(day FROM expires_at - ingested_at)::int FROM records WHERE record_id = $1`, id).Scan(&days); err != nil {
		t.Fatal(err)
	}
	if days != 45 {
		t.Errorf("kept for %d days, want the 45 of the file", days)
	}
	in.stop()
}

func (in *instance) wantLineage(st *lineage.Store, when, route, id, policy, subject string) {
	in.t.Helper()
	rows, err := st.QueryByRoute(context.Background(), route, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil {
		in.t.Fatal(err)
	}
	hash := ""
	if subject != "" {
		hash = lineage.SubjectHash([]byte(keptToken), subject)
	}
	for _, r := range rows {
		if r.ID == id {
			if r.RetentionPolicy != policy || r.SubjectID != hash {
				in.t.Errorf("%s: lineage has policy %q and subject %q, want %q and the hash of %q", when, r.RetentionPolicy, r.SubjectID, policy, subject)
			}
			return
		}
	}
	in.t.Errorf("%s: no lineage row for %s", when, id)
}

// What a running route keeps changes with the route, whether the route came from the file or the API, and
// whether the change does. A change that cannot be honoured leaves the route as it was.
func TestWhatIsKeptChangesWithARunningRoute(t *testing.T) {
	in := newInstance(t, "100ms")
	in.writeFile(doc{"file-bills": billRoute(t, func(r doc) { r["retention_policy"] = "pci" })})
	in.start()
	in.putRoute("api-bills", billRoute(t, func(r doc) { r["retention_policy"] = "pci" }))
	bill := goldenBill(t, "bill.dim-1")
	vendor := bill["vendor"].(doc)["id"].(string)

	days := func(id string) (d int) {
		_ = in.db.QueryRow(`SELECT EXTRACT(day FROM expires_at - ingested_at)::int FROM records WHERE record_id = $1`, id).Scan(&d)
		return d
	}
	type sent struct {
		route, id, policy, subject string
		days                       int
	}
	var rows []sent
	// ranUnder says whether a delivered bill was processed by that version of its route.
	ranUnder := func(id, version string) bool {
		b, _ := os.ReadFile(in.out)
		for _, line := range strings.Split(string(b), "\n") {
			if strings.Contains(line, id) {
				return strings.Contains(line, `"route_version":"`+version+`"`)
			}
		}
		return false
	}
	// until sends bills to the route until one is kept for that many days. When days is 0 none is kept, and
	// having no record yet does not show it, because a record is stored after its bill is delivered. So the bill
	// must have run under the version given, and that it was not kept is checked once the daemon has stopped.
	until := func(route string, want int, policy, subject, version string) {
		t.Helper()
		waitFor(t, 15*time.Second, fmt.Sprintf("%s to keep records for %d days", route, want), func() bool {
			id := in.send(route, bill)
			waitFor(t, 10*time.Second, "the bill to be delivered", func() bool { return countContaining(in.out, id) > 0 })
			time.Sleep(50 * time.Millisecond)
			if want == 0 && !ranUnder(id, version) || want != 0 && days(id) != want {
				return false
			}
			rows = append(rows, sent{route, id, policy, subject, want})
			return true
		})
	}
	waitFor(t, 15*time.Second, "the API route to run", func() bool {
		id := in.send("api-bills", bill)
		time.Sleep(100 * time.Millisecond)
		return in.keptCount(id) == 1
	})
	for _, route := range []string{"file-bills", "api-bills"} {
		until(route, 30, "pci", "", "")
		in.putRoute(route, billRoute(t, func(r doc) {
			r["records"], r["retention_policy"], r["subject_id_expr"] = doc{"retention_days": 60}, "short", "body.vendor.id"
		}))
		until(route, 60, "short", vendor, "")
		none := in.tryPut(route, billRoute(t, func(r doc) { delete(r, "records") }))
		if none.code != 200 || none.Hash == "" {
			t.Fatalf("PUT %s: %d %s", route, none.code, none.Error)
		}
		until(route, 0, "default", "", none.Hash)
	}

	// A reload of the file changes it too.
	reload := func(r doc) {
		t.Helper()
		in.writeFile(doc{"file-bills": r})
		if err := syscall.Kill(os.Getpid(), syscall.SIGHUP); err != nil {
			t.Fatal(err)
		}
	}
	reload(billRoute(t, func(r doc) { r["records"], r["retention_policy"] = doc{"retention_days": 90}, "short" }))
	until("file-bills", 90, "short", "", "")

	// An unchecked route is refused, over the API and in the file. The one that runs goes on.
	loose := billRoute(t, func(r doc) {
		r["records"] = doc{"retention_days": 120}
		delete(r["contracts"].([]doc)[0], "strict")
	})
	if code, b := in.request("PUT", "/v1/routes/file-bills", in.document(doc{"file-bills": loose})); code != 422 || !strings.Contains(string(b), "strict: true") {
		t.Errorf("an unchecked route: %d %s, want 422 with the reason", code, b)
	}
	var before, after int
	versions := func(n *int) {
		if err := in.db.QueryRow(`SELECT current_version FROM route_status WHERE route_name = 'file-bills'`).Scan(n); err != nil {
			t.Fatal(err)
		}
	}
	versions(&before)
	reload(loose)
	time.Sleep(500 * time.Millisecond)
	versions(&after)
	if after != before {
		t.Errorf("a refused reload was recorded as version %d", after)
	}
	until("file-bills", 90, "short", "", "")

	// One that is in the database already, from before the check, is not run.
	in.putRoute("api-bills", billRoute(t, nil))
	in.writeFile(doc{"file-bills": billRoute(t, nil)})
	in.stop()
	if _, err := in.db.Exec(`UPDATE routes SET definition = definition #- '{contracts,0,strict}' WHERE name = 'api-bills'`); err != nil {
		t.Fatal(err)
	}
	size := func() int { b, _ := os.ReadFile(in.out); return len(b) }
	in.start()
	n := size()
	in.send("api-bills", bill)
	time.Sleep(500 * time.Millisecond)
	if size() != n {
		t.Error("a route that the check refuses was started from the database")
	}
	in.stop()

	// The daemon does not start on a file with such a route.
	in.writeFile(doc{"file-bills": loose})
	cfg, err := config.LoadRouteConfig(in.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	in.done = make(chan error, 1)
	go func() { in.done <- Serve(in.cfgPath, cfg) }()
	select {
	case err = <-in.done:
	case <-time.After(15 * time.Second):
		in.running = true // so that the cleanup stops it
		t.Fatal("the daemon started on an unchecked route")
	}
	if err == nil || !strings.Contains(err.Error(), "strict: true") || !strings.Contains(err.Error(), "file-bills") {
		t.Errorf("starting on an unchecked route: %v, want the reason", err)
	}

	st, err := lineage.NewStore(in.lineagePath)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	for _, r := range rows {
		if d := days(r.id); d != r.days {
			t.Errorf("%s: a bill is kept for %d days, want %d", r.route, d, r.days)
		}
		in.wantLineage(st, r.route+" "+r.policy, r.route, r.id, r.policy, r.subject)
	}
}
