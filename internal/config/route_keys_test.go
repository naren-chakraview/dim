package config

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// withRouteLine adds one line to route r, right after its "from:" line.
func withRouteLine(doc, line string) string {
	return strings.Replace(doc, "    from: in\n", "    from: in\n"+line+"\n", 1)
}

// writeFile writes a route file into a temp directory and returns its path.
func writeFile(t *testing.T, doc string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "routes.yaml")
	if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// An unknown route key still loads, and is named in a warning. The raw document is the only place
// the key is visible: the typed struct drops it.
func TestUnknownRouteKeyWarnsAndStillLoads(t *testing.T) {
	cfg, warnings, err := LoadRouteConfigBytes([]byte(withRouteLine(obsBase, "    desc: a human note")), t.TempDir())
	if err != nil {
		t.Fatalf("route with an unknown key did not load: %v", err)
	}
	if cfg == nil || cfg.Routes["r"].From != "in" {
		t.Fatalf("route did not load: %+v", cfg)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], `route "r"`) || !strings.Contains(warnings[0], `"desc"`) {
		t.Fatalf("warnings = %q, want one naming route r and key desc", warnings)
	}
}

// From a file, the warning reaches the log, and the route still loads.
func TestUnknownRouteKeyIsLoggedFromAFile(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	cfg, err := LoadRouteConfig(writeFile(t, withRouteLine(obsBase, "    description: a human note")))
	if err != nil {
		t.Fatalf("file did not load: %v", err)
	}
	if cfg.Routes["r"].From != "in" {
		t.Fatal("route did not load")
	}
	if out := buf.String(); !strings.Contains(out, "[WARN]") || !strings.Contains(out, `"description"`) || !strings.Contains(out, `route "r"`) {
		t.Fatalf("log = %q, want a [WARN] naming route r and key description", out)
	}
}

// A document with only known keys has no warnings.
func TestKnownRouteKeysDoNotWarn(t *testing.T) {
	_, warnings, err := LoadRouteConfigBytes([]byte(obsBase), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %q, want none", warnings)
	}
}

// A route that names its sinks delivers to them: the field is read, not dropped.
func TestRouteSinksAreRead(t *testing.T) {
	doc := withRouteLine(obsBase, "    sinks: [out]")
	cfg, _, err := LoadRouteConfigBytes([]byte(doc), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Routes["r"].Sinks; len(got) != 1 || got[0] != "out" {
		t.Fatalf("sinks = %v, want [out]", got)
	}
}

// A route that names a sink not defined in its file fails at load, naming the route and the sink.
func TestRouteNamingUndefinedSinkFailsAtLoad(t *testing.T) {
	doc := withRouteLine(obsBase, "    sinks: [nowhere]")
	_, err := LoadRouteConfig(writeFile(t, doc))
	if err == nil {
		t.Fatal("route naming an undefined sink loaded")
	}
	want := `route "r" sends to sink "nowhere", which is not defined under sinks:`
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %q, want it to contain %q", err, want)
	}
}

// An empty sinks list would deliver nowhere, so it is refused rather than read as "output".
func TestEmptySinksListIsRefused(t *testing.T) {
	_, _, err := LoadRouteConfigBytes([]byte(withRouteLine(obsBase, "    sinks: []")), t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "sinks is empty") {
		t.Fatalf("empty sinks: err = %v, want refusal", err)
	}
}

// A sink named twice would be delivered twice; refused.
func TestDuplicateSinkIsRefused(t *testing.T) {
	_, _, err := LoadRouteConfigBytes([]byte(withRouteLine(obsBase, "    sinks: [out, out]")), t.TempDir())
	if err == nil || !strings.Contains(err.Error(), `names sink "out" twice`) {
		t.Fatalf("duplicate sink: err = %v, want refusal", err)
	}
}

// A route without sinks keeps the version it had before the field existed: the field is left out of
// the hashed form when unset, and included when set.
func TestSinksLeftOutOfVersionWhenUnset(t *testing.T) {
	unset := &RouteSpec{From: "in", Auth: "none", ErrorPath: &ErrorPathSpec{Target: "out"}}
	set := *unset
	set.Sinks = []string{"out"}

	u, err := ComputeRouteVersion(unset)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(u.Canonical, "sinks") {
		t.Fatalf("unset sinks appear in the canonical form: %s", u.Canonical)
	}
	s, err := ComputeRouteVersion(&set)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(s.Canonical, "sinks") || s.Hash == u.Hash {
		t.Fatal("set sinks did not change the version")
	}
}

// A route whose sinks are inline definitions is refused at load, naming the route. The file does not load,
// so the route cannot silently deliver to output.
func TestInlineSinkDefinitionsAreRefused(t *testing.T) {
	doc := strings.Replace(obsBase, "    error_path:\n      target: out\n", "    error_path:\n      target: out\n    sinks:\n      - name: inline\n        type: http\n", 1)
	_, _, err := LoadRouteConfigBytes([]byte(doc), t.TempDir())
	if err == nil {
		t.Fatal("route with inline sink definitions loaded")
	}
	if !strings.Contains(err.Error(), `route "r"`) || !strings.Contains(err.Error(), "inline sink definitions are refused") {
		t.Fatalf("error = %v, want it to name route r and the refusal", err)
	}
}

// A null sinks means output, as before: it is not refused.
func TestNullSinksIsNotRefused(t *testing.T) {
	doc := strings.Replace(obsBase, "    error_path:\n      target: out\n", "    error_path:\n      target: out\n    sinks:\n", 1)
	if _, _, err := LoadRouteConfigBytes([]byte(doc), t.TempDir()); err != nil {
		t.Fatalf("null sinks refused: %v", err)
	}
}

// A route with no error_path is refused, naming the route and what is missing.
func TestRouteWithoutErrorPathIsRefused(t *testing.T) {
	doc := strings.Replace(obsBase, "    error_path:\n      target: out\n", "", 1)
	_, _, err := LoadRouteConfigBytes([]byte(doc), t.TempDir())
	if err == nil || !strings.Contains(err.Error(), `route "r": error_path is required`) {
		t.Fatalf("route without error_path: err = %v, want the required-error_path refusal", err)
	}
}
