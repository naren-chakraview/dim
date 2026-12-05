package config

import (
	"strings"
	"testing"
)

const obsBase = `version: 1
sources:
  in:
    type: http
    auth: none
    url: http://localhost:8080/ingest
sinks:
  out:
    type: file
    path: ./output/out.jsonl
routes:
  r:
    from: in
    auth: none
    error_path:
      target: out
    steps:
      - filter:
          expr: "true"
`

// The repo's observability example is a supported config: it must validate.
func TestObservabilityExampleValidates(t *testing.T) {
	if _, err := LoadRouteConfig("../../examples/observability.yaml"); err != nil {
		t.Fatalf("examples/observability.yaml does not validate: %v", err)
	}
}

func TestObservabilityMetricsAndTracingValidate(t *testing.T) {
	doc := obsBase + `observability:
  metrics:
    enabled: true
    prometheus_addr: ":2112"
  tracing:
    enabled: true
    otel_exporter: stdout
    sample_rate: 0.5
`
	if _, _, err := LoadRouteConfigBytes([]byte(doc), t.TempDir()); err != nil {
		t.Fatalf("valid observability block refused: %v", err)
	}
}

// Unknown keys are refused, so a typo cannot silently disable metrics.
func TestObservabilityUnknownKeyRefused(t *testing.T) {
	for name, block := range map[string]string{
		"metrics typo":        "observability:\n  metrics:\n    enabeld: true\n",
		"tracing typo":        "observability:\n  tracing:\n    sample_rte: 0.5\n",
		"unknown bucket":      "observability:\n  logging:\n    level: debug\n",
		"bad exporter":        "observability:\n  tracing:\n    otel_exporter: carrier-pigeon\n",
		"sample out of range": "observability:\n  tracing:\n    sample_rate: 2\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := LoadRouteConfigBytes([]byte(obsBase+block), t.TempDir())
			if err == nil {
				t.Fatal("accepted; want refused")
			}
			if !strings.Contains(err.Error(), "observability") && !strings.Contains(err.Error(), "schema") {
				t.Fatalf("error does not name the problem: %v", err)
			}
		})
	}
}
