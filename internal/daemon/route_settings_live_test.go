package daemon

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/functions"
	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/naren-chakraview/dim/internal/registry"
	"github.com/naren-chakraview/dim/schemas"
)

// settingsRoute has a step of every kind, so that each setting of a step can be changed on its own.
const settingsRoute = `
from: in
auth: {mode: rbac, rules: [a]}
error_path: {target: errors}
sinks: [output]
contracts:
  - {id: order.local, version: 1.0.0, schema: {type: object}}
  - {id: order.kept, version: 1.0.0, registry: {type: apicurio, url: REGISTRY, group: g, subject: s, version: "1"}}
steps:
  - filter: {expr: "true"}
  - translate: {expr: "body"}
  - route: {expr: "'a'", cases: {a: {target: settings}}}
  - wiretap: {sink: errors}
  - idempotent: {key_expr: "body.id"}
  - authorize: {mode: rbac, require_roles: [a]}
  - authorize: {mode: abac, expr: "true"}
  - authorize: {mode: pbac, pdp: {endpoint: "http://127.0.0.1:1/a"}}
  - contract: {id: order.local}
  - claim_check: {payload_field: body}
  - claim_resolve: {ticket_field_path: a}
  - function: {name: settings-a}
  - split: {expr: "body.lines"}
  - aggregate: {correlation_key: "body.id", completion_strategy: count, count: 2, timeout_ms: 1000}
`

// settingCase changes one setting of settingsRoute. at is where; to is its new value. A write of it is
// stored and applied, or, when refused has text, refused with that text.
type settingCase struct {
	at      string
	to      any
	refused string
}

