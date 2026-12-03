package factory

import (
	"context"
	"fmt"
	"log"
	"sort"

	"github.com/naren-chakraview/dim/internal/adapters"
	"github.com/naren-chakraview/dim/internal/adapters/amqp"
	"github.com/naren-chakraview/dim/internal/adapters/database"
	"github.com/naren-chakraview/dim/internal/adapters/file"
	"github.com/naren-chakraview/dim/internal/adapters/http"
	"github.com/naren-chakraview/dim/internal/adapters/kafka"
	"github.com/naren-chakraview/dim/internal/adapters/s3"
	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
	"github.com/naren-chakraview/dim/internal/secrets"
)

// sinkBuilder constructs the adapter for one sink type. It reads messages from in
// (for the file sink, the adapter reads the channel itself; the others are driven by
// a channelSink bridge). defaultPath is the file path used when the config has none.
type sinkBuilder func(ctx context.Context, name string, spec config.SinkSpec, in *engine.Channel, defaultPath, domain string, resolver *secrets.Resolver) (SinkAdapter, error)

// sinkBuilders is the single registry of sink types dim can build. The schema's sink
// type enum must list exactly these keys; a test enforces it.
var sinkBuilders = map[string]sinkBuilder{
	"file":     buildFileSink,
	"http":     buildHTTPSink,
	"kafka":    buildKafkaSink,
	"database": buildDatabaseSink,
	"s3":       buildS3Sink,
	"amqp":     buildAMQPSink,
}

// BuildableSinkTypes returns the sink types the factory can build, sorted.
func BuildableSinkTypes() []string {
	types := make([]string, 0, len(sinkBuilders))
	for t := range sinkBuilders {
		types = append(types, t)
	}
	sort.Strings(types)
	return types
}

// ValidateSinkTypes rejects a config that names a sink type the factory cannot build.
// It runs at config load, before any source binds a port, so the error comes at
// startup instead of on the first message.
func ValidateSinkTypes(cfg *config.RouteConfig) error {
	names := make([]string, 0, len(cfg.Sinks))
	for name := range cfg.Sinks {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		typ := cfg.Sinks[name].Type
		if _, ok := sinkBuilders[typ]; !ok {
			return fmt.Errorf("sink %q has type %q, which dim cannot build (buildable types: %v)", name, typ, BuildableSinkTypes())
		}
	}
	return nil
}

// sinkDomains returns the domain of each sink: the domain of the routes that bind it
// (the output sink binds every route; an error sink binds the routes whose error_path
// targets it). A sink bound by routes in different domains gets "", so any secret it
// references fails closed instead of resolving in the wrong domain.
func sinkDomains(cfg *config.RouteConfig) map[string]string {
	seen := make(map[string]map[string]bool)
	bind := func(sink, domain string) {
		if seen[sink] == nil {
			seen[sink] = make(map[string]bool)
		}
		seen[sink][domain] = true
	}
	for _, route := range cfg.Routes {
		bind("output", route.Domain)
		if route.ErrorPath != nil {
			bind(route.ErrorPath.Target, route.Domain)
		}
	}
	out := make(map[string]string, len(seen))
	for sink, domains := range seen {
		if len(domains) == 1 {
			for d := range domains {
				out[sink] = d
			}
		} else {
			out[sink] = ""
		}
	}
	return out
}

// buildSinkAdapter creates the adapter for one configured sink, from its declared type.
func buildSinkAdapter(ctx context.Context, name string, spec config.SinkSpec, in *engine.Channel, defaultPath, domain string, resolver *secrets.Resolver) (SinkAdapter, error) {
	build, ok := sinkBuilders[spec.Type]
	if !ok {
		return nil, fmt.Errorf("sink %q has type %q, which dim cannot build (buildable types: %v)", name, spec.Type, BuildableSinkTypes())
	}
	return build(ctx, name, spec, in, defaultPath, domain, resolver)
}

// resolveSecret resolves ${SECRET:...} references in one sink config value, in the
// sink's domain. Plain values pass through unchanged.
func resolveSecret(name, field, value, domain string, resolver *secrets.Resolver) (string, error) {
	resolved, err := secrets.ResolveScoped(resolver, domain, value)
	if err != nil {
		return "", fmt.Errorf("sink %q: %s: %w", name, field, err)
	}
	return resolved, nil
}

// resultErr returns the first failed result's error, or nil when every message landed.
func resultErr(results []adapters.Result) error {
	for _, r := range results {
		if !r.Success {
			if r.Error != nil {
				return r.Error
			}
			return fmt.Errorf("sink reported failure without an error")
		}
	}
	return nil
}

func buildFileSink(_ context.Context, name string, spec config.SinkSpec, in *engine.Channel, defaultPath, _ string, _ *secrets.Resolver) (SinkAdapter, error) {
	path := spec.Path
	if path == "" {
		path = defaultPath
	}
	sink, err := file.NewFileSink(path, in)
	if err != nil {
		return nil, fmt.Errorf("sink %q: %w", name, err)
	}
	return &FileSinkAdapter{sink: sink}, nil
}

func buildHTTPSink(_ context.Context, name string, spec config.SinkSpec, in *engine.Channel, _, domain string, resolver *secrets.Resolver) (SinkAdapter, error) {
	url, err := resolveSecret(name, "url", spec.URL, domain, resolver)
	if err != nil {
		return nil, err
	}
	sink, err := http.NewHTTPSink(&http.HTTPSinkConfig{
		URL:     url,
		Timeout: intOpt(spec.Extra, "timeout_ms", 0),
	})
	if err != nil {
		return nil, fmt.Errorf("sink %q: %w", name, err)
	}
	return &channelSink{name: name, in: in, write: func(ctx context.Context, msg *engine.Message) error {
		return resultErr(sink.Write(ctx, []*engine.Message{msg}))
	}, close: sink.Close}, nil
}

