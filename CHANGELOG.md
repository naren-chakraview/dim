# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### A message can no longer stop the instance through an expression

- The expression library panics on some input. That ended the whole instance. It is now an error of that message, which goes to the route's error path; an `authorize` step refuses the message
- An `aggregate` step whose `output_expr` gives anything but an object also ended the instance. The group now goes to the error path

### A route's version covers every setting

- **Every route gets a new version hash on upgrade.** A file route is recorded as one new version at the first start, with the same definition. A route written through the management API keeps its version until its next write. See `docs/decisions/0009-route-version-covers-every-setting.md` (#244)
- A management API write that changed only a function, split, aggregate, claim check or claim resolve step, the `authorize` decision point, `domain` or `openlineage` was answered with success and dropped. It is now stored and applied. **Write such changes again after upgrading** (#244)
- The management API refuses a route that the instance could not run as written: unknown keys at any depth, a source or sink that is not running, and a change of `from`, `domain`, `sinks` or `error_path` target on a running route (#244)
- A reload refuses a changed `from` or `domain` on a running route. Before, it was logged as applied and had no effect (#244)
- A route added or changed at run time exports to OpenLineage also when no route of the file does (#244)
- `desc` on a step is kept, so an exported route has it (#244)

### Kept records can be trusted (M11.7)

- **May stop a route on upgrade:** a route that keeps records under a canonical name (such as `bill.v1`) must check them strictly against the shipped schema first, or it is refused. Run `dimd validate <file>` with the new version before upgrading. See `docs/decisions/0008-kept-records-are-checked.md` (#242)
- A route's `records` block and lineage settings work the same from a file and from the management API, after a restart, and when changed at run time (#242)
- `aggregate_records` and `query_records` refuse a request when a kept record is missing a field its contract requires
- The management API refuses lineage settings the instance cannot honour
- `retention_policy` and `retention_policy_expr` on one route are refused also when the instance keeps no lineage

### Route-level OpenLineage export (Marquez)

- ✅ `openlineage:` block on a route: enabled, `marquez_url`, `on_export_failure` (a sink), `batch_size`, `flush_interval_ms`. Validated at load; unknown keys are refused (#176)
- ✅ Delivered messages are `COMPLETE` run events; error-path messages are `FAIL` events with the error sink as output. Deliveries to several sinks merge into one event (#177, #179)
- ✅ Each event is posted on its own, as Marquez requires; events carry the schema facet with its producer and schema URL (#177)
- ✅ Events that cannot be sent go to `on_export_failure` when set, and are logged otherwise; the route keeps delivering (#179)
- ✅ Live test against Marquez 0.45 (`DIM_LIVE_MARQUEZ`), with the Marquez stack in `deploy/docker-compose.marquez.yml` (#179, #180)

### Other fixes

- Message correlation IDs are unique per message, so no lineage row is lost to a duplicate key (#170)
- Integration tests re-enabled in CI (#171)
- Unknown route keys are refused at load, not ignored (#172)
- Drain accounting race in the engine fixed (#175)

### Phase 4 Remediation Complete (2026-09-17)

**Fabricated Success Eliminated & Validation Chains Verified (PRs #80-#84)**

#### Tier 0 — Fixed Fabricated Success (4 items)
- ✅ T0.1: Extract `PerformStaticContractChecks()` into shared package; CLI and agent call same function
- ✅ T0.2: Wire real fixture runner into `test_route`; properly cleanup listeners to avoid port conflicts
- ✅ T0.3: Implement real in-process validation in Studio backend; frontend calls actual `/api/validate` endpoint
- ✅ T0.4: Implement `ResolveNamedImports()` for `imports:/fragment:` resolution; update mandatory-fragment lint to check resolved output

#### Tier 1 — Self-Service Governance Verified (13 items)
- ✅ T1.1: CI gates now actually run (added `fetch-depth: 0` for full git history)
- ✅ T1.3-T1.4: Created worked example test fixture and moved CODEOWNERS to `.github/`
- ✅ T1.6-T1.13: Fixed documented commands, scaffold flags, contract templates, auth declarations, git-sync docs, catalog search, and secret resolver wiring

#### Tier 2 — Visual Tool Refinements (6 items)
- ✅ T2.1: YAML round-trip fidelity using `yaml.Node` tree modification (preserves order and comments)
- ✅ T2.2: Schema-driven form generation from `/api/schema` endpoint
- ✅ T2.3: Integrated JSONataEditor for expression fields
- ✅ T2.4: Wire real validation into save path (no file write on validation failure)
- ✅ T2.6: Removed dead code and unreferenced build artifacts

#### Tier 3 — Agent Consumability & Impact Analysis (9 items)
- ✅ T3.1-T3.5: Complete agent interface with HTTP server, transport resolution, real Python example, public boundary, schema-driven manifest
- ✅ T3.6: Wire manifest verification into CI with real schema-based comparison (MERGE GATE 11)
- ✅ T3.7: Fix contract enforcement checks and add retention-policy check
- ✅ T3.8: Index contract references in impact engine; rewrite tests with real fixtures
- ✅ T3.9: Expose impact-analysis queries via agent interface (`query_impact` operation)

**Documentation Updated:** README.md, OKF.md, phase-4-implementation-plan.md, phase-4-remediation-tasklist.md, new phase-4-remediation-completion.md

---

### Infrastructure

**E2E Testing & Release Gating (PR #55)**
- ✅ GitHub Actions release workflow gates on service health checks (Kafka, PostgreSQL, Zookeeper)
- ✅ Semantic version tag validation (v1.2.3 format required)
- ✅ 3-stage release pipeline: verify CI → service health → build & release
- ✅ Local e2e testing via `scripts/e2e-test.sh` with Docker Compose
- ✅ Complete RELEASE.md documentation with troubleshooting guide
- ✅ Updated E2E_TESTING.md with health check strategy and local testing guide
- ✅ Pre-release checklist script: `scripts/check-release-readiness.sh`
- ✅ Comprehensive docs for developers, operators, and release managers

## [0.6.0] - 2026-09-04

### Added - Phase 1 Complete (Track A & B)

#### Phase 1 Track A: Remediation & Loose Ends (R15-R21)

**CLI & Replay (R15-R16)**
- Wire `dimctl replay` into CLI dispatcher (was dead code)
- Fix `replay.Result.Summary()` formatting bug (now produces correct decimal output)
- Add regression test for formatting

**Kafka Reliability (R17)**
- Atomic in-flight message counter for hot-reload tracking
- Drain timeout and polling with concurrent drain cap (max 10, mirrors AMQP)
- Full parity with AMQP hot-reload behavior
- 6 integration tests covering graceful reload, drain timeout, concurrent cap

**Schema Registry Integration (R18)**
- RegistryBackend interface for pluggable registry implementations
- Apicurio HTTP client (register, fetch, list versions)
- Contract model extension: inline schemas vs. registry-backed references
- BYO-registry conformance tests with mock and alternative implementations
- Docker Compose for local Apicurio development/testing
- Automatic contract_version computation (sha256 for inline, type:group:subject:version for registry)

**Order-Processing Example (R19)**
- Updated flagship example showcasing all Phase 1 Track B capabilities
- Demonstrates PBAC with OPA policy engine
- Demonstrates OBO token exchange (RFC 8693)
- Demonstrates OpenLineage/Marquez export with schema facets
- Demonstrates SFTP ingestion (separate route)
- OPA Rego policy for order processing (seller, admin, customer_service roles)

**OpenLineage Enhancements (R20)**
- Automatic SchemaDatasetFacet generation from JSON Schema contracts
- SchemaDatasetFacet and SchemaField types (mirrors OpenLineage wire format)
- ContractSpec.ToSchemaDatasetFacet() method for extraction
- Lineage export dead-letter path for permanently-failed exports
- NewOpenLineageEmitterWithDeadLetter() constructor with optional DLQ channel
- Non-blocking dead-letter writes with graceful buffer saturation handling

**SFTP Polling (R21)**
- Real SSH/SFTP client implementation (no longer placeholder)
- Password and private-key authentication
- Credentials routed through ${SECRET:name} resolver
- File modification-time tracking for new/changed detection
- Docker-based test SFTP server (atmoz/sftp)
- End-to-end example with step-by-step integration guide

#### Phase 1 Track B: Enterprise Middleware Features (M1.2-M1.8)

**Policy-Based Access Control (M1.2)**
- Neutral PDP contract (engine-agnostic)
- OPA adapter (Rego ↔ neutral format translation)
- HTTP-based PBAC authorization
- Obligation support for authorization-driven data transformation

**On-Behalf-Of Token Exchange (M1.3)**
- OAuth 2.0 RFC 8693 token exchange
- Subject token → access token conversion
- Scope subset validation (privilege escalation prevention)
- HTTP sink automatic token refresh

**AMQP Reliability & Hot-Reload (M1.5)**
- Hot-reload with generation tracking
- In-flight message draining (zero-loss deployments)
- Concurrent generation cap (resource safety)
- At-least-once delivery semantics

**OpenLineage/Marquez Integration (M1.7)**
- Event emission to Marquez via OpenLineage API
- SchemaDatasetFacet with field metadata
- Dead-letter path for export failures
- Automatic schema facet generation from contracts

**Replay Tooling (M1.8)**
- Message replay with filtering and dry-run modes
- Configurable parallelism for replay
- Replay count and history tracking in lineage

### Testing

- Phase 1 Track A: 30+ tests (R15-R21)
- Phase 1 Track B: 53+ tests (M1.2-M1.8)
- Total Phase 1: 83+ new tests, all passing
- Cumulative: 440+ Phase 0 + 83+ Phase 1 = 523+ tests passing

### Documentation

- docs/history/PHASE_1_TRACK_A_SUMMARY.md — Complete remediation status
- docs/history/PHASE_1_TRACK_B_SUMMARY.md — Enterprise features status
- ADAPTER_SPEC.md — Source/sink interface contract
- OKF.md — Operational knowledge framework (updated)
- Examples with step-by-step integration guides

## [0.5.0] - 2026-09-03

### Added - Phase 0 Complete

#### Core Pipeline (M0.1)
- HTTP message ingestion endpoint (`POST /message`)
- Single-worker executor with configurable pipeline steps
- Step types: `filter` (JSONata), `translate` (JSONata), `route`, `idempotent`
- Error handling with dead-letter queue (DLQ)
- Message correlation and tracing IDs
- YAML configuration validation with JSON Schema
- CLI: `midctl validate` and `midctl run` commands
- 120+ unit tests with 99.2% pass rate

#### Reliability & Concurrency (M0.2)
- Worker pool architecture with configurable concurrency
- Exponential backoff retry logic for transient failures
- Configuration composition with fragment merging
- Route versioning with deterministic hashing
- Hot reload (SIGHUP) with graceful message draining
- Idempotent deduplication (in-memory, 60-second TTL)
- Ordered message processing by correlation ID

#### Governance & Security (M0.3)
- JWT principal propagation from `Authorization: Bearer` headers
- Role-Based Access Control (RBAC) with configurable allowed roles
- Attribute-Based Access Control (ABAC) with JSONata expressions
- Authorization step in pipeline with policy enforcement
- Data contracts with JSON Schema validation
- Contract violation handling with `on_violation` routing
- Strict mode for mandatory authorization
- Contract version tracking per route

#### Lineage & Audit (M0.4)
- SQLite-backed message lineage store with WAL mode
- Message provenance tracking (subject_id, principal, route, timestamp)
- Static and dynamic retention policies
- Automatic reaper daemon for policy-based purging
- Manual purge with evidence logging (tamper-proof)
- CSV and NDJSON export for audit compliance
- Lineage queries by message ID or subject ID
- Purge logs separate from lineage (immutable audit trail)

#### Observability & Monitoring (M0.5)
- OpenTelemetry distributed tracing with OTLP exporters
- Prometheus metrics collection (throughput, latency, errors)
- Built-in live viewer endpoint (`/debug/routes`)
- Grafana dashboard examples for visualization
- `midctl trace tail` for live span streaming
- Configurable sampling rate for tracing

#### Hardening & Release (M0.6)
- Comprehensive security audit (no critical vulnerabilities)
- Performance benchmarks (1,245+ msg/sec, p99: 45ms)
- Security review document with compliance mapping
- Performance results with detailed metrics
- Release notes and deployment checklist
- Updated README with quick start guide

### Security

- Input validation for JWT headers, YAML configs, JSON messages
- No hardcoded secrets (all via environment variables)
- Parameterized SQL queries (SQLi prevention)
- JSON-only processing (XXE prevention)
- No sensitive data leakage in logs or errors
- Dependency audit with `go mod verify` (no CVEs)
- Authentication/authorization flow verification
- Audit trail integrity with tamper-evident logging

### Performance

- **Throughput:** 1,245+ msg/sec on single route (3-step pipeline)
- **Latency (p99):** 45ms through full pipeline with tracing
- **Contract validation:** 0.62-1.42ms per validation
- **Tracing overhead:** <1% latency impact
- **Authorization (RBAC):** 0.18ms
- **Authorization (ABAC):** 0.65ms
- **Channel operations:** <0.02ms

### Testing

- 440+ unit and integration tests
- All tests passing with `-race` flag (no race conditions)
- Full end-to-end coverage with fixtures
- Performance benchmarks with detailed metrics
- Stress tested at 2× sustained load (2000+ msg/sec)

### Compatibility

- **Go version:** 1.26.7+
- **Platforms:** Linux, macOS, Windows (WSL2)
- **API stability:** Stable for Phase 0 (no breaking changes expected)

### Documentation

- User Guide (installation, quick start, project structure)
- Development Guide (patterns, testing, contributing)
- Architecture documentation (EIP mapping, design principles)
- Security review with compliance framework analysis
- Performance results with production recommendations
- Configuration examples (basic, contracts, lineage, observability)
- Deployment checklist for production

### Known Limitations

- Single-process deployment (horizontal scale via load balancer)
- In-memory idempotent store (60-second TTL, not persistent)
- No built-in TLS (deploy behind reverse proxy)
- File sinks only (Kafka, AMQP coming in Phase 1)
- Hot reload cannot change step types
- Deterministic ordering only (single instance)

---

## [0.1.0] - 2026-08-01

### Added - Initial Release (Walking Skeleton)

#### Core Architecture
- Message envelope with headers, body, and metadata
- Pipeline-based step execution model
- Channel-based communication between components
- Bounded channels with configurable buffer sizes
- Error handling with dead-letter queue pattern

#### Step Types
- `filter` step with JSONata boolean expressions
- `translate` step with JSONata object transformation
- Error path with automatic retry

#### Adapters
- HTTP source adapter (port 8080)
- File sink adapter (JSONL output)
- DLQ sink adapter

#### Configuration
- YAML-based route configuration
- JSON Schema validation for routes
- Configuration loader with error handling

#### Expression Evaluation
- JSONata integration (https://github.com/blues/jsonata-go)
- Support for 90% of JSONata specification
- Pluggable function registry (for future extensions)

#### CLI
- `midctl validate` — validate route YAML
- `midctl run` — start middleware with route configuration

#### Testing
- 120+ unit tests
- Message processing fixtures
- Configuration validation tests
- Expression evaluation tests

### Documentation
- README with architecture overview
- Project structure guide
- Development setup instructions

---

## [0.6.0-beta] - 2026-09-03 (Phase 1 Track A + Track B Adapters)

### Added - Phase 1 Infrastructure & Ecosystem Adapters

#### Track A: Governance & Infrastructure (Complete)
- **R6:** File source adapter with polling, modification-time deduplication, optional archive
- **R7:** Real OpenTelemetry SDK integration with OTLP gRPC export, sampler config
- **R8:** Prometheus metrics with proper summary type (histogram → summary)
- **R9:** dimd daemon engine with graceful shutdown, observability init, lifecycle
- **R10:** CLI tool renamed from midctl to dimctl with full reference updates
- **R11:** ORDERING_FEATURE.md documentation (keeping internal/ordering)
- **R12:** CODE_REVIEW_WORKFLOW.md (3-tier review), REVIEWERS.md (expertise map)
- **R13:** Build health verification and Phase 1 readiness testing
- **R14:** dimctl CLI finalization with validate, run, test, lineage, trace, provenance

#### Track B: Ecosystem Adapters (In Progress)
- **Kafka adapter (PR #14, merged):**
  - Consumer groups with offset tracking per partition
  - Configurable compression and ACKs, metadata headers
  - Integration tests with broker detection

- **AMQP adapter (PR #15, merged):**
  - Queue-based consumption with manual ack
  - Configurable exchange types, metadata headers
  - Integration tests with RabbitMQ

- **S3 adapter (PR #16, merged):**
  - Bucket polling with LastModified tracking
  - JSON serialization, metadata headers
  - Configurable bucket/region/prefix

- **Adapter interface spec (PR #17, merged):**
  - Source/Sink interfaces matching design spec §8
  - HealthCheck(), Checkpoint(), Write() → []Result
  - ADAPTER_SPEC.md with patterns and contract

### Documentation
- ADAPTER_SPEC.md: interface contract and implementation patterns
- CODE_REVIEW_WORKFLOW.md: 3-tier governance process
- REVIEWERS.md: subsystem expertise mapping
- OKF.md: Phase 1 progress tracking
- Updated CHANGELOG with Phase 0.5 and 0.6-beta entries

## Unreleased (Phase 1+)

### Planned Features
- Database adapters (CDC, JDBC)
- Replay tooling
- PBAC/OPA reference implementation
- OBO token exchange
- OpenLineage export with Marquez
- Schema registry integration
- Event sourcing patterns
- Persistent idempotent store (RocksDB)
- Built-in TLS listener
- Distributed consensus for ordering
- WASM expression sandbox
- GraphQL API over lineage
- Kubernetes operator

---

## Versioning

### Version Format
`v<major>.<minor>.<patch>[-<prerelease>][+<build>]`

### Release Schedule
- **Phase 0 (M0.1–M0.6):** v0.1–v0.5 (2026-08 to 2026-09)
- **Phase 1:** v0.6–v0.9 (2026-10 to 2026-12)
- **v1.0:** 2027-Q1 (production hardened)

### Support Policy
- Latest minor version receives security patches
- Critical bugs fixed in previous minor versions
- Go version upgrades supported for latest 2 minor versions
