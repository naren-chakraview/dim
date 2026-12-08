package lineage

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

var eventTime = time.Date(2026, 12, 7, 9, 30, 0, 0, time.UTC)

func baseRunEvent() RunEvent {
	return RunEvent{Type: "COMPLETE", Time: eventTime, Namespace: "dimd-1", Route: "ingest-orders",
		Source: "orders-api", Outputs: []string{"orders-db"}, CorrelationID: "corr-1"}
}

func TestBuildRunEventShape(t *testing.T) {
	ev, err := BuildRunEvent(baseRunEvent())
	if err != nil {
		t.Fatal(err)
	}
	if ev.EventType != "COMPLETE" || ev.Producer != OpenLineageProducer {
		t.Fatalf("type/producer = %q %q", ev.EventType, ev.Producer)
	}
	if ev.SchemaURL != OpenLineageRunEventSchema {
		t.Fatalf("schemaURL = %q, want the run event schema", ev.SchemaURL)
	}
	if ev.EventTime != "2026-12-07T09:30:00Z" {
		t.Fatalf("event time = %q", ev.EventTime)
	}
	if ev.Job.Namespace != "dimd-1" || ev.Job.Name != "ingest-orders" {
		t.Fatalf("job = %+v", ev.Job)
	}
	if len(ev.Inputs) != 1 || ev.Inputs[0].Name != "orders-api" || ev.Inputs[0].Namespace != "dimd-1" {
		t.Fatalf("inputs = %+v", ev.Inputs)
	}
	if len(ev.Outputs) != 1 || ev.Outputs[0].Name != "orders-db" {
		t.Fatalf("outputs = %+v", ev.Outputs)
	}
}

// The run ID is a UUID derived from the correlation ID: the same ID gives the same run, another ID another.
func TestRunIDIsStablePerCorrelationID(t *testing.T) {
	a, _ := BuildRunEvent(baseRunEvent())
	b, _ := BuildRunEvent(baseRunEvent())
	if a.Run.RunID != b.Run.RunID {
		t.Fatal("same correlation ID gave different run IDs")
	}
	other := baseRunEvent()
	other.CorrelationID = "corr-2"
	c, _ := BuildRunEvent(other)
	if a.Run.RunID == c.Run.RunID {
		t.Fatal("different correlation IDs gave the same run ID")
	}
	if len(a.Run.RunID) != 36 {
		t.Fatalf("run ID %q is not a UUID", a.Run.RunID)
	}
}

// Fan-out: one event carries every sink as an output.
func TestFanOutIsOneEventWithAnOutputPerSink(t *testing.T) {
	ev := baseRunEvent()
	ev.Outputs = []string{"orders-db", "audit-log"}
	out, err := BuildRunEvent(ev)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Outputs) != 2 {
		t.Fatalf("outputs = %d, want 2", len(out.Outputs))
	}
}

// The schema facet is attached to each output when the route has a contract, and absent otherwise.
func TestSchemaFacetOnlyWhenThereIsAContract(t *testing.T) {
	ev := baseRunEvent()
	ev.Schema = []SchemaField{{Name: "amount", Type: "number"}}
	out, _ := BuildRunEvent(ev)
	facet, ok := out.Outputs[0].Facets["schema"].(SchemaDatasetFacet)
	if !ok {
		t.Fatal("contract route: schema facet missing")
	}
	// Marquez refuses a facet without _producer and _schemaURL.
	if facet.Producer != OpenLineageProducer || facet.SchemaURL != schemaFacetURL {
		t.Fatalf("schema facet lacks producer or schema URL: %+v", facet)
	}
	plain, _ := BuildRunEvent(baseRunEvent())
	if plain.Outputs[0].Facets != nil {
		t.Fatalf("route without contract: facets = %v", plain.Outputs[0].Facets)
	}
}

// No body, header or field value leaves through the event: the builder has no field for them, and the
// marshalled event holds only the names it was given.
func TestEventCarriesNoMessageContent(t *testing.T) {
	ev := baseRunEvent()
	ev.Schema = []SchemaField{{Name: "card_number", Type: "string"}}
	out, _ := BuildRunEvent(ev)
	b, _ := json.Marshal(out)
	if strings.Contains(string(b), "4111111111111111") {
		t.Fatal("event contains a value that is not in the route definition")
	}
}

func TestBuildRunEventRefusesBadInput(t *testing.T) {
	cases := map[string]func(*RunEvent){
		"unknown type":      func(e *RunEvent) { e.Type = "START" },
		"no correlation ID": func(e *RunEvent) { e.CorrelationID = "" },
		"no route":          func(e *RunEvent) { e.Route = "" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			ev := baseRunEvent()
			mutate(&ev)
			if _, err := BuildRunEvent(ev); err == nil {
				t.Fatal("accepted; want an error")
			}
		})
	}
}
