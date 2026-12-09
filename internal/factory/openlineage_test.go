package factory

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/lineage"
)

// marquezMock records every event posted to /api/v1/lineage.
type marquezMock struct {
	mu     sync.Mutex
	events []lineage.OpenLineageEvent
	srv    *httptest.Server
}

func newMarquezMock(t *testing.T) *marquezMock {
	m := &marquezMock{}
	m.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Marquez takes one event per POST, so the body is one event.
		body, _ := io.ReadAll(r.Body)
		var ev lineage.OpenLineageEvent
		if err := json.Unmarshal(body, &ev); err == nil {
			m.mu.Lock()
			m.events = append(m.events, ev)
			m.mu.Unlock()
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(m.srv.Close)
	return m
}

func (m *marquezMock) snapshot() []lineage.OpenLineageEvent {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]lineage.OpenLineageEvent(nil), m.events...)
}

// olRouteSpec is a route that exports to url, delivering to sinks, with a short flush interval.
func olRouteSpec(url string, sinks ...string) config.RouteSpec {
	ms := 50
	return config.RouteSpec{
		From: "orders-api", Sinks: sinks,
		OpenLineage: &config.OpenLineageSpec{Enabled: true, MarquezURL: url, FlushIntervalMs: &ms},
	}
}

func newTestRouter(t *testing.T) *openLineageRouter {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return newOpenLineageRouter(ctx, map[string]*engine.Channel{})
}

// deliveredMsg is a message as a sink reports it: route, correlation ID, and stage.
func deliveredMsg(route, corrID, stage string) *engine.Message {
	return &engine.Message{Headers: map[string]interface{}{}, Body: map[string]interface{}{"x": 1},
		Metadata: engine.Metadata{Route: route, CorrelationID: corrID, Stage: stage}}
}

// Two sinks deliver one message: one COMPLETE event, with both sinks as outputs.
func TestFanOutDeliveriesMergeIntoOneEvent(t *testing.T) {
	m := newMarquezMock(t)
	r := newTestRouter(t)
	// A long window: the event must come from both sinks arriving, not from the window expiring.
	spec := olRouteSpec(m.srv.URL, "orders-db", "audit-log")
	ms := 60000
	spec.OpenLineage.FlushIntervalMs = &ms
	r.configure("ingest", spec)

	hookA, hookB := r.hook("orders-db"), r.hook("audit-log")
	msg := deliveredMsg("ingest", "corr-1", "")
	_ = hookA(context.Background(), msg)
	_ = hookB(context.Background(), msg)
	r.shutdown()

	evs := m.snapshot()
	if len(evs) != 1 {
		t.Fatalf("events = %d, want 1 for one message delivered to two sinks", len(evs))
	}
	if evs[0].EventType != "COMPLETE" {
		t.Fatalf("type = %s", evs[0].EventType)
	}
	var outs []string
	for _, o := range evs[0].Outputs {
		outs = append(outs, o.Name)
	}
	sort.Strings(outs)
	if len(outs) != 2 || outs[0] != "audit-log" || outs[1] != "orders-db" {
		t.Fatalf("outputs = %v", outs)
	}
}

// A message that reached only some sinks is sent after the window, with the sinks it reached.
func TestPartialRunIsSentAfterTheWindow(t *testing.T) {
	m := newMarquezMock(t)
	r := newTestRouter(t)
	r.configure("ingest", olRouteSpec(m.srv.URL, "orders-db", "audit-log"))

	_ = r.hook("orders-db")(context.Background(), deliveredMsg("ingest", "corr-2", ""))
	deadline := time.Now().Add(3 * time.Second)
	for len(m.snapshot()) == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	evs := m.snapshot()
	if len(evs) != 1 || len(evs[0].Outputs) != 1 || evs[0].Outputs[0].Name != "orders-db" {
		t.Fatalf("events = %+v, want one COMPLETE with orders-db only", evs)
	}
	r.shutdown()
}

