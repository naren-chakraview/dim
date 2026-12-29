package sandbox

import (
	"context"
	"encoding/json"
	"sort"
	"testing"
	"time"
)

// BenchmarkInstantiatePerCall measures one call that instantiates a fresh module (the compiled
// module is cached, so this is instantiation plus the call, not compilation).
func BenchmarkInstantiatePerCall(b *testing.B) {
	e, h := newEngine(b, Config{}, nil, "echo")
	in := json.RawMessage(sampleInvoice)
	if _, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h["echo"], Input: in}); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h["echo"], Input: in}); err != nil {
			b.Fatal(err)
		}
	}
}

// TestInstantiateWithinBudget checks the median warm call against the budget the config names.
// The median of many runs keeps one scheduling hiccup from failing the gate; the measured number
// is logged so the record shows what was checked. The budget is instantiateBudget: 1 ms, or more when the
// race detector is on.
func TestInstantiateWithinBudget(t *testing.T) {
	e, h := newEngine(t, Config{}, nil, "echo")
	in := json.RawMessage(sampleInvoice)
	budget := instantiateBudget
	if _, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h["echo"], Input: in}); err != nil {
		t.Fatal(err)
	}
	const runs = 101
	samples := make([]time.Duration, runs)
	for i := range samples {
		start := time.Now()
		if _, err := e.Invoke(context.Background(), Call{Domain: "d", ModuleHash: h["echo"], Input: in}); err != nil {
			t.Fatal(err)
		}
		samples[i] = time.Since(start)
	}
	sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
	median := samples[runs/2]
	t.Logf("fresh instance per call: median %v over %d runs; budget %v", median, runs, budget)
	if median > budget {
		t.Fatalf("median %v exceeds the instantiation budget %v", median, budget)
	}
}
