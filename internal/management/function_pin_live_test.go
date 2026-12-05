package management

import (
	"context"
	"strings"
	"testing"
)

// A route whose function step names a function the route does not pin is refused by the management
// API with the same words the file path gives at build, and nothing is recorded.
func TestUnpinnedFunctionStepIsRefusedWithTheSharedMessage(t *testing.T) {
	svc, st := liveService(t)
	ctx := context.Background()
	const name = "mg-function-route"
	t.Cleanup(func() { cleanupRoute(t, st, name) })

	doc := replace(replace(validRoute, "stock-update", name),
		"- filter:\n          expr: body.quantity_change != 0",
		"- function:\n          name: mg-unpinned")
	_, _, err := svc.PutRoute(ctx, name, []byte(doc))
	if err == nil {
		t.Fatal("an unpinned function step was accepted")
	}
	want := `function "mg-unpinned" is not pinned for route "` + name + `"`
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("err = %v, want it to contain %q", err, want)
	}
	var n int
	if err := cleanupDB(t).QueryRow(`SELECT count(*) FROM routes WHERE name = $1`, name).Scan(&n); err != nil || n != 0 {
		t.Fatalf("refused route rows = %d, %v; want none", n, err)
	}
}