// A message on the error path is a FAIL, with the error sink as its output.
func TestErrorPathMessageIsAFail(t *testing.T) {
	m := newMarquezMock(t)
	r := newTestRouter(t)
	r.configure("ingest", olRouteSpec(m.srv.URL, "orders-db"))

	_ = r.hook("errors")(context.Background(), deliveredMsg("ingest", "corr-3", errorPathStage))
	r.shutdown()
	evs := m.snapshot()
	if len(evs) != 1 || evs[0].EventType != "FAIL" || evs[0].Outputs[0].Name != "errors" {
		t.Fatalf("events = %+v, want one FAIL to errors", evs)
	}
}

// The dead-letter bridge's own messages are never exported, so a failing export cannot feed itself.
func TestDeadLetterMessagesAreNotExported(t *testing.T) {
	m := newMarquezMock(t)
	r := newTestRouter(t)
	r.configure("ingest", olRouteSpec(m.srv.URL, "orders-db"))

	_ = r.hook("dlsink")(context.Background(), deliveredMsg("", "corr-4", openLineageDeadLetterStage))
	r.shutdown()
	if n := len(m.snapshot()); n != 0 {
		t.Fatalf("dead-letter message exported %d events, want none", n)
	}
}

// A route that does not export produces nothing.
func TestRouteWithoutExportProducesNothing(t *testing.T) {
	m := newMarquezMock(t)
	r := newTestRouter(t)
	spec := olRouteSpec(m.srv.URL, "orders-db")
	spec.OpenLineage = nil
	r.configure("ingest", spec)

	_ = r.hook("orders-db")(context.Background(), deliveredMsg("ingest", "corr-5", ""))
	r.shutdown()
	if n := len(m.snapshot()); n != 0 {
		t.Fatalf("exported %d events for a route that does not export", n)
	}
}

// The bridge sends a failed event to the on_export_failure sink as a message, marked so it is not exported.
func TestBridgeDeliversFailedEventsToTheSink(t *testing.T) {
	ch := engine.NewChannel("lineage-export-dlq", 10)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r := newOpenLineageRouter(ctx, map[string]*engine.Channel{"lineage-export-dlq": ch})

	dl := make(chan interface{}, 1)
	go r.bridge("ingest", "lineage-export-dlq", dl)
	ev := &lineage.OpenLineageEvent{EventType: "COMPLETE", Run: &lineage.Run{RunID: "run-9"}}
	dl <- ev

	recvCtx, recvCancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer recvCancel()
	msg, err := ch.Recv(recvCtx)
	if err != nil || msg == nil {
		t.Fatalf("no failed event on the dead-letter sink: %v", err)
	}
	if msg.Metadata.Stage != openLineageDeadLetterStage {
		t.Fatalf("stage = %q, want the dead-letter stage", msg.Metadata.Stage)
	}
	if got, ok := msg.Body.(*lineage.OpenLineageEvent); !ok || got.Run.RunID != "run-9" {
		t.Fatalf("body = %#v, want the failed event", msg.Body)
	}
}

// An unchanged openlineage block keeps the running emitter; a changed one replaces it.
func TestReconfigureRestartsOnlyAChangedBlock(t *testing.T) {
	m := newMarquezMock(t)
	r := newTestRouter(t)
	spec := olRouteSpec(m.srv.URL, "orders-db")
	r.configure("ingest", spec)
	first := r.routes["ingest"].emitter

	r.configure("ingest", spec) // unchanged
	if r.routes["ingest"].emitter != first {
		t.Fatal("unchanged block replaced the emitter")
	}

	changed := olRouteSpec("http://127.0.0.1:1", "orders-db")
	r.configure("ingest", changed)
	if r.routes["ingest"].emitter == first {
		t.Fatal("changed block kept the old emitter")
	}
	r.shutdown()
}

