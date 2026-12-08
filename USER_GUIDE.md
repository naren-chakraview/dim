# dim — User Guide

**Status:** Phases 0 through 4 complete. Latest release: v0.10.0 ([CHANGELOG.md](CHANGELOG.md)).  
Phase 0: core pipeline, reliability, governance, lineage, observability.  
Phase 1: governance, CLI, daemon, OpenTelemetry, Kafka/AMQP/S3 adapters, and OpenLineage export per route.  
Phases 2–4: see [CHANGELOG.md](CHANGELOG.md) and `docs/PHASE4_COMPLETION.md`. Phase 3 is documented as architecturally complete, with some backends still pending (`docs/PHASE3_FEATURES.md`).

For architecture overview, see [README.md](README.md). For design decisions, see [OKF.md](OKF.md).

## Quick start

### Building

```bash
git clone https://github.com/naren-chakraview/dim.git
cd dim
go build ./cmd/dimctl -o dimctl
```

### Your first route

1. Create `examples/hello.yaml`:
```yaml
version: 1
sources:
  http-source:
    type: http
sinks:
  output:
    type: file
    path: ./output/messages.jsonl
  errors:
    type: file
    path: ./output/errors.jsonl
routes:
  hello:
    from: http-source
    auth: none
    error_path:
      target: errors
    steps:
      - filter:
          expr: "amount > 0"
      - translate:
          expr: "{ greeting: 'Hello', message: name, total: amount * 1.1 }"
```

2. Validate:
```bash
./dimctl validate examples/hello.yaml
```

3. Run:
```bash
./dimctl run examples/hello.yaml
# In another terminal:
curl -X POST http://localhost:8080/ingest \
  -H "Content-Type: application/json" \
  -d '{"name":"world","amount":100}'
# Check output:
tail -f output/messages.jsonl
tail -f output/errors.jsonl
```

## Project structure overview

### Phase 0 — Complete ✅

| Directory | Purpose |
|---|---|
| `cmd/dimctl` | CLI tool — validate, run, lineage, trace, provenance |
| `internal/config` | YAML parsing and JSON Schema validation |
| `internal/engine` | Executor, message envelope, bounded channels, DLQ |
| `internal/steps` | Steps: filter, translate, authorize, idempotent, route |
| `internal/expr` | JSONata expression evaluation with pluggable functions |
| `internal/adapters/http` | HTTP source adapter (port 8080) |
| `internal/adapters/file` | File source/sink adapters with polling |
| `internal/lineage` | SQLite store, retention policies, purge evidence |
| `internal/observability` | OTel tracing, Prometheus metrics |
| `internal/factory` | Pipeline builder pattern |
| `schemas` | JSON Schema for route validation |
| `examples` | Sample route configurations and benchmarks |
| `test/fixtures` | Test fixture definitions |

### Phase 1 Track A — Complete ✅

| Directory | Purpose |
|---|---|
| `cmd/dimd` | Engine daemon with graceful shutdown (R9) |
| `internal/adapters/interfaces.go` | Source/Sink interface contracts (R17) |
| `internal/observability/otel_*` | Real OTel SDK with OTLP export (R7) |

### Phase 1 Track B — Complete ✅

| Directory | Purpose |
|---|---|
| `internal/adapters/kafka` | Kafka consumer/producer with consumer groups (R14) |
| `internal/adapters/amqp` | AMQP queue-based source/sink (R15) |
| `internal/adapters/s3` | S3 bucket polling and write (R16) |

### Beyond Phase 1 — where the features live

| Directory | Purpose |
|---|---|
| `internal/adapters/database` | Database source and sink; CDC (Kafka and trigger-based). JDBC is not implemented yet. |
| `internal/replay` | Replay tooling from lineage |
| `internal/pdp` | Policy decision point client and OPA adapter (used by the `authorize` step) |
| `internal/obo` | OBO token exchange |
| `internal/schema` | Schema registry clients (including Apicurio) |
| `internal/steps` | Aggregate, split and claim-check steps |
| `internal/tenant` | Per-tenant limits |
| `pkg/sdk` | Public SPI for extensions |

## Testing

### Unit tests
```bash
go test ./...
```

### Race detector (required for CI)
```bash
go test -race ./...
```

### Integration tests with broker detection
```bash
# Kafka (skips if broker unavailable)
go test ./internal/adapters/kafka -race -v

# AMQP (skips if broker unavailable)
go test ./internal/adapters/amqp -race -v

# S3 (skips if credentials unavailable)
go test ./internal/adapters/s3 -race -v
```

### Benchmarks
```bash
go test ./examples/bench -bench=. -benchmem -benchtime=10s
```

### Route fixture tests (Phase 0+)
```bash
./dimctl test examples/
```

### Test coverage
The per-package counts that were here are out of date and have been removed. For current figures, run `go test -cover ./...`.
- internal/steps: 26/26 ✅
- internal/factory: 7/7 ✅
- cmd/dimctl: 8/8 ✅

## Phase 0 Features

### Supported Step Types
- ✅ **filter** — Boolean predicates (drop/pass messages)
- ✅ **translate** — JSONata body transformations
- ⏳ **route** — Content-based routing (M0.2)
- ⏳ **wiretap** — Copy to secondary sink (M0.2)
- ⏳ **idempotent** — Deduplication (M0.2)
- ⏳ **authorize** — RBAC/ABAC enforcement (M0.5)

