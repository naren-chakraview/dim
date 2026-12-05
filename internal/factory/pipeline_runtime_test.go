package factory

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/config"
)

// A route can be added to the running pipeline when its source and its error sink are already
// running. Anything else needs a restart, and is refused without touching the pipeline.
func TestPipelineAddRouteRefusesWhatNeedsARestart(t *testing.T) {
	dir := t.TempDir()
	doc := `version: 1
sources:
  in:
    type: http
    auth: none
    url: http://localhost/ingest
sinks:
  output:
    type: file
    path: ` + filepath.Join(dir, "out.jsonl") + `
  errors:
    type: file
    path: ` + filepath.Join(dir, "err.jsonl") + `
routes:
  base:
    from: in
    auth: none
    error_path:
      target: errors
    steps:
      - filter:
          expr: "true"
`
	path := filepath.Join(dir, "routes.yaml")
	if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadRouteConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	p, err := BuildRuntimePipeline(context.Background(), cfg, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	add := func(name, from, target string) error {
		spec := config.RouteSpec{From: from, Auth: "none", Steps: []config.StepSpec{}}
		if target != "" {
			spec.ErrorPath = &config.ErrorPathSpec{Target: target}
		}
		_, err := p.AddRoute(context.Background(), name, spec)
		return err
	}

	if err := add("unknown-source", "missing", ""); err == nil || !strings.Contains(err.Error(), "needs a restart") {
		t.Fatalf("source not running: err = %v, want a restart refusal", err)
	}
	if err := add("unknown-sink", "in", "nowhere"); err == nil || !strings.Contains(err.Error(), "needs a restart") {
		t.Fatalf("error sink not running: err = %v, want a restart refusal", err)
	}
	if err := add("base", "in", "errors"); err == nil || !strings.Contains(err.Error(), "already running") {
		t.Fatalf("existing route: err = %v, want already running", err)
	}
	if p.Router.Generation("unknown-source") != nil || p.Router.Generation("unknown-sink") != nil {
		t.Fatal("a refused route was registered anyway")
	}
	if err := add("added", "in", "errors"); err != nil {
		t.Fatalf("valid add refused: %v", err)
	}
	if p.Router.Generation("added") == nil {
		t.Fatal("a valid route was not registered")
	}
}
