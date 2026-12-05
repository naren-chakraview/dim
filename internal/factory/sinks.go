package factory

import (
	"context"
	"errors"
	"fmt"
	"github.com/naren-chakraview/dim/internal/adapters/csvfile"
	"log"
	"sort"
	"sync"
	"time"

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
	"csv":      buildCSVSink,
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
		if typ == "http" {
			if err := checkHTTPSinkOptions(name, cfg.Sinks[name]); err != nil {
				return err
			}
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
		if len(route.Sinks) == 0 {
			bind(outputSinkName, route.Domain)
		}
		for _, sink := range route.Sinks {
			bind(sink, route.Domain)
		}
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
// dl receives messages whose delivery failed for good; a nil dl means failures are only
// logged, which is for tests that do not exercise the error path.
func buildSinkAdapter(ctx context.Context, name string, spec config.SinkSpec, in *engine.Channel, defaultPath, domain string, resolver *secrets.Resolver, dl *deadLetters) (SinkAdapter, error) {
	build, ok := sinkBuilders[spec.Type]
	if !ok {
		return nil, fmt.Errorf("sink %q has type %q, which dim cannot build (buildable types: %v)", name, spec.Type, BuildableSinkTypes())
	}
	adapter, err := build(ctx, name, spec, in, defaultPath, domain, resolver)
	if err != nil {
		return nil, err
	}
	if bridge, ok := adapter.(*channelSink); ok {
		bridge.dl = dl
	}
	return adapter, nil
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

// deliveryError is a failed delivery together with how many attempts the sink made.
type deliveryError struct {
	attempts int
	err      error
}

func (d *deliveryError) Error() string { return d.err.Error() }
func (d *deliveryError) Unwrap() error { return d.err }

// resultErr returns the first failed result as a deliveryError, or nil when every message landed.
func resultErr(results []adapters.Result) error {
	for _, r := range results {
		if !r.Success {
			err := r.Error
			if err == nil {
				err = fmt.Errorf("sink reported failure without an error")
			}
			return &deliveryError{attempts: r.Attempts, err: err}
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
	opts, ref, err := parseHTTPSinkOptions(name, spec, func(field, value string) (string, error) {
		return resolveSecret(name, field, value, domain, resolver)
	})
	if err != nil {
		return nil, err
	}
	if ref != nil {
		if opts.Tokens, err = buildBrokerTokens(name, ref, domain, resolver); err != nil {
			return nil, err
		}
	}
	sink, err := http.NewHTTPSink(opts)
	if err != nil {
		return nil, fmt.Errorf("sink %q: %w", name, err)
	}
	return &channelSink{name: name, in: in, write: func(ctx context.Context, msg *engine.Message) error {
		return resultErr(sink.Write(ctx, []*engine.Message{msg}))
	}, close: sink.Close}, nil
}

// checkHTTPSinkOptions validates an HTTP sink's options without resolving secrets. It runs
// at load, so a bad option is reported by dimd validate rather than at daemon start.
func checkHTTPSinkOptions(name string, spec config.SinkSpec) error {
	opts, _, err := parseHTTPSinkOptions(name, spec, func(_, value string) (string, error) { return value, nil })
	if err != nil {
		return err
	}
	// Constructing the sink checks the method, URL and retry policy. It makes no request.
	if _, err := http.NewHTTPSink(opts); err != nil {
		return fmt.Errorf("sink %q: %w", name, err)
	}
	return nil
}

// parseHTTPSinkOptions reads an HTTP sink's options. resolve turns each secret-capable value
// into its final form: a real resolver at build time, the identity at validation time.
// A malformed option is an error, never ignored: a dropped auth block would send unauthenticated.
func parseHTTPSinkOptions(name string, spec config.SinkSpec, resolve func(field, value string) (string, error)) (*http.HTTPSinkConfig, *brokerRef, error) {
	x := spec.Extra
	url, err := resolve("url", spec.URL)
	if err != nil {
		return nil, nil, err
	}

	headers := make(map[string]string)
	if raw, present := x["headers"]; present {
		m, ok := raw.(map[string]interface{})
		if !ok {
			return nil, nil, fmt.Errorf("sink %q: headers must be a map of header name to value", name)
		}
		for k, v := range m {
			str, ok := v.(string)
			if !ok {
				return nil, nil, fmt.Errorf("sink %q: header %q must be a string", name, k)
			}
			if headers[k], err = resolve("headers."+k, str); err != nil {
				return nil, nil, err
			}
		}
	}

	bearer := ""
	var ref *brokerRef
	if raw, present := x["auth"]; present {
		auth, ok := raw.(map[string]interface{})
		if !ok {
			return nil, nil, fmt.Errorf("sink %q: auth must be an object, for example auth: {bearer: ${SECRET:...}}", name)
		}
		if ref, err = brokerRefFrom(name, auth); err != nil {
			return nil, nil, err
		}
		if ref == nil {
			if bearer, err = resolve("auth.bearer", stringOpt(auth, "bearer", "")); err != nil {
				return nil, nil, err
			}
		}
	}

	// An explicit max_attempts must be a real count; only an absent key takes the default.
	if _, present := x["max_attempts"]; present && intOpt(x, "max_attempts", 0) < 1 {
		return nil, nil, fmt.Errorf("sink %q: max_attempts must be at least 1", name)
	}

	return &http.HTTPSinkConfig{
		URL:         url,
		Timeout:     intOpt(x, "timeout_ms", 0),
		Method:      stringOpt(x, "method", ""),
		Headers:     headers,
		BearerToken: bearer,
		Retry: http.RetryPolicy{
			MaxAttempts:    intOpt(x, "max_attempts", 0),
			InitialBackoff: time.Duration(intOpt(x, "initial_backoff_ms", 0)) * time.Millisecond,
			MaxBackoff:     time.Duration(intOpt(x, "max_backoff_ms", 0)) * time.Millisecond,
		},
	}, ref, nil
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

// buildCSVSink writes each message as a row of a CSV file. The file is the sink's path (or the default
// path), and its columns are set as the csvfile package describes.
func buildCSVSink(_ context.Context, name string, spec config.SinkSpec, in *engine.Channel, defaultPath, _ string, _ *secrets.Resolver) (SinkAdapter, error) {
	path := spec.Path
	if path == "" {
		path = defaultPath
	}
	sink, err := csvfile.NewSink(path)
	if err != nil {
		return nil, fmt.Errorf("sink %q: %w", name, err)
	}
	return &channelSink{name: name, in: in, write: sink.Write, close: sink.Close}, nil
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
// message from its input channel and writes it. A delivery that fails for good (the sink
// has already retried it under its policy) is sent to its route's error path as a
// dead-letter envelope, so no message is dropped silently (M7.1).
type channelSink struct {
	name  string
	in    *engine.Channel
	write func(context.Context, *engine.Message) error
	close func() error
	dl    *deadLetters
	// onDelivered, when set, runs after each successful write (the record store, M8.6). Its error
	// is logged, not failed: the message was delivered, and only its record was not kept.
	onDelivered func(context.Context, *engine.Message) error

	mu       sync.Mutex
	stopRecv context.CancelFunc // stops receiving; the loop then delivers what is queued
	stopped  chan struct{}      // closed when the loop has returned
}

func (c *channelSink) Start(ctx context.Context) error {
	recvCtx, cancel := context.WithCancel(ctx)
	stopped := make(chan struct{})
	c.mu.Lock()
	c.stopRecv, c.stopped = cancel, stopped
	c.mu.Unlock()
	defer close(stopped)
	for {
		msg, err := c.in.Recv(recvCtx)
		if err != nil || msg == nil {
			// Receiving stopped: a drain, or shutdown. A drain delivers what is queued; a
			// cancelled context means shutdown is abandoning the queue.
			if ctx.Err() == nil {
				for m := c.in.TryRecv(); m != nil; m = c.in.TryRecv() {
					c.deliver(ctx, m)
				}
			}
			return nil
		}
		c.deliver(ctx, msg)
	}
}

// deliver writes one message, and routes it to the dead-letter path if the write fails for good.
func (c *channelSink) deliver(ctx context.Context, msg *engine.Message) {
	if err := c.write(ctx, msg); err != nil {
		// A sink that retries reports its count. Any other sink made one attempt: the write.
		attempts := 1
		var de *deliveryError
		if errors.As(err, &de) && de.attempts > 0 {
			attempts = de.attempts
		}
		log.Printf("[ERROR] sink %q: delivery failed after %d attempt(s) (correlation_id=%s): %v", c.name, attempts, msg.Metadata.CorrelationID, err)
		if c.dl != nil {
			c.dl.route(ctx, c.name, msg, err, attempts)
		}
		return
	}
	if c.onDelivered != nil {
		if err := c.onDelivered(ctx, msg); err != nil {
			log.Printf("[ERROR] sink %q: record not kept (correlation_id=%s): %v", c.name, msg.Metadata.CorrelationID, err)
		}
	}
}

// Drain stops the sink taking new messages, delivers what is queued, and returns when that is
// done or when ctx ends first.
func (c *channelSink) Drain(ctx context.Context) error {
	c.mu.Lock()
	cancel, stopped := c.stopRecv, c.stopped
	c.mu.Unlock()
	if cancel == nil {
		return nil // never started
	}
	cancel()
	select {
	case <-stopped:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (c *channelSink) Stop() error {
	if c.close == nil {
		return nil
	}
	return c.close()
}
