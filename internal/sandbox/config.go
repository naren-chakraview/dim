// Package sandbox runs registry functions. Every call gets a fresh WebAssembly instance, so no
// state survives between calls; every call has a deadline and a memory cap; a module reaches the
// outside only through call_tool, which needs a harness-signed grant and the instance ceiling.
package sandbox

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/naren-chakraview/dim/internal/functions"
	"github.com/naren-chakraview/dim/internal/policy"
)

// Environment names. All are optional; the defaults are the ones decided in the M9.2 design.
const (
	DeadlineEnv          = "DIM_FUNCTION_DEADLINE_MS"
	MemoryEnv            = "DIM_FUNCTION_MEMORY_MB"
	InstantiateBudgetEnv = "DIM_FUNCTION_INSTANTIATE_BUDGET_US"
	ConcurrencyEnv       = "DIM_FUNCTION_CONCURRENCY"
	ToolCeilingEnv       = "DIM_TOOL_CEILING"
	PolicyTrustEnv       = "DIM_POLICY_TRUST"
)

// Fixed limits. The output cap and the compile cache size are decided, not configurable.
const (
	OutputCap     = 1 << 20 // 1 MiB
	InputCap      = 1 << 20 // 1 MiB
	CacheSize     = 64      // compiled modules kept
	wasmPageBytes = 64 << 10
)

// Config is the sandbox's settings for one instance.
type Config struct {
	Deadline          time.Duration // per call
	MemoryMB          int           // per instance; one cap for every function
	InstantiateBudget time.Duration // checked by the benchmark, not enforced per call
	Concurrency       int           // calls in flight per domain
	Ceiling           policy.Ceiling
	PolicyTrust       *functions.Trust
}

// ConfigFromEnv reads the sandbox settings. A bad value is an error, so a misconfigured instance
// does not start with a limit it did not intend.
func ConfigFromEnv(getenv func(string) string) (Config, error) {
	cfg := Config{
		Deadline:          2 * time.Second,
		MemoryMB:          16,
		InstantiateBudget: time.Millisecond,
		Concurrency:       8,
	}
	if v := getenv(DeadlineEnv); v != "" {
		ms, err := positiveInt(DeadlineEnv, v)
		if err != nil {
			return Config{}, err
		}
		cfg.Deadline = time.Duration(ms) * time.Millisecond
	}
	if v := getenv(MemoryEnv); v != "" {
		mb, err := positiveInt(MemoryEnv, v)
		if err != nil {
			return Config{}, err
		}
		if mb > 1024 {
			return Config{}, fmt.Errorf("%s: %d MB is above the 1024 MB limit", MemoryEnv, mb)
		}
		cfg.MemoryMB = mb
	}
	if v := getenv(InstantiateBudgetEnv); v != "" {
		us, err := positiveInt(InstantiateBudgetEnv, v)
		if err != nil {
			return Config{}, err
		}
		cfg.InstantiateBudget = time.Duration(us) * time.Microsecond
	}
	if v := getenv(ConcurrencyEnv); v != "" {
		n, err := positiveInt(ConcurrencyEnv, v)
		if err != nil {
			return Config{}, err
		}
		cfg.Concurrency = n
	}
	cfg.Ceiling = policy.NewCeiling(strings.Split(getenv(ToolCeilingEnv), ",")...)

	trustSpec := getenv(PolicyTrustEnv)
	if trustSpec == "" {
		trustSpec = "none" // no grant can verify, so every tool call is denied
	}
	trust, err := functions.ParseTrust(trustSpec)
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", PolicyTrustEnv, err)
	}
	cfg.PolicyTrust = trust
	return cfg, nil
}

// Pages is the memory cap in wasm pages.
func (c Config) Pages() uint32 { return uint32(c.MemoryMB) * (1 << 20) / wasmPageBytes }

func positiveInt(name, v string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s must be a positive whole number, got %q", name, v)
	}
	return n, nil
}
