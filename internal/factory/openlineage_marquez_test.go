package factory

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/lineage"
)

// DIM_LIVE_MARQUEZ names a running Marquez API, for example http://localhost:5000 (see
// deploy/docker-compose.marquez.yml). Unset, the test is skipped.
const liveMarquezEnv = "DIM_LIVE_MARQUEZ"

// getRun reads a run from Marquez, polling until it exists or the deadline passes. It returns the run's
// state, or "" when Marquez never recorded it.
func getRun(t *testing.T, base, runID string) string {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		resp, err := http.Get(fmt.Sprintf("%s/api/v1/jobs/runs/%s", base, runID))
		if err == nil {
			var body struct {
				State string `json:"state"`
			}
			ok := resp.StatusCode == http.StatusOK && json.NewDecoder(resp.Body).Decode(&body) == nil
			resp.Body.Close()
			if ok {
				return body.State
			}
		}
		if time.Now().After(deadline) {
			return ""
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// TestLiveMarquezRecordsCompleteAndFailRuns sends one delivered message and one error-path message
// through the router to a real Marquez, then reads both runs back from Marquez's API.
func TestLiveMarquezRecordsCompleteAndFailRuns(t *testing.T) {
	base := os.Getenv(liveMarquezEnv)
	if base == "" {
		t.Skip(liveMarquezEnv + " not set: start Marquez (deploy/docker-compose.marquez.yml) and set it to its API URL")
	}
	base = strings.TrimRight(base, "/")

	// A namespace of its own, so this run's jobs and runs are easy to find and cannot collide.
	ns := fmt.Sprintf("dim-test-%d", time.Now().UnixNano())
	t.Setenv(InstanceIDEnv, ns)

	ms := 50
	spec := config.RouteSpec{
		From:  "orders-api",
		Sinks: []string{"orders-db"},
		OpenLineage: &config.OpenLineageSpec{
			Enabled: true, MarquezURL: base, FlushIntervalMs: &ms,
			// A batch of one: each event is sent as it is queued, so the test does not wait on a timer.
			BatchSize: intPtr(1),
		},
		Contracts: []config.ContractSpec{{Schema: map[string]interface{}{
			"properties": map[string]interface{}{"amount": map[string]interface{}{"type": "number"}},
		}}},
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := newOpenLineageRouter(ctx, map[string]*engine.Channel{})
	r.configure("ingest-orders", spec)

	completeCorr := fmt.Sprintf("live-complete-%d", time.Now().UnixNano())
	failCorr := fmt.Sprintf("live-fail-%d", time.Now().UnixNano())

	// Delivered to the route's sink: a COMPLETE run.
	if err := r.hook("orders-db")(ctx, deliveredMsg("ingest-orders", completeCorr, "")); err != nil {
		t.Fatal(err)
	}
	// On the error path: a FAIL run, with the error sink as its output.
	if err := r.hook("orders-errors")(ctx, deliveredMsg("ingest-orders", failCorr, errorPathStage)); err != nil {
		t.Fatal(err)
	}
	r.shutdown() // flushes both events before the test reads them back

	if state := getRun(t, base, lineage.RunIDFor(completeCorr)); state != "COMPLETED" {
		t.Fatalf("COMPLETE run: Marquez state = %q, want COMPLETED", state)
	}
	if state := getRun(t, base, lineage.RunIDFor(failCorr)); state != "FAILED" {
		t.Fatalf("FAIL run: Marquez state = %q, want FAILED", state)
	}

	// The job is named for the route, in this instance's namespace.
	resp, err := http.Get(fmt.Sprintf("%s/api/v1/namespaces/%s/jobs/ingest-orders", base, ns))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("job ingest-orders in namespace %s: HTTP %d", ns, resp.StatusCode)
	}
}

func intPtr(n int) *int { return &n }