// settingCases has a case for each setting of config.RouteSettings. A setting with none fails the test: say
// here what a write that changes it does.
var settingCases = map[string]settingCase{
	"from":                                     {"from", "other", "from changed"},
	"domain":                                   {"domain", "acme", "domain changed"},
	"error_path.target":                        {"error_path.target", "output", "error_path changed"},
	"sinks":                                    {"sinks", []any{"output", "errors"}, "sinks changed"},
	"contracts[].contract_version":             {"contracts.0.contract_version", "mine", "contract_version"},
	"auth":                                     {"auth", "none", ""},
	"error_path.retry.max_attempts":            {"error_path.retry", doc{"max_attempts": 2}, ""},
	"error_path.retry.backoff_ms":              {"error_path.retry", doc{"max_attempts": 1, "backoff_ms": 5}, ""},
	"error_path.retry.jitter_ms":               {"error_path.retry", doc{"max_attempts": 1, "jitter_ms": 5}, ""},
	"retry.max_attempts":                       {"retry", doc{"max_attempts": 2}, ""},
	"retry.backoff_ms":                         {"retry", doc{"max_attempts": 1, "backoff_ms": 5}, ""},
	"retry.jitter_ms":                          {"retry", doc{"max_attempts": 1, "jitter_ms": 5}, ""},
	"ordering":                                 {"ordering", "required", ""},
	"records.retention_days":                   {"records", doc{"retention_days": 3}, ""},
	"retention_policy":                         {"retention_policy", "pci", ""},
	"retention_policy_expr":                    {"retention_policy_expr", `"pci"`, ""},
	"subject_id_expr":                          {"subject_id_expr", "body.id", ""},
	"openlineage.enabled":                      {"openlineage", doc{"enabled": true, "marquez_url": "http://127.0.0.1:1"}, ""},
	"openlineage.marquez_url":                  {"openlineage", doc{"enabled": true, "marquez_url": "http://127.0.0.1:2"}, ""},
	"openlineage.on_export_failure":            {"openlineage", doc{"enabled": true, "marquez_url": "http://127.0.0.1:1", "on_export_failure": "output"}, ""},
	"openlineage.batch_size":                   {"openlineage", doc{"enabled": true, "marquez_url": "http://127.0.0.1:1", "batch_size": 7}, ""},
	"openlineage.flush_interval_ms":            {"openlineage", doc{"enabled": true, "marquez_url": "http://127.0.0.1:1", "flush_interval_ms": 70}, ""},
	"contracts[].id":                           {"contracts.1.id", "order.renamed", ""},
	"contracts[].version":                      {"contracts.0.version", "1.0.1", ""},
	"contracts[].schema":                       {"contracts.0.schema", doc{"type": "object", "required": []any{"id"}}, ""},
	"contracts[].strict":                       {"contracts.0.strict", true, ""},
	"contracts[].registry.type":                {"contracts.1.registry.type", "", "registry"},
	"contracts[].registry.url":                 {"contracts.1.registry.url", "REGISTRY/", ""},
	"contracts[].registry.group":               {"contracts.1.registry.group", "g2", ""},
	"contracts[].registry.subject":             {"contracts.1.registry.subject", "s2", ""},
	"contracts[].registry.version":             {"contracts.1.registry.version", "2", ""},
	"steps[].filter.expr":                      {"steps.0.filter.expr", "false", ""},
	"steps[].filter.desc":                      {"steps.0.filter.desc", "note", ""},
	"steps[].translate.expr":                   {"steps.1.translate.expr", "body.x", ""},
	"steps[].translate.desc":                   {"steps.1.translate.desc", "note", ""},
	"steps[].route.expr":                       {"steps.2.route.expr", "'b'", ""},
	"steps[].route.cases.*.target":             {"steps.2.route.cases.a.target", "elsewhere", ""},
	"steps[].route.default":                    {"steps.2.route.default", "settings", ""},
	"steps[].route.desc":                       {"steps.2.route.desc", "note", ""},
	"steps[].wiretap.sink":                     {"steps.3.wiretap.sink", "output", ""},
	"steps[].wiretap.desc":                     {"steps.3.wiretap.desc", "note", ""},
	"steps[].idempotent.key_expr":              {"steps.4.idempotent.key_expr", "body.number", ""},
	"steps[].idempotent.desc":                  {"steps.4.idempotent.desc", "note", ""},
	"steps[].authorize.mode":                   {"steps.5.authorize", doc{"mode": "abac", "require_roles": []any{"a"}, "expr": "true"}, ""},
	"steps[].authorize.require_roles":          {"steps.5.authorize.require_roles", []any{"b"}, ""},
	"steps[].authorize.expr":                   {"steps.6.authorize.expr", "false", ""},
	"steps[].authorize.pdp.endpoint":           {"steps.7.authorize.pdp.endpoint", "http://127.0.0.1:1/b", ""},
	"steps[].authorize.pdp.timeout":            {"steps.7.authorize.pdp.timeout", 9, ""},
	"steps[].authorize.desc":                   {"steps.5.authorize.desc", "note", ""},
	"steps[].contract.id":                      {"steps.8.contract.id", "order.kept", ""},
	"steps[].contract.strict":                  {"steps.8.contract.strict", true, ""},
	"steps[].contract.desc":                    {"steps.8.contract.desc", "note", ""},
	"steps[].claim_check.payload_field":        {"steps.9.claim_check.payload_field", "body.x", ""},
	"steps[].claim_check.remove_payload":       {"steps.9.claim_check.remove_payload", true, ""},
	"steps[].claim_check.ticket_field_path":    {"steps.9.claim_check.ticket_field_path", "t", ""},
	"steps[].claim_check.content_type":         {"steps.9.claim_check.content_type", "text/plain", ""},
	"steps[].claim_check.desc":                 {"steps.9.claim_check.desc", "note", ""},
	"steps[].claim_resolve.ticket_field_path":  {"steps.10.claim_resolve.ticket_field_path", "b", ""},
	"steps[].claim_resolve.payload_field_path": {"steps.10.claim_resolve.payload_field_path", "b", ""},
	"steps[].claim_resolve.desc":               {"steps.10.claim_resolve.desc", "note", ""},
	"steps[].function.name":                    {"steps.11.function.name", "settings-b", ""},
	"steps[].function.input":                   {"steps.11.function.input", "body.x", ""},
	"steps[].function.grant_header":            {"steps.11.function.grant_header", "X-Grant", ""},
	"steps[].function.desc":                    {"steps.11.function.desc", "note", ""},
	"steps[].split.expr":                       {"steps.12.split.expr", "body.payments", ""},
	"steps[].split.output_expr":                {"steps.12.split.output_expr", "body.x", ""},
	"steps[].split.on_non_array":               {"steps.12.split.on_non_array", "skip", ""},
	"steps[].split.desc":                       {"steps.12.split.desc", "note", ""},
	"steps[].aggregate.correlation_key":        {"steps.13.aggregate.correlation_key", "body.number", ""},
	"steps[].aggregate.completion_strategy":    {"steps.13.aggregate", doc{"correlation_key": "body.id", "completion_strategy": "time_window", "count": 2, "timeout_ms": 1000, "window_ms": 1000}, ""},
	"steps[].aggregate.count":                  {"steps.13.aggregate.count", 3, ""},
	"steps[].aggregate.timeout_ms":             {"steps.13.aggregate.timeout_ms", 1001, ""},
	"steps[].aggregate.window_ms":              {"steps.13.aggregate", doc{"correlation_key": "body.id", "completion_strategy": "time_window", "window_ms": 900}, ""},
	"steps[].aggregate.max_messages":           {"steps.13.aggregate.max_messages", 50, ""},
	"steps[].aggregate.output_expr":            {"steps.13.aggregate.output_expr", "messages", ""},
	"steps[].aggregate.on_null_correlation":    {"steps.13.aggregate.on_null_correlation", "skip", ""},
	"steps[].aggregate.desc":                   {"steps.13.aggregate.desc", "note", ""},
}

