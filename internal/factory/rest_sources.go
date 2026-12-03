package factory

import (
	"fmt"
	"sort"
	"time"

	"github.com/naren-chakraview/dim/internal/adapters/http"
	restsrc "github.com/naren-chakraview/dim/internal/adapters/rest"
	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/secrets"
)

// resolveSourceSecret resolves one ${SECRET:...} reference for a source, in the route's domain.
// The error names the source, not a sink.
func resolveSourceSecret(name, field, value, domain string, resolver *secrets.Resolver) (string, error) {
	resolved, err := secrets.ResolveScoped(resolver, domain, value)
	if err != nil {
		return "", fmt.Errorf("source %q: %s: %w", name, field, err)
	}
	return resolved, nil
}

// parseRESTSourceOptions reads a REST source's options. resolve turns each secret-capable
// value into its final form: the resolver at build time, the identity at validation time.
// The bearer token is read from the source's auth block, like the other outbound auth.
func parseRESTSourceOptions(name string, spec config.SourceSpec, resolve func(field, value string) (string, error)) (restsrc.Config, *brokerRef, error) {
	x := spec.Extra
	var cfg restsrc.Config
	var ref *brokerRef
	var err error

	if cfg.URL, err = resolve("url", spec.URL); err != nil {
		return cfg, nil, err
	}
	if cfg.Headers, err = stringMapOpt(name, "headers", x, resolve); err != nil {
		return cfg, nil, err
	}
	if cfg.Query, err = stringMapOpt(name, "query", x, resolve); err != nil {
		return cfg, nil, err
	}
	if raw, present := spec.Auth.(map[string]interface{}); present {
		if ref, err = brokerRefFrom(name, raw); err != nil {
			return cfg, nil, err
		}
		if ref == nil {
			if cfg.BearerToken, err = resolve("auth.bearer", stringOpt(raw, "bearer", "")); err != nil {
				return cfg, nil, err
			}
		}
	} else if spec.Auth != nil {
		return cfg, nil, fmt.Errorf("source %q: auth must be an object, for example auth: {bearer: ${SECRET:...}}", name)
	}

	cfg.Interval = time.Duration(intOpt(x, "interval_ms", 0)) * time.Millisecond
	cfg.Timeout = time.Duration(intOpt(x, "timeout_ms", 0)) * time.Millisecond
	cfg.RecordsPath = stringOpt(x, "records", "")
	cfg.IDField = stringOpt(x, "id_field", "")
	cfg.ModifiedField = stringOpt(x, "modified_field", "")
	cfg.ModifiedParam = stringOpt(x, "modified_param", "")
	cfg.ModifiedHeader = stringOpt(x, "modified_header", "")
	cfg.ModifiedFormat = stringOpt(x, "modified_format", "")
	cfg.ModifiedOverlap = time.Duration(intOpt(x, "modified_overlap_ms", 0)) * time.Millisecond
	cfg.StartFrom = stringOpt(x, "start_from", "")
	if _, present := x["checkpoint"]; present {
		return cfg, nil, fmt.Errorf("source %q: checkpoint is no longer configurable: the cursor is kept in the instance database (DIM_DATABASE_URL)", name)
	}
	cfg.MaxPages = intOpt(x, "max_pages", 0)

	if raw, present := x["pagination"].(map[string]interface{}); present {
		cfg.Pagination = restsrc.Pagination{
			Mode:          stringOpt(raw, "mode", ""),
			NextField:     stringOpt(raw, "next_field", ""),
			CursorParam:   stringOpt(raw, "cursor_param", ""),
			PageParam:     stringOpt(raw, "page_param", ""),
			PageSize:      intOpt(raw, "page_size", 0),
			PageSizeParam: stringOpt(raw, "page_size_param", ""),
		}
	} else if _, present := x["pagination"]; present {
		return cfg, nil, fmt.Errorf("source %q: pagination must be an object", name)
	}

	if _, present := x["retry"]; present {
		retry, ok := x["retry"].(map[string]interface{})
		if !ok {
			return cfg, nil, fmt.Errorf("source %q: retry must be an object", name)
		}
		if _, set := retry["max_attempts"]; set && intOpt(retry, "max_attempts", 0) < 1 {
			return cfg, nil, fmt.Errorf("source %q: retry.max_attempts must be at least 1", name)
		}
		cfg.Retry = http.RetryPolicy{
			MaxAttempts:    intOpt(retry, "max_attempts", 0),
			InitialBackoff: time.Duration(intOpt(retry, "initial_backoff_ms", 0)) * time.Millisecond,
			MaxBackoff:     time.Duration(intOpt(retry, "max_backoff_ms", 0)) * time.Millisecond,
		}
	}
	return cfg, ref, nil
}

// stringMapOpt reads a map of string to string option; each value is resolved.
func stringMapOpt(name, key string, x map[string]interface{}, resolve func(field, value string) (string, error)) (map[string]string, error) {
	out := map[string]string{}
	raw, present := x[key]
	if !present {
		return out, nil
	}
	m, ok := raw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("source %q: %s must be a map of name to value", name, key)
	}
	for k, v := range m {
		str, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("source %q: %s %q must be a string", name, key, k)
		}
		resolved, err := resolve(key+"."+k, str)
		if err != nil {
			return nil, err
		}
		out[k] = resolved
	}
	return out, nil
}

// ValidateSourceTypes checks the options of every REST source at load, without opening a
// checkpoint or making a request. dimd validate reports a bad source; the daemon never
// starts one.
func ValidateSourceTypes(cfg *config.RouteConfig) error {
	names := make([]string, 0, len(cfg.Sources))
	for name := range cfg.Sources {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		spec := cfg.Sources[name]
		if spec.Type != "rest" {
			continue
		}
		opts, _, err := parseRESTSourceOptions(name, spec, func(_, value string) (string, error) { return value, nil })
		if err != nil {
			return err
		}
		if err := restsrc.ValidateConfig(&opts); err != nil {
			return fmt.Errorf("rest source %q: %w", name, err)
		}
	}
	return nil
}
