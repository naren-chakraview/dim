package pgstore

import (
	"context"
	"testing"

	"github.com/naren-chakraview/dim/internal/config"
)

// A route the API wrote is not stopped by a file load that does not list it. A route the file
// defines is stopped when the file drops it, as it always was.
func TestAPIRouteSurvivesFileLoadsThatDoNotListIt(t *testing.T) {
	s := openStore(t)
	ctx := context.Background()
	spec := loadRoutes(t, "payments/order-payment.yaml")["order-payment"]

	if err := s.RecordRoutes(ctx, map[string]config.RouteSpec{"file-route": spec}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PutRoute(ctx, "api-route", spec); err != nil {
		t.Fatal(err)
	}

	// The file still lists only file-route: the API route is not stopped.
	if err := s.RecordRoutes(ctx, map[string]config.RouteSpec{"file-route": spec}); err != nil {
		t.Fatal(err)
	}
	if state, _ := stateOf(t, s, "api-route"); state != "active" {
		t.Fatalf("API route after a file load that omits it: state %s, want active", state)
	}

	// The file drops file-route: it is stopped; the API route is still active.
	if err := s.RecordRoutes(ctx, map[string]config.RouteSpec{"other": spec}); err != nil {
		t.Fatal(err)
	}
	if state, _ := stateOf(t, s, "file-route"); state != "stopped" {
		t.Fatalf("file route the file dropped: state %s, want stopped", state)
	}
	if state, _ := stateOf(t, s, "api-route"); state != "active" {
		t.Fatalf("API route after the file dropped another route: state %s, want active", state)
	}

	states, err := s.RouteStates(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if states["api-route"].State != "active" || states["file-route"].State != "stopped" {
		t.Fatalf("RouteStates = %+v", states)
	}
}