// changedRoute is settingsRoute with a value put at a place, such as steps.0.filter.expr.
func changedRoute(t *testing.T, registryURL, at string, to any) doc {
	t.Helper()
	var r doc
	if err := yaml.Unmarshal([]byte(strings.ReplaceAll(settingsRoute, "REGISTRY", registryURL)), &r); err != nil {
		t.Fatal(err)
	}
	if at == "" {
		return r
	}
	if s, ok := to.(string); ok {
		to = strings.ReplaceAll(s, "REGISTRY", registryURL)
	}
	var here any = r
	parts := strings.Split(at, ".")
	for _, p := range parts[:len(parts)-1] {
		if list, ok := here.([]any); ok {
			var i int
			if _, err := fmt.Sscan(p, &i); err != nil {
				t.Fatal(err)
			}
			here = list[i]
		} else {
			here = here.(doc)[p]
		}
	}
	here.(doc)[parts[len(parts)-1]] = to
	return r
}

// pinTestFunctions installs one signed module under two names and pins both to the route.
func pinTestFunctions(t *testing.T, dsn, route string) {
	t.Helper()
	ctx := context.Background()
	st, err := pgstore.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	trust, err := functions.ParseTrust("ed25519:" + base64.StdEncoding.EncodeToString(priv.Public().(ed25519.PublicKey)))
	if err != nil {
		t.Fatal(err)
	}
	module, err := os.ReadFile("testdata/echo_variant.wasm")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"settings-a", "settings-b"} {
		b, err := functions.Sign(priv, []byte(`{"name":"`+name+`","version":"1.0.0","description":"Echo","input":"invoice.v1","output":"invoice.v1",`+
			`"side_effects":"pure","risk_class":"low","scope":"shared","origin":{"kind":"author"}}`), module, schemas.CanonicalIDs())
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(b)
		a, err := registry.Install(ctx, st, raw, trust)
		if err != nil {
			t.Fatal(err)
		}
		if err := st.PinFunction(ctx, route, name, a.ModuleHash); err != nil {
			t.Fatal(err)
		}
	}
}

// putAnswer is the answer to a route write.
type putAnswer struct {
	Version  int      `json:"version"`
	Hash     string   `json:"version_hash"`
	Warnings []string `json:"warnings"`
	Error    string   `json:"error"`
	code     int
}

