package main

import (
	"strings"
	"testing"
)

// Without the instance database the export has nowhere to read from. It says which setting is
// missing rather than failing obscurely.
func TestRouteExportNeedsTheInstanceDatabase(t *testing.T) {
	t.Setenv("DIM_DATABASE_URL", "")
	err := routeExportCmd.RunE(routeExportCmd, []string{"order-payment"})
	if err == nil || !strings.Contains(err.Error(), "DIM_DATABASE_URL") {
		t.Fatalf("err = %v, want it to name DIM_DATABASE_URL", err)
	}
}
