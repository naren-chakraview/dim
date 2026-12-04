package daemon

import (
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/functions"
)

// With a database, the trust list must be named. Unset refuses to start; "none" is an explicit,
// valid answer.
func TestRequireFunctionTrust(t *testing.T) {
	t.Setenv(functions.TrustEnv, "")
	err := requireFunctionTrust()
	if err == nil || !strings.Contains(err.Error(), functions.TrustEnv) {
		t.Fatalf("unset trust: err = %v, want a refusal naming %s", err, functions.TrustEnv)
	}
	t.Setenv(functions.TrustEnv, "none")
	if err := requireFunctionTrust(); err != nil {
		t.Fatalf("none: %v", err)
	}
}