func (in *instance) tryPut(name string, route doc) (a putAnswer) {
	in.t.Helper()
	code, b := in.request("PUT", "/v1/routes/"+name, in.document(doc{name: route}))
	if err := json.Unmarshal(b, &a); err != nil {
		in.t.Fatalf("%d %s", code, b)
	}
	a.code = code
	return a
}

// stored is the current definition of a route in the database.
func (in *instance) stored(name string) (def string, version int) {
	in.t.Helper()
	if err := in.db.QueryRow(`SELECT v.definition::text, v.version FROM route_status s JOIN routes v ON v.name = s.route_name AND v.version = s.current_version WHERE s.route_name = $1`, name).Scan(&def, &version); err != nil {
		in.t.Fatal(err)
	}
	return def, version
}

// Issue #244. Each setting is changed on its own through the management API, and back, on a running route.
// Every write is stored and then runs, or is refused with the reason and leaves the route as it was.
func TestEverySettingIsAppliedOrRefusedThroughTheAPI(t *testing.T) {
	for _, path := range config.RouteSettings() {
		if _, ok := settingCases[path]; !ok {
			t.Errorf("no case for %s: decide what a write that changes it does, and add one", path)
		}
	}
	reg := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(doc{"content": `{"type":"object"}`, "version": 1})
	}))
	defer reg.Close()
	in := newInstance(t, "20ms")
	pinTestFunctions(t, os.Getenv(DatabaseURLEnv), "settings")
	out := captureLog(t)
	in.writeFile(in.twoSources())
	in.start()
	base := changedRoute(t, reg.URL, "", nil)
	runs := func(what, hash string) {
		t.Helper()
		waitFor(t, 10*time.Second, what+" to run", func() bool {
			s := out.String()
			return strings.Contains(s, fmt.Sprintf(`route "settings" started (version %s)`, truncateVersion(hash))) ||
				strings.LastIndex(s, `route "settings" changed (version `) == strings.LastIndex(s, fmt.Sprintf(`route "settings" changed (version %s)`, truncateVersion(hash))) &&
					strings.Contains(s, fmt.Sprintf(`route "settings" changed (version %s)`, truncateVersion(hash)))
		})
	}
	first := in.tryPut("settings", base)
	if first.code != 200 {
		t.Fatalf("the route: %d %s", first.code, first.Error)
	}
	runs("the route", first.Hash)
	version := first.Version
	for path, c := range settingCases {
		before, _ := in.stored("settings")
		a := in.tryPut("settings", changedRoute(t, reg.URL, c.at, c.to))
		after, now := in.stored("settings")
		if c.refused != "" {
			if a.code != 422 || !strings.Contains(a.Error, c.refused) {
				t.Errorf("%s: %d %q, want a refusal that says %q", path, a.code, a.Error, c.refused)
			}
			if after != before || now != version {
				t.Errorf("%s: refused, but version %d is stored", path, now)
			}
			continue
		}
		if a.code != 200 || a.Version != version+1 || now != version+1 || after == before {
			t.Errorf("%s: answered %d, version %d after %d, %s: the change was not stored", path, a.code, a.Version, version, a.Error)
			continue
		}
		runs(path, a.Hash)
		back := in.tryPut("settings", base)
		if again, _ := in.stored("settings"); back.code != 200 || back.Version != version+2 || again != before {
			t.Errorf("%s: changing it back: %d, version %d, %s", path, back.code, back.Version, back.Error)
			continue
		}
		runs(path+", changed back,", back.Hash)
		version += 2
	}
	if again := in.tryPut("settings", base); again.Version != version {
		t.Errorf("a write that changes nothing gave version %d after %d", again.Version, version)
	}
	if strings.Contains(out.String(), "not applied") {
		t.Error("the API stored a version that the daemon then refused")
	}
	in.stop()
}

