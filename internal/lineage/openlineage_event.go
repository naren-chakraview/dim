package lineage

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// OpenLineageProducer identifies this software in every event.
const OpenLineageProducer = "https://github.com/naren-chakraview/dim"

// OpenLineageRunEventSchema is the OpenLineage run event schema every event follows. Marquez requires it.
const OpenLineageRunEventSchema = "https://openlineage.io/spec/2-0-2/OpenLineage.json#/$defs/RunEvent"

// schemaFacetURL is the schema dataset facet's definition. Marquez requires it on the facet.
const schemaFacetURL = "https://openlineage.io/spec/facets/1-1-1/SchemaDatasetFacet.json#/$defs/SchemaDatasetFacet"

// RunEvent describes one delivered (COMPLETE) or failed (FAIL) message. It carries names and schema
// field definitions only: no message body, header or field value.
type RunEvent struct {
	Type          string        // "COMPLETE" or "FAIL"
	Time          time.Time     // when the event happened
	Namespace     string        // the instance identifier; names the job's namespace
	Route         string        // the route name: the job's name
	Source        string        // the route's source name: the input dataset
	Outputs       []string      // the sinks the message was delivered to (or the error sink for FAIL)
	Schema        []SchemaField // the route's contract fields, nil when it has none
	CorrelationID string        // the message's correlation ID; the run ID is derived from it
}

// runIDNamespace scopes the run IDs derived from correlation IDs: UUIDv5 over a fixed namespace, so the
// same correlation ID always yields the same run ID, on any instance.
var runIDNamespace = uuid.NewSHA1(uuid.NameSpaceURL, []byte("https://github.com/naren-chakraview/dim/openlineage/run"))

// RunIDFor is the run ID for a correlation ID. A redelivery of the same message gets the same run ID.
func RunIDFor(correlationID string) string {
	return uuid.NewSHA1(runIDNamespace, []byte(correlationID)).String()
}

// BuildRunEvent builds the OpenLineage event for a message. It is pure: no I/O, no clock beyond the Time
// it is given.
func BuildRunEvent(ev RunEvent) (*OpenLineageEvent, error) {
	if ev.Type != "COMPLETE" && ev.Type != "FAIL" {
		return nil, fmt.Errorf("run event type must be COMPLETE or FAIL, got %q", ev.Type)
	}
	if ev.CorrelationID == "" {
		return nil, fmt.Errorf("run event needs a correlation ID")
	}
	if ev.Route == "" {
		return nil, fmt.Errorf("run event needs a route name")
	}

	out := &OpenLineageEvent{
		EventType: ev.Type,
		EventTime: ev.Time.UTC().Format(time.RFC3339Nano),
		SchemaURL: OpenLineageRunEventSchema,
		Producer:  OpenLineageProducer,
		Run:       &Run{RunID: RunIDFor(ev.CorrelationID)},
		Job:       &Job{Namespace: ev.Namespace, Name: ev.Route},
	}
	if ev.Source != "" {
		out.Inputs = []Dataset{{Namespace: ev.Namespace, Name: ev.Source}}
	}
	var schemaFacet map[string]interface{}
	if len(ev.Schema) > 0 {
		schemaFacet = map[string]interface{}{"schema": SchemaDatasetFacet{
			Producer: OpenLineageProducer, SchemaURL: schemaFacetURL, Fields: ev.Schema,
		}}
	}
	for _, sink := range ev.Outputs {
		out.Outputs = append(out.Outputs, Dataset{Namespace: ev.Namespace, Name: sink, Facets: schemaFacet})
	}
	return out, nil
}
