package management

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/factory"
)

// validRoute is a self-contained route document: no imports, so the API accepts it.
const validRoute = `version: 1
sources:
  events:
    type: file
    path: ./events.jsonl
routes:
  stock-update:
    from: events
    error_path:
      target: audit-dlq
    steps:
      - filter:
          expr: body.quantity_change != 0
sinks:
  inventory-db:
    type: http
    url: "https://inventory-api.internal/update"
  audit-dlq:
    type: file
    path: ./stock-audit-dlq.jsonl
`

// fileVerdict runs the document the way a file is run: write it to disk, then the loader and the
// daemon's load-time checks. It returns the error the daemon would report, or nil.
func fileVerdict(t *testing.T, doc string) error {
	t.Helper()
	path := filepath.Join(t.TempDir(), "route.yaml")
	if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadRouteConfig(path)
	if err != nil {
		return err
	}
	if err := factory.ValidateRouteConfig(cfg); err != nil {
		return err
	}
	return factory.ValidateRouteSteps(cfg)
}

// The acceptance test for M8.2: the same document, fed through the file path and through the API,
// gets the same verdict. Each refusal must produce the same text, not merely a refusal.
func TestAPIAndFileRefuseTheSameRoutes(t *testing.T) {
	cases := []struct {
		name    string
		doc     string
		refused bool
	}{
		{"valid route is accepted", validRoute, false},
		{"unknown sink type", replace(validRoute, "type: http\n    url", "type: carrier-pigeon\n    url"), true},
		{"sink missing required endpoint", replace(validRoute, "    url: \"https://inventory-api.internal/update\"\n", ""), true},
		{"rest source with a retired checkpoint option", restRoute("checkpoint: ./cursor.db"), true},
		{"rest source with an unknown option", restRoute("bogus_option: 1"), true},
		{"route whose from names no source", replace(validRoute, "from: events", "from: nowhere"), true},
		{"route missing its from", replace(validRoute, "    from: events\n", ""), true},
		{"error_path names no sink", replace(validRoute, "target: audit-dlq", "target: nowhere"), true},
		{"route steps empty", replace(validRoute, "    steps:\n      - filter:\n          expr: body.quantity_change != 0", "    steps: []"), true},
		{"filter expression does not compile", replace(validRoute, "expr: body.quantity_change != 0", "expr: body.quantity_change !="), true},
		{"translate expression does not compile", replace(validRoute, "      - filter:\n          expr: body.quantity_change != 0", "      - translate:\n          expr: \"{\""), true},
		{"route step with two step types", replace(validRoute, "      - filter:\n          expr: body.quantity_change != 0", "      - filter:\n          expr: body.quantity_change != 0\n        translate:\n          expr: body"), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fileErr := fileVerdict(t, tc.doc)
			_, _, apiErr := ValidateRoute("stock-update", []byte(tc.doc))
			if tc.refused && (fileErr == nil || apiErr == nil) {
				t.Fatalf("case should be refused by both paths: file=%v api=%v", fileErr, apiErr)
			}
			if !tc.refused && (fileErr != nil || apiErr != nil) {
				t.Fatalf("case should be accepted by both paths: file=%v api=%v", fileErr, apiErr)
			}

			if (fileErr == nil) != (apiErr == nil) {
				t.Fatalf("verdicts differ: file=%v api=%v", fileErr, apiErr)
			}
			if fileErr != nil && fileErr.Error() != apiErr.Error() {
				t.Fatalf("refusal text differs:\n file: %v\n api:  %v", fileErr, apiErr)
			}
		})
	}
}

// The API has its own checks on top of the shared ones, so they must not hide a document the file
// path would refuse, nor refuse one it would take.
func TestAPIRefusesWhatItCannotResolve(t *testing.T) {
	withImport := "imports:\n  - ./fragments.yaml\n" + validRoute
	if _, _, err := ValidateRoute("stock-update", []byte(withImport)); err == nil {
		t.Fatal("a document with imports was accepted; the API cannot resolve them")
	}
	other := replace(validRoute, "  stock-update:", "  stock-other:")
	if _, _, err := ValidateRoute("stock-update", []byte(other)); err == nil {
		t.Fatal("a document that does not define the named route was accepted")
	}
	two := validRoute + "  second:\n    from: events\n    steps:\n      - filter:\n          expr: body.x != 0\n"
	if _, _, err := ValidateRoute("stock-update", []byte(two)); err == nil {
		t.Fatal("a document with two routes was accepted; it must define exactly the named one")
	}
}

// replace swaps the first occurrence; each case's target text is asserted to exist, so a wrong
// target fails loudly instead of silently testing the unmodified document.
func replace(s, old, new string) string {
	if !strings.Contains(s, old) {
		panic("test fixture does not contain: " + old)
	}
	return strings.Replace(s, old, new, 1)
}

// restRoute is validRoute with the source swapped for a rest source carrying extra options.
func restRoute(option string) string {
	return replace(validRoute, "    type: file\n    path: ./events.jsonl", "    type: rest\n    url: https://api.example.com/items\n    "+option)
}
