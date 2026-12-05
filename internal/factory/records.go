package factory

import (
	"context"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
)

// Record is one delivered message kept for a route that declares a records block.
type Record struct {
	FunctionHash    string // the last registry function that changed the body, or "" for none
	Route           string
	Schema          string // the route's first contract ID, or "" when it declares none
	RecordID        string // the correlation ID: stable for one version of a source record
	RouteVersion    string
	ContractVersion string
	Headers         map[string]interface{}
	Body            interface{}
	IngestedAt      time.Time
	ExpiresAt       time.Time
}

// RecordWriter stores one record. The daemon supplies it from the instance database.
type RecordWriter func(ctx context.Context, rec Record) error

type recordsKey struct{}

// WithRecords returns a context carrying the record writer. A build without one keeps no records,
// even for routes that declare a records block: the store is an instance-database feature.
func WithRecords(ctx context.Context, w RecordWriter) context.Context {
	return context.WithValue(ctx, recordsKey{}, w)
}

func recordsFrom(ctx context.Context) RecordWriter {
	w, _ := ctx.Value(recordsKey{}).(RecordWriter)
	return w
}

// recordPolicy is one route's retention window and schema.
type recordPolicy struct {
	days   int
	schema string
}

func recordPolicies(cfg *config.RouteConfig) map[string]recordPolicy {
	out := map[string]recordPolicy{}
	for name, route := range cfg.Routes {
		if route.Records == nil {
			continue
		}
		p := recordPolicy{days: route.Records.RetentionDays}
		if len(route.Contracts) > 0 {
			p.schema = route.Contracts[0].ID
		}
		out[name] = p
	}
	return out
}

// attachRecorder makes a channel sink keep each delivered message of a records-enabled route. It
// does nothing when the build has no record writer or no route opts in.
func attachRecorder(ctx context.Context, sink SinkAdapter, cfg *config.RouteConfig) {
	write := recordsFrom(ctx)
	policies := recordPolicies(cfg)
	if write == nil || len(policies) == 0 {
		return
	}
	keep := func(ctx context.Context, msg *engine.Message) error {
		p, ok := policies[msg.Metadata.Route]
		if !ok {
			return nil
		}
		ingested := msg.Metadata.IngestedAt
		if ingested.IsZero() {
			ingested = time.Now()
		}
		ingested = ingested.UTC()
		return write(ctx, Record{
			Route:           msg.Metadata.Route,
			Schema:          p.schema,
			RecordID:        msg.Metadata.CorrelationID,
			RouteVersion:    msg.Metadata.RouteVersion,
			ContractVersion: msg.Metadata.ContractVersion,
			FunctionHash:    msg.Metadata.FunctionHash,
			Headers:         msg.Headers,
			Body:            msg.Body,
			IngestedAt:      ingested,
			ExpiresAt:       ingested.Add(time.Duration(p.days) * 24 * time.Hour),
		})
	}
	// Each sink kind has its own delivery path; both report a delivered message to keep.
	switch s := sink.(type) {
	case *channelSink:
		s.onDelivered = keep
	case *FileSinkAdapter:
		s.sink.OnWritten(keep)
	}
}
