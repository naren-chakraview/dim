package agent

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// The agent's validator must refuse what the daemon refuses at startup: a step that does not build,
// such as a translate expression that does not compile. It was passing such a route as valid.
func TestValidateRouteRefusesAStepThatDoesNotBuild(t *testing.T) {
	doc := `version: 1
sources:
  events:
    type: file
    path: ./events.jsonl
sinks:
  output:
    type: file
    path: ./out.jsonl
routes:
  broken:
    from: events
    auth: none
    error_path:
      target: output
    steps:
      - filter:
          expr: body.quantity_change !=
`
	path := filepath.Join(t.TempDir(), "routes.yaml")
	if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	resp, opErr := ValidateRoute(context.Background(), ValidateRequest{RouteConfigPath: path})
	if opErr == nil {
		t.Fatalf("a route whose translate expression does not compile was accepted: %+v", resp)
	}
	if opErr.Code != "VALIDATION_FAILED" {
		t.Fatalf("code = %q, want VALIDATION_FAILED", opErr.Code)
	}
}