func buildKafkaSink(_ context.Context, name string, spec config.SinkSpec, in *engine.Channel, _, domain string, resolver *secrets.Resolver) (SinkAdapter, error) {
	x := spec.Extra
	topic, err := resolveSecret(name, "topic", stringOpt(x, "topic", ""), domain, resolver)
	if err != nil {
		return nil, err
	}
	brokers := stringListOpt(x, "brokers")
	for i, b := range brokers {
		if brokers[i], err = resolveSecret(name, "brokers", b, domain, resolver); err != nil {
			return nil, err
		}
	}
	sink, err := kafka.NewKafkaSinkWithConfig(kafka.SinkConfig{
		Brokers:     brokers,
		Topic:       topic,
		Compression: stringOpt(x, "compression", ""),
		Acks:        stringOpt(x, "acks", ""),
		Timeout:     durationOpt(x, "timeout", 0),
		MaxAttempts: intOpt(x, "max_attempts", 0),
	})
	if err != nil {
		return nil, fmt.Errorf("sink %q: %w", name, err)
	}
	return &channelSink{name: name, in: in, write: func(ctx context.Context, msg *engine.Message) error {
		return resultErr(sink.Write(ctx, msg))
	}, close: sink.Close}, nil
}

func buildDatabaseSink(_ context.Context, name string, spec config.SinkSpec, in *engine.Channel, _, domain string, resolver *secrets.Resolver) (SinkAdapter, error) {
	x := spec.Extra
	dsn, err := resolveSecret(name, "dsn", stringOpt(x, "dsn", ""), domain, resolver)
	if err != nil {
		return nil, err
	}
	sink, err := database.NewDatabaseSink(&database.SinkConfig{
		Driver:          stringOpt(x, "driver", ""),
		DSN:             dsn,
		Table:           stringOpt(x, "table", ""),
		InsertColumns:   stringListOpt(x, "insert_columns"),
		BatchSize:       intOpt(x, "batch_size", 0),
		TimeoutSec:      intOpt(x, "timeout_sec", 0),
		FlushIntervalMs: intOpt(x, "flush_interval_ms", 0),
	})
	if err != nil {
		return nil, fmt.Errorf("sink %q: %w", name, err)
	}
	return &channelSink{name: name, in: in, write: sink.Send, close: sink.Close}, nil
}

func buildS3Sink(_ context.Context, name string, spec config.SinkSpec, in *engine.Channel, _, domain string, resolver *secrets.Resolver) (SinkAdapter, error) {
	x := spec.Extra
	var err error
	cfg := s3.SinkConfig{Endpoint: stringOpt(x, "endpoint", "")}
	if cfg.Bucket, err = resolveSecret(name, "bucket", stringOpt(x, "bucket", ""), domain, resolver); err != nil {
		return nil, err
	}
	if cfg.Prefix, err = resolveSecret(name, "prefix", stringOpt(x, "prefix", ""), domain, resolver); err != nil {
		return nil, err
	}
	if cfg.Region, err = resolveSecret(name, "region", stringOpt(x, "region", ""), domain, resolver); err != nil {
		return nil, err
	}
	sink, err := s3.NewS3Sink(cfg)
	if err != nil {
		return nil, fmt.Errorf("sink %q: %w", name, err)
	}
	return &channelSink{name: name, in: in, write: func(ctx context.Context, msg *engine.Message) error {
		return resultErr(sink.Write(ctx, msg))
	}, close: sink.Close}, nil
}

func buildAMQPSink(_ context.Context, name string, spec config.SinkSpec, in *engine.Channel, _, domain string, resolver *secrets.Resolver) (SinkAdapter, error) {
	x := spec.Extra
	url, err := resolveSecret(name, "url", spec.URL, domain, resolver)
	if err != nil {
		return nil, err
	}
	sink, err := amqp.NewAMQPSinkWithConfig(amqp.SinkConfig{
		URL:          url,
		ExchangeName: stringOpt(x, "exchange", ""),
		ExchangeType: stringOpt(x, "exchange_type", ""),
		RoutingKey:   stringOpt(x, "routing_key", ""),
	})
	if err != nil {
		return nil, fmt.Errorf("sink %q: %w", name, err)
	}
	return &channelSink{name: name, in: in, write: func(ctx context.Context, msg *engine.Message) error {
		return resultErr(sink.Write(ctx, msg))
	}, close: sink.Close}, nil
}

// channelSink drives a sink that does not read a channel itself: it receives each
// message from its input channel and writes it. A failed write is logged; retries
// and the error path for sinks belong to later milestones (M7.1).
type channelSink struct {
	name  string
	in    *engine.Channel
	write func(context.Context, *engine.Message) error
	close func() error
}

func (c *channelSink) Start(ctx context.Context) error {
	for {
		msg, err := c.in.Recv(ctx)
		if err != nil || msg == nil {
			// Context cancelled (shutdown) or channel closed.
			return nil
		}
		if err := c.write(ctx, msg); err != nil {
			log.Printf("[ERROR] sink %q: write failed (correlation_id=%s): %v", c.name, msg.Metadata.CorrelationID, err)
		}
	}
}

func (c *channelSink) Stop() error {
	if c.close == nil {
		return nil
	}
	return c.close()
}