// Removing a route stops its export.
func TestRemoveStopsTheExport(t *testing.T) {
	m := newMarquezMock(t)
	r := newTestRouter(t)
	r.configure("ingest", olRouteSpec(m.srv.URL, "orders-db"))
	r.remove("ingest")
	if _, ok := r.routes["ingest"]; ok {
		t.Fatal("route still exporting after remove")
	}
}

// A contract's properties become schema fields: names and JSON types, sorted, no values.
func TestSchemaFieldsFromContract(t *testing.T) {
	c := []config.ContractSpec{{Schema: map[string]interface{}{
		"properties": map[string]interface{}{
			"amount": map[string]interface{}{"type": "number"},
			"id":     map[string]interface{}{"type": "string"},
		},
	}}}
	fields := schemaFieldsOf(c)
	if len(fields) != 2 || fields[0].Name != "amount" || fields[0].Type != "number" || fields[1].Name != "id" {
		t.Fatalf("fields = %+v", fields)
	}
	asString := []config.ContractSpec{{Schema: `{"properties":{"id":{"type":"string"}}}`}}
	if f := schemaFieldsOf(asString); len(f) != 1 || f[0].Name != "id" {
		t.Fatalf("string schema: fields = %+v", f)
	}
	if schemaFieldsOf(nil) != nil {
		t.Fatal("no contract should give no fields")
	}
}

// R8 through the router: a delivered message's body and header values never appear in any event, even on a
// route with a contract, where the schema facet is built. Field names may appear; values may not.
func TestMessageValuesNeverReachAnEvent(t *testing.T) {
	const bodyValue = "PAN-4111-DISTINCT-BODY-7d3f"
	const headerValue = "TOKEN-DISTINCT-HEADER-9a1c"

	m := newMarquezMock(t)
	r := newTestRouter(t)
	spec := olRouteSpec(m.srv.URL, "orders-db")
	spec.Contracts = []config.ContractSpec{{Schema: map[string]interface{}{
		"properties": map[string]interface{}{"card": map[string]interface{}{"type": "string"}},
	}}}
	r.configure("ingest", spec)

	msg := &engine.Message{
		Headers:  map[string]interface{}{"X-Token": headerValue},
		Body:     map[string]interface{}{"card": bodyValue},
		Metadata: engine.Metadata{Route: "ingest", CorrelationID: "corr-content"},
	}
	if err := r.hook("orders-db")(context.Background(), msg); err != nil {
		t.Fatal(err)
	}
	r.shutdown()

	events := m.snapshot()
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	raw, err := json.Marshal(events)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{bodyValue, headerValue} {
		if strings.Contains(string(raw), secret) {
			t.Fatalf("event contains message value %q: %s", secret, raw)
		}
	}
	if !strings.Contains(string(raw), `"card"`) {
		t.Fatal("event does not carry the schema field name; the schema facet was not built, so this check proves little")
	}
}

// A message whose write fails is not delivered, so it produces no OpenLineage event (R4). The control
// case runs the same path with a write that succeeds, so the zero above cannot come from a broken harness.
func TestUndeliveredMessageProducesNoEvent(t *testing.T) {
	for _, tc := range []struct {
		name      string
		write     func(context.Context, *engine.Message) error
		wantEvent int
	}{
		{"write fails", func(context.Context, *engine.Message) error { return errors.New("sink down") }, 0},
		{"write succeeds", func(context.Context, *engine.Message) error { return nil }, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newMarquezMock(t)
			r := newTestRouter(t)
			r.configure("ingest", olRouteSpec(m.srv.URL, "orders-db"))

			in := engine.NewChannel("undelivered", 1)
			sink := &channelSink{name: "orders-db", in: in, write: tc.write, onDelivered: r.hook("orders-db")}
			sink.deliver(context.Background(), deliveredMsg("ingest", "corr-undelivered", ""))
			r.shutdown()

			if n := len(m.snapshot()); n != tc.wantEvent {
				t.Fatalf("events = %d, want %d", n, tc.wantEvent)
			}
		})
	}
}