### Configuration Format

```yaml
version: 1

sources:
  <name>:
    type: http|file|sftp|exec
    # adapter-specific config

sinks:
  <name>:
    type: http|file|sftp|exec
    # adapter-specific config

routes:
  <name>:
    from: <source-name>
    auth: none  # or authorization object (M0.5+)
    error_path:
      target: <sink-name>  # where failed messages go
      retry:  # optional
        max_attempts: 3
        backoff_ms: 1000
    steps:
      - filter:
          expr: "<jsonata-expression>"
      - translate:
          expr: "<jsonata-expression>"
```

## Key developer notes

### Phase 0 Constraints (by design)
- Single-worker processing (M0.2: worker pools)
- HTTP source hardcoded to port 8080, path /ingest (M0.2: configurable)
- File sink output to ./output/ (M0.2: configurable)
- No retry logic (M0.2: retry with backoff)
- No authorization enforcement (M0.5: RBAC/ABAC)
- No lineage tracking (M0.4: SQLite store)
- No observability (M0.3: metrics/tracing)

### Adding a new step type (M0.2+)
1. Define step struct in `internal/steps/<name>.go`
2. Implement the step interface
3. Add to the route schema in `schemas/route.schema.json`
4. Write fixture tests in `test/fixtures/`
5. Update `internal/engine/executor.go` to instantiate it

### Adding a new adapter (source or sink)
1. Implement `adapters.Source` or `adapters.Sink` interface
2. Place in `internal/adapters/<type>/`
3. Register in the adapter factory
4. Write integration tests in `test/integration/`

### JSONata expressions
All expressions (`filter.expr`, `translate.expr`, `route.cases[].when`, `authorize` ABAC rules, etc.) are JSONata. See `internal/expr/jsonata.go`.

The functions registry (`internal/expr/functions.go`) allows both native Go plugins and WASM functions to be called from JSONata:
```yaml
functions:
  normalizePhone: { type: plugin, runtime: go, ref: plugins/normalize_phone }
  scoreRisk: { type: wasm, ref: plugins/risk_score.wasm }
```

Then in a `translate` expression: `{ phone: $normalizePhone(body.phone) }`

### Lineage and retention policies
Routes declare retention policies for their lineage records:

```yaml
routes:
  payment-processing:
    lineage: { retention_policy: pci }  # static assignment
    # OR
    lineage:
      retention_policy: default
      retention_policy_expr: 'body.card_number ? "pci" : "default"'  # dynamic per message
      subject_id_expr: 'principal.subject ? principal.subject : body.customer_id'
```

The automatic reaper purges old records per policy; `midctl lineage purge` triggers manual purge with an evidence log.

### Hot reload
Routes reload when their config changes; in-flight messages complete on the old DAG while new messages use the new DAG. No outage, no message loss. `route_version` tags every message so you know which DAG version processed it.

## Debugging

### Explain a route's DAG
```bash
./dimctl explain examples/hello.yaml
```

### Tail live spans for a route
```bash
./dimctl trace tail hello
```

### Reconstruct a message's journey
```bash
./dimctl provenance <correlation-id>
```

### Export lineage for audit
```bash
./dimctl lineage export --route payment-processing --since 2026-08-01 --format csv
```

## Configuration reference

See `design/eip-middleware-design.md` (§6) for the full config model. A route YAML file has:
- `version` — config format version
- `sources` — named message inputs
- `sinks` — named message outputs
- `routes` — pipelines from source through steps to sink(s)
- `steps` — ordered sequence of filters, translators, routers, etc.
- `error_path` — where failed/retried messages go
- `auth` — authorization declaration (mandatory)
- `lineage` — retention policies and evidence tracking
- `functions` — registered custom functions (Go plugins or WASM)
- `imports` — reusable fragments from other files

All secrets are `${SECRET:name}` references, never inline.

## Beyond Phase 0

| Feature | Status | Where |
|---|---|---|
| Kafka and AMQP adapters | Shipped (Phase 1) | `internal/adapters/kafka`, `internal/adapters/amqp` |
| PBAC via the PDP contract | Shipped, PDP mode of the `authorize` step | `internal/pdp`, `internal/steps/authorize.go` |
| Schema-registry-backed data contracts | Shipped; inline JSON Schema also supported | `internal/schema` |
| OpenLineage export | Shipped, per route | [LANGUAGE_REFERENCE.md](docs/LANGUAGE_REFERENCE.md) (OpenLineage) |
| Aggregator, splitter and claim-check steps | Shipped | `internal/steps/aggregate.go`, `split.go`, `claim_check.go` |
| Domain/namespace labeling | Not verified in this guide; see the design docs | `design/` |
| Control-plane API and multi-tenant isolation | Management API and tenant limits are in the code; full isolation not verified | [management-api.md](docs/management-api.md), `internal/tenant` |

See `design/phase-0-implementation-plan.md` (§2) for the original scope.

## Next steps

- Read `design/eip-middleware-design.md` for the architecture
- Read `design/phase-0-implementation-plan.md` for the engineering roadmap
- Browse `examples/` for worked examples
- Run tests and explore the codebase
