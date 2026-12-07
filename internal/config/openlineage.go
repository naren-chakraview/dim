package config

import (
	"fmt"
	"net/url"
	"sort"
)

// OpenLineageSpec configures a route's OpenLineage export: its delivered messages are published as
// OpenLineage run events to a Marquez server. Absent, or enabled: false, the route exports nothing.
// The pointer fields distinguish an absent setting (the documented default) from an explicit zero,
// which is refused.
type OpenLineageSpec struct {
	Enabled         bool   `yaml:"enabled" json:"enabled"`
	MarquezURL      string `yaml:"marquez_url,omitempty" json:"marquez_url,omitempty"`
	OnExportFailure string `yaml:"on_export_failure,omitempty" json:"on_export_failure,omitempty"`
	BatchSize       *int   `yaml:"batch_size,omitempty" json:"batch_size,omitempty"`
	FlushIntervalMs *int   `yaml:"flush_interval_ms,omitempty" json:"flush_interval_ms,omitempty"`
}

// Documented defaults for the export batch.
const (
	DefaultOpenLineageBatchSize       = 100
	DefaultOpenLineageFlushIntervalMs = 5000
)

// EffectiveBatchSize is the batch size the export uses.
func (o *OpenLineageSpec) EffectiveBatchSize() int {
	if o.BatchSize != nil {
		return *o.BatchSize
	}
	return DefaultOpenLineageBatchSize
}

// EffectiveFlushIntervalMs is the export flush interval, in milliseconds.
func (o *OpenLineageSpec) EffectiveFlushIntervalMs() int {
	if o.FlushIntervalMs != nil {
		return *o.FlushIntervalMs
	}
	return DefaultOpenLineageFlushIntervalMs
}

// openLineageKeys are the keys the openlineage block reads. Any other key in it is refused.
var openLineageKeys = map[string]bool{
	"enabled": true, "marquez_url": true, "on_export_failure": true, "batch_size": true, "flush_interval_ms": true,
}

// refuseUnknownOpenLineageKeys refuses each key inside a route's openlineage block that the block does
// not read, and a block that is not a mapping. The typed parse drops such keys silently, so this checks
// the raw document.
func refuseUnknownOpenLineageKeys(doc map[string]interface{}) error {
	routes, ok := doc["routes"].(map[string]interface{})
	if !ok {
		return nil
	}
	var names []string
	for name := range routes {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		body, ok := routes[name].(map[string]interface{})
		if !ok {
			continue
		}
		raw, present := body["openlineage"]
		if !present {
			continue
		}
		block, ok := raw.(map[string]interface{})
		if !ok {
			return fmt.Errorf("route %q: openlineage must be a mapping of settings", name)
		}
		var keys []string
		for k := range block {
			if !openLineageKeys[k] {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		if len(keys) > 0 {
			return fmt.Errorf("route %q: openlineage: unknown key %q; check the spelling or remove it", name, keys[0])
		}
	}
	return nil
}

// validateOpenLineage checks each route's openlineage block: an enabled export needs an absolute http(s)
// marquez_url; on_export_failure names a sink under sinks:; batch_size and flush_interval_ms, when set,
// are at least 1.
func validateOpenLineage(cfg *RouteConfig) error {
	var names []string
	for name := range cfg.Routes {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		ol := cfg.Routes[name].OpenLineage
		if ol == nil {
			continue
		}
		if ol.Enabled {
			if err := checkMarquezURL(ol.MarquezURL); err != nil {
				return fmt.Errorf("route %q: openlineage: %w", name, err)
			}
		}
		if ol.OnExportFailure != "" {
			if _, ok := cfg.Sinks[ol.OnExportFailure]; !ok {
				return fmt.Errorf("route %q: openlineage on_export_failure %q is not a sink defined under sinks:", name, ol.OnExportFailure)
			}
		}
		if ol.BatchSize != nil && *ol.BatchSize < 1 {
			return fmt.Errorf("route %q: openlineage batch_size must be at least 1, got %d", name, *ol.BatchSize)
		}
		if ol.FlushIntervalMs != nil && *ol.FlushIntervalMs < 1 {
			return fmt.Errorf("route %q: openlineage flush_interval_ms must be at least 1, got %d", name, *ol.FlushIntervalMs)
		}
	}
	return nil
}

// checkMarquezURL requires an absolute http or https URL with a host.
func checkMarquezURL(raw string) error {
	if raw == "" {
		return fmt.Errorf("marquez_url is required when enabled is true")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("marquez_url %q must be an absolute http or https URL", raw)
	}
	return nil
}