// R11 through the router: with no dead-letter sink, a failing export is dropped and the route keeps delivering.
func TestFailedExportDoesNotStopDeliveryWithoutDeadLetter(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close() // a closed endpoint: every export fails

	r := newTestRouter(t)
	r.configure("ingest", olRouteSpec(url, "orders-db"))

	var written int
	sink := &channelSink{name: "orders-db", in: engine.NewChannel("closed", 1), onDelivered: r.hook("orders-db"),
		write: func(context.Context, *engine.Message) error { written++; return nil }}
	for i := 0; i < 3; i++ {
		sink.deliver(context.Background(), deliveredMsg("ingest", fmt.Sprintf("corr-closed-%d", i), ""))
	}
	r.shutdown()

	if written != 3 {
		t.Fatalf("written = %d, want 3: a failing export stopped delivery", written)
	}
}

// R9: an export endpoint that never answers does not hold back delivery. Every message is written, and the
// writes finish within a fixed bound, with OpenLineage on and off.
func TestNonRespondingExportDoesNotDelayDelivery(t *testing.T) {
	const n = 200
	const bound = 2 * time.Second

	run := func(t *testing.T, withExport bool) time.Duration {
		release := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			<-release // never answers until the test ends
		}))
		t.Cleanup(srv.Close)
		t.Cleanup(func() { close(release) }) // runs before srv.Close, so the handler can return

		r := newTestRouter(t)
		if withExport {
			r.configure("ingest", olRouteSpec(srv.URL, "orders-db"))
		}
		var written int
		var onDelivered func(context.Context, *engine.Message) error
		if withExport {
			onDelivered = r.hook("orders-db")
		}
		sink := &channelSink{name: "orders-db", in: engine.NewChannel("slow", 1), onDelivered: onDelivered,
			write: func(context.Context, *engine.Message) error { written++; return nil }}

		start := time.Now()
		for i := 0; i < n; i++ {
			sink.deliver(context.Background(), deliveredMsg("ingest", fmt.Sprintf("corr-%d", i), ""))
		}
		elapsed := time.Since(start)
		if written != n {
			t.Fatalf("written = %d, want %d", written, n)
		}
		return elapsed
	}

	base := run(t, false)
	with := run(t, true)
	if with > bound {
		t.Fatalf("delivery with a non-responding export took %v, want under %v (without export: %v)", with, bound, base)
	}
}

// R13: the job namespace follows DIMD_INSTANCE_ID, so two instances of the same route can be told apart.
// Unset, the namespace is the documented default.
func TestJobNamespaceFollowsInstanceID(t *testing.T) {
	export := func(t *testing.T, instanceID string, set bool) string {
		if set {
			t.Setenv(InstanceIDEnv, instanceID)
		} else {
			t.Setenv(InstanceIDEnv, "")
			os.Unsetenv(InstanceIDEnv)
		}
		m := newMarquezMock(t)
		r := newTestRouter(t) // reads DIMD_INSTANCE_ID when it is created
		r.configure("ingest", olRouteSpec(m.srv.URL, "orders-db"))
		_ = r.hook("orders-db")(context.Background(), deliveredMsg("ingest", "corr-ns", ""))
		r.shutdown()
		events := m.snapshot()
		if len(events) != 1 || events[0].Job == nil {
			t.Fatalf("events = %d, want 1 with a job", len(events))
		}
		return events[0].Job.Namespace
	}

	a := export(t, "orders-eu-1", true)
	b := export(t, "orders-us-1", true)
	if a != "orders-eu-1" || b != "orders-us-1" {
		t.Fatalf("namespaces = %q, %q; want the instance IDs", a, b)
	}
	if a == b {
		t.Fatal("two instances produced the same namespace; they cannot be told apart")
	}
	if d := export(t, "", false); d != defaultOpenLineageNamespace {
		t.Fatalf("unset namespace = %q, want %q", d, defaultOpenLineageNamespace)
	}
}
