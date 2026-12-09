package config

import (
	"strings"
	"testing"
)

// olRoute is a route with an openlineage block of the given lines, indented under the route.
func olRoute(lines ...string) string {
	block := "    openlineage:\n"
	for _, l := range lines {
		block += "      " + l + "\n"
	}
	return withRouteLine(obsBase, strings.TrimSuffix(block, "\n"))
}

func TestOpenLineageValidBlockLoadsWithDefaults(t *testing.T) {
	cfg, _, err := LoadRouteConfigBytes([]byte(olRoute("enabled: true", "marquez_url: http://localhost:5000")), t.TempDir())
	if err != nil {
		t.Fatalf("valid block did not load: %v", err)
	}
	ol := cfg.Routes["r"].OpenLineage
	if ol == nil || !ol.Enabled || ol.MarquezURL != "http://localhost:5000" {
		t.Fatalf("block = %+v", ol)
	}
	if ol.EffectiveBatchSize() != DefaultOpenLineageBatchSize || ol.EffectiveFlushIntervalMs() != DefaultOpenLineageFlushIntervalMs {
		t.Fatalf("defaults not applied: batch %d flush %d", ol.EffectiveBatchSize(), ol.EffectiveFlushIntervalMs())
	}
}

func TestOpenLineageRefusals(t *testing.T) {
	cases := map[string]struct {
		lines []string
		want  string
	}{
		"enabled without marquez_url":  {[]string{"enabled: true"}, `route "r": openlineage: marquez_url is required`},
		"relative marquez_url":         {[]string{"enabled: true", "marquez_url: localhost:5000"}, "must be an absolute http or https URL"},
		"non-http scheme":              {[]string{"enabled: true", "marquez_url: ftp://localhost"}, "must be an absolute http or https URL"},
		"undefined on_export_failure":  {[]string{"enabled: true", "marquez_url: http://localhost:5000", "on_export_failure: nope"}, `on_export_failure "nope" is not a sink`},
		"zero batch_size":              {[]string{"enabled: true", "marquez_url: http://localhost:5000", "batch_size: 0"}, "batch_size must be at least 1"},
		"zero flush_interval_ms":       {[]string{"enabled: true", "marquez_url: http://localhost:5000", "flush_interval_ms: 0"}, "flush_interval_ms must be at least 1"},
		"unknown key inside the block": {[]string{"enabled: true", "marquez_url: http://localhost:5000", "namespace: x"}, `openlineage: unknown key "namespace"`},
		"block that is not a mapping":  {[]string{"true"}, "openlineage must be a mapping of settings"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, err := LoadRouteConfigBytes([]byte(olRoute(tc.lines...)), t.TempDir())
			if err == nil {
				t.Fatal("block loaded; want a refusal")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want it to contain %q", err, tc.want)
			}
			// Every refusal names the route, so the operator knows which one to fix.
			if !strings.Contains(err.Error(), `route "r"`) {
				t.Fatalf("error = %v, want it to name route \"r\"", err)
			}
		})
	}
}

// A disabled block needs no URL, and carries no export.
func TestOpenLineageDisabledNeedsNoURL(t *testing.T) {
	cfg, _, err := LoadRouteConfigBytes([]byte(olRoute("enabled: false")), t.TempDir())
	if err != nil {
		t.Fatalf("disabled block did not load: %v", err)
	}
	if cfg.Routes["r"].OpenLineage == nil || cfg.Routes["r"].OpenLineage.Enabled {
		t.Fatal("disabled block should load with enabled false")
	}
}

// An absent block loads, and is nil.
func TestOpenLineageAbsentIsNil(t *testing.T) {
	cfg, _, err := LoadRouteConfigBytes([]byte(obsBase), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Routes["r"].OpenLineage != nil {
		t.Fatal("absent block should be nil")
	}
}