// What the instance cannot run is refused at the write: before, it was stored, answered with success and
// refused in the log.
func TestAWriteTheInstanceCannotRunIsRefused(t *testing.T) {
	in := newInstance(t, "20ms")
	out := captureLog(t)
	in.writeFile(in.twoSources())
	in.start()
	plain := func(change func(r doc)) doc {
		r := doc{"from": "in", "sinks": []string{"output"}, "error_path": doc{"target": "errors"}, "steps": []doc{{"filter": doc{"expr": "true"}}}}
		change(r)
		return r
	}
	for want, change := range map[string]func(r doc){
		`source "elsewhere"`:                func(r doc) { r["from"] = "elsewhere" },
		`sink "archive"`:                    func(r doc) { r["sinks"] = []string{"archive"} },
		`error_path targets sink "archive"`: func(r doc) { r["error_path"] = doc{"target": "archive"} },
		`on_export_failure names sink "archive"`: func(r doc) {
			r["openlineage"] = doc{"enabled": true, "marquez_url": "http://127.0.0.1:1", "on_export_failure": "archive"}
		},
		`unknown key "error_path.retires"`: func(r doc) { r["error_path"] = doc{"target": "errors", "retires": 1} },
	} {
		if a := in.tryPut("new", plain(change)); a.code != 422 || !strings.Contains(a.Error, want) {
			t.Errorf("%s: %d %q", want, a.code, a.Error)
		}
	}
	var n int
	if err := in.db.QueryRow(`SELECT count(*) FROM routes WHERE name = 'new'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d versions of a refused route are stored (%v)", n, err)
	}

	// The way to change what a running route cannot take: stop it first.
	first := in.tryPut("new", plain(func(doc) {}))
	if first.code != 200 {
		t.Fatal(first.Error)
	}
	moved := plain(func(r doc) {
		r["from"], r["domain"], r["sinks"], r["error_path"] = "other", "acme", []string{"errors"}, doc{"target": "output"}
	})
	// Wait for the log, not for the refusal: until the route runs, a write that moves it is accepted, and the
	// route would then start as moved.
	waitFor(t, 10*time.Second, "the route to run", out.has(fmt.Sprintf(`route "new" started (version %s)`, truncateVersion(first.Hash))))
	if a := in.tryPut("new", moved); a.code != 422 || !strings.Contains(a.Error, "disable the route") {
		t.Fatalf("moving a running route: %d %q, want a refusal that says to disable it", a.code, a.Error)
	}
	if code, b := in.request("POST", "/v1/routes/new/disable", nil); code != 200 {
		t.Fatalf("disable: %d %s", code, b)
	}
	waitFor(t, 10*time.Second, "the route to stop, and take its new source, domain and sinks", func() bool { return in.tryPut("new", moved).code == 200 })
	in.stop()
}

// twoSources is a file whose routes run both sources, and both sinks as an output and for errors.
func (in *instance) twoSources() doc {
	in.t.Helper()
	if err := os.MkdirAll(filepath.Join(in.dir, "other"), 0o700); err != nil {
		in.t.Fatal(err)
	}
	route := func(from, target string) doc {
		return doc{"from": from, "sinks": []string{"output", "errors"}, "error_path": doc{"target": target}, "steps": []doc{{"filter": doc{"expr": "true"}}}}
	}
	return doc{"keeper": route("in", "errors"), "second": route("other", "output")}
}

// A route exports its runs also when no route of the file does.
func TestARouteAddedThroughTheAPIExportsItsRuns(t *testing.T) {
	events := make(chan string, 100)
	marquez := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		events <- string(b)
		w.WriteHeader(http.StatusCreated)
	}))
	defer marquez.Close()
	in := newInstance(t, "20ms")
	in.writeFile(doc{"keeper": doc{"from": "in", "error_path": doc{"target": "errors"}, "steps": []doc{{"filter": doc{"expr": "true"}}}}})
	in.start()
	in.putRoute("exports", doc{"from": "in", "error_path": doc{"target": "errors"}, "steps": []doc{{"filter": doc{"expr": "true"}}},
		"openlineage": doc{"enabled": true, "marquez_url": marquez.URL, "batch_size": 1, "flush_interval_ms": 50}})
	waitFor(t, 15*time.Second, "a run to be exported", func() bool {
		in.send("exports", doc{"id": 1})
		select {
		case e := <-events:
			return strings.Contains(e, "exports")
		case <-time.After(200 * time.Millisecond):
			return false
		}
	})
	in.stop()
}

// With the repeated check off, a write runs at the next SIGHUP or start, and the answer says so. A route of
// the file would be read from the file again by then, so a write to it is refused.
func TestWritesWithoutThePollSayWhenTheyApply(t *testing.T) {
	in := newInstance(t, "0")
	route := func(expr string) doc {
		return doc{"from": "in", "error_path": doc{"target": "errors"}, "steps": []doc{{"filter": doc{"expr": expr}}}}
	}
	in.writeFile(doc{"keeper": route("true")})
	out := captureLog(t)
	in.start()
	if a := in.tryPut("new", route("true")); a.code != 200 || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0], RoutePollIntervalEnv) {
		t.Errorf("a new route: %+v, want a warning that names %s", a, RoutePollIntervalEnv)
	}
	if a := in.tryPut("keeper", route("false")); a.code != 422 || !strings.Contains(a.Error, "file") {
		t.Errorf("a route of the file: %+v, want a refusal", a)
	}
	in.reloadUntil(doc{"second": route("true")}, "the stored route to start", out.has(`route "new" started`))
	if a := in.tryPut("second", route("false")); a.code != 422 || !strings.Contains(a.Error, "file") {
		t.Errorf("a route that the file has since the reload: %+v, want a refusal", a)
	}
	if a := in.tryPut("keeper", route("false")); a.code != 200 || len(a.Warnings) != 1 {
		t.Errorf("a route that the file no longer has: %+v, want it stored with a warning", a)
	}
	in.stop()
}

// A reload of the file sees every change too, without a database. One that a running route cannot take is
// refused, where a changed source was logged as reloaded and had no effect.
func TestAReloadAppliesOrRefusesEveryChange(t *testing.T) {
	in := newInstance(t, "")
	t.Setenv(DatabaseURLEnv, "")
	t.Setenv(ManagementAddrEnv, "")
	split := func(from, expr string) doc {
		return doc{"from": from, "error_path": doc{"target": "errors"}, "steps": []doc{{"split": doc{"expr": expr}}}}
	}
	in.writeFile(doc{"r": split("in", "body.lines")})
	out := captureLog(t)
	in.start()
	body := doc{"lines": []any{doc{"n": "of-lines"}}, "payments": []any{doc{"n": "of-payments"}}}
	in.send("r", body)
	waitFor(t, 10*time.Second, "the first version to deliver", func() bool { return countContaining(in.out, "of-lines") == 1 })
	in.reloadUntil(doc{"r": split("in", "body.payments")}, "the reload to apply", out.has(`reloading route "r"`))
	waitFor(t, 10*time.Second, "the new version to deliver", func() bool {
		in.send("r", body)
		time.Sleep(50 * time.Millisecond)
		return countContaining(in.out, "of-payments") > 0
	})
	in.reloadUntil(doc{"r": split("other", "body.payments")}, "the reload to refuse", out.has("from changed: requires restart"))
	in.stop()
}

func TestNeedsRestartNamesTheSetting(t *testing.T) {
	base := config.RouteSpec{From: "in", ErrorPath: &config.ErrorPathSpec{Target: "e"}}
	for want, change := range map[string]func(s *config.RouteSpec){
		"":           func(s *config.RouteSpec) { s.Ordering = "required" },
		"from":       func(s *config.RouteSpec) { s.From = "x" },
		"domain":     func(s *config.RouteSpec) { s.Domain = "x" },
		"error_path": func(s *config.RouteSpec) { s.ErrorPath = nil },
		"sinks":      func(s *config.RouteSpec) { s.Sinks = []string{"x"} },
	} {
		s := base
		change(&s)
		if got := needsRestart(base, s); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
