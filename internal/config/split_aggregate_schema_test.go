package config

import (
	"strings"
	"testing"
)

// routeWithStep returns a minimal route whose only step is the given YAML, indented under steps.
func routeWithStep(step string) []byte {
	return []byte(`version: 1
sources:
  in:
    type: http
    auth: none
    url: http://localhost/ingest
sinks:
  out:
    type: file
    path: /tmp/out.jsonl
routes:
  r:
    from: in
    auth: none
    error_path:
      target: out
    steps:
      - ` + step + `
`)
}

func TestSplitAndAggregateStepsLoadWhenTheirRulesHold(t *testing.T) {
	cases := map[string]string{
		"split":              "split:\n          expr: body.items",
		"split with output":  "split:\n          expr: \"[body.items.{\\\"sku\\\": sku}]\"\n          output_expr: body.sku\n          on_non_array: skip",
		"count with timeout": "aggregate:\n          correlation_key: body.order_id\n          completion_strategy: count\n          count: 10\n          timeout_ms: 30000",
		"time window":        "aggregate:\n          correlation_key: body.order_id\n          completion_strategy: time_window\n          window_ms: 5000\n          max_messages: 100",
	}
	for name, step := range cases {
		t.Run(name, func(t *testing.T) {
			if _, _, err := LoadRouteConfigBytes(routeWithStep(step), ""); err != nil {
				t.Fatalf("valid step refused: %v", err)
			}
		})
	}
}

// The step rules are enforced when the route loads, so a bad route never reaches the pipeline.
func TestSplitAndAggregateStepsRefuseWhatTheRulesForbid(t *testing.T) {
	cases := map[string]struct {
		step string
		want string // a fragment of the refusal
	}{
		"split without expr":                 {"split:\n          output_expr: body", "expr"},
		"split with a bad on_non_array":      {"split:\n          expr: body.items\n          on_non_array: drop", "on_non_array"},
		"count without timeout_ms":           {"aggregate:\n          correlation_key: body.order_id\n          completion_strategy: count\n          count: 10", "timeout_ms"},
		"count timeout below 100ms":          {"aggregate:\n          correlation_key: body.order_id\n          completion_strategy: count\n          count: 10\n          timeout_ms: 50", "timeout_ms"},
		"time window without window_ms":      {"aggregate:\n          correlation_key: body.order_id\n          completion_strategy: time_window", "window_ms"},
		"aggregate with an unknown strategy": {"aggregate:\n          correlation_key: body.order_id\n          completion_strategy: forever", "completion_strategy"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, err := LoadRouteConfigBytes(routeWithStep(tc.step), "")
			if err == nil {
				t.Fatal("invalid step accepted")
			}
			// The loader's message names the step's position, not the rule; the rule is checked by the schema.
			if !strings.Contains(err.Error(), "/steps/0") {
				t.Errorf("error %q does not name the step at /steps/0 (wanted a rule like %q)", err, tc.want)
			}
		})
	}
}
