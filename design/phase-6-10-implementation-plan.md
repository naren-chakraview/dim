# Phase 6-10 Implementation Plan — Harness Delivery & Hosted Single-Tenant Operation

**Supersedes:** the previous version of this document, which planned a Phase 8 built around a tenant-over-domain multi-tenant model inside dim. That premise changed on 2026-12-02: the harness now deploys **one dim instance per tenant**, each with its own Postgres database, and **tenant separation is the harness's job, not dim's.** This plan is rewritten around that decision. Nothing from the retired Phase 8 was wasted — the domain-scoped isolation work it would have generalized (the fail-closed secrets resolver, per-domain rate limiting and worker slots) already exists in dim today and stays exactly as it is; it simply isn't being extended with a tenant layer above domain, because the harness doesn't need dim to provide one.

**Origin:** the revised `dim-harness-gaps.md` (2026-12-02), fact-checked and assessed for feasibility in `design/harness-gaps-feasibility-review-v2.md`. That review carries forward as explicit scope and sequencing decisions here, the same way the first review did for the original version of this plan.

**Relationship to Phase 5:** continues directly from it, unchanged. Phase 5 made every source type reachable from a real route and proved the MCP/A2A/REST agent surface works end-to-end with real protocol clients. Nothing here revisits that work.

**Decisions carried in from the updated gaps document, not re-litigated here:**
- One dim instance per tenant, each with its own Postgres database. A "domain" keeps its original meaning inside a tenant's dim — a business area such as `finance` or `sales` — not a synonym for tenant.
- Tenant identity, sign-in, roles, provisioning, fleet monitoring, webhook routing to the right instance, the token broker service itself, the central function catalog, and durable execution of workflows are all the harness's responsibility. None of them are dim milestones in this plan.
- OAuth goes through self-hosted Nango, run by the harness, sitting behind the harness's own token broker. dim never holds Nango's secret key — it authenticates to the broker with a per-instance credential and gets tokens back scoped to its own tenant's connections.
- The record of truth for a tenant's connections, routes, and function registry is that tenant's own Postgres database — not a shared multi-tenant schema, and not GitOps, though routes can still export to YAML for audit.
- The first pilot workflow is receivables (chasing overdue invoices); the first vendor templates are QuickBooks Online, Xero, Gmail/Microsoft 365, and Stripe.
- dim hosts each tenant's function registry directly: that tenant's private functions, plus pinned copies of shared or platform functions pulled from the harness's central catalog. The catalog itself lives in the harness, not in any single dim instance.

**Explicitly preserved, not retired by this pivot:** dim's existing domain-scoped isolation primitives (`internal/secrets`'s fail-closed resolver, `internal/tenant`'s per-domain rate limiting and worker slots) are unaffected by this plan. They remain available to any dim deployment — standalone, customer-hosted, or otherwise — that wants multiple isolated domains inside one instance. The harness's one-instance-per-tenant choice means it doesn't currently exercise that capability for cross-tenant isolation, not that the capability is being removed or deprioritized.

**Not in this plan:** the meaning/term registry (`design/roadmap.md`) stays deferred. Item 11 of the gaps document — "a home for meanings" — is explicitly conditional on where the harness decides that registry should live; if it lives inside dim, it's domain-scoped within one tenant's instance (no tenant dimension needed, since each dim already serves exactly one tenant), gated on Phase 8's per-instance Postgres existing rather than on any tenant model. `design/roadmap.md` is updated separately to reflect this.

---

## Phase 6 — Baseline Measurement & Delivery/Ingress Safety (P0)

**Why this is first:** item 0 has to run before anything else because its numbers are what decide how aggressive Phase 8's scale-to-zero work needs to be, and because the whole one-instance-per-tenant economics only works at small-business prices if a quiet instance is cheap. Items 1 and 2 are unchanged, carried straight over from the original Phase 6: without them dim can't deliver data anywhere but a local file, and its one network ingress path accepts input from anyone who finds the URL.

### M6.0 — Measure idle footprint and cold start

**Scope:**
- Run a dim instance with roughly 5 routes configured and measure idle memory, idle CPU, and cold-start time (process start to first message handled).
- Record the numbers in `docs/`, along with a list of any obvious startup costs found along the way — eager adapter connections, schema compilation, OpenTelemetry setup, or anything else that runs at startup regardless of whether the instance is about to be used.

**Acceptance criteria:**
- Numbers are measured against a real running instance, not estimated from reading the code.
- Each listed startup cost has a rough fix-effort estimate attached, so Phase 8's M8.5 can be scoped against real targets rather than guessed ones.

### M6.1 — Build sinks from config

**Scope:**
- Add a sink registry mirroring `buildSourceAdapter` (`internal/factory/sources.go`): read each sink's declared `type`, dispatch to the matching constructor (`file`, `http`, `kafka`, `database`, `s3`, `amqp`), resolve credentials through the same secret resolver Phase 5 wired up for sources.
- An unknown or unbuildable sink type fails at config load, not at first message.
- Extend the schema/factory drift test pattern to sinks: the schema's sink `type` enum must list only types the factory can actually build, checked automatically.

**Acceptance criteria:**
- Each route's output and error sinks are built from their declared `type` — proven by running a route against each of the six sink types and confirming the message actually lands there, not by a unit test with a mocked constructor.
- An unknown sink type, or a type the factory can't build, is rejected at config load with a clear error.
- One live-pipeline integration test per sink type.
- A test fails if the schema's sink enum and the factory's buildable types drift from each other.

### M6.2 — Authenticate inbound HTTP and verify webhook signatures

**Scope:**
- Add an `auth` block to the HTTP source config with three modes: `jwt` (reuse the existing `authz.JWTValidator`, already present but unwired), `hmac` (configurable header, algorithm, encoding, secret ref, optional timestamp header and tolerance), `static_token`.
- Default is reject: a route with an HTTP source and no `auth` block fails validation unless it explicitly sets `auth: none`.
- Ship presets for Shopify (`X-Shopify-Hmac-Sha256`, base64) and Stripe (`Stripe-Signature`, with timestamp) as named configurations over the generic `hmac` mode.
- The harness's ingress is responsible for routing each tenant's webhooks to that tenant's dim instance; dim still verifies every webhook itself regardless of what routed it there.

**Acceptance criteria:**
- HMAC comparison runs in constant time, against the raw request body.
- A request outside the configured timestamp tolerance is rejected — proven with a replayed, correctly-signed-but-stale request.
- Tests cover: missing signature, bad signature, stale timestamp, valid request — for both the generic HMAC mode and each vendor preset.
- A route with no `auth:` block and an HTTP source fails config validation with a message naming the missing block.

---

## Phase 7 — Pilot Enablement (P1)

**Why this order:** these four milestones turn "dim can move data safely" into "dim can run the receivables pilot." They depend on Phase 6 but not on each other in a strict chain.

**Sequencing note, carried forward from the feasibility review:** the gaps document wants M7.2's checkpoint durable in dim's own Postgres, but that schema doesn't exist until Phase 8. There's a real, working Postgres connection pattern already in the codebase (`internal/cluster/lineage_backend.go`'s `PostgresLineageBackend`), which lowers the risk of introducing Postgres at all — but it has no schema-creation or migration step and no live-database test coverage, so it isn't a shortcut around Phase 8's schema work. Rather than pull that work forward, **M7.2 checkpoints to SQLite** (which the lineage store already depends on) for this phase, with an explicit carry-forward task in Phase 8 to migrate that checkpoint onto the real schema once it exists.

**A risk this sequencing choice creates, and that has to be closed before any hosted pilot, not just noted here:** SQLite checkpointing is the right call to keep M7.2 independent of Phase 8, but "checkpoint to SQLite" quietly assumes the file survives between runs. In the hosted single-tenant model, that's not guaranteed — an instance that scales to zero (Phase 8's M8.5) or gets rescheduled onto a different machine can lose its local disk entirely. If the checkpoint file goes with it, the REST source restarts with no cursor. Depending on the vendor API's "modified since" semantics, that's either harmless (it re-reads records M7.2's own dedupe-on-record-ID requirement already catches) or not harmless at all (some APIs treat a missing cursor as "start from now," which **skips** everything that changed while the checkpoint was gone — silent data loss, not a retry). Two acceptable ways to close this, not a third option of leaving it implicit:
- Put the SQLite file on a persistent volume that survives a scale-to-zero cycle and a reschedule onto another machine, and prove it does — not just configure one and assume it holds.
- Or don't ship M7.2 against a vendor with skip-on-missing-cursor semantics in hosted mode until the Phase 8 Postgres migration (the carry-forward task below) has actually landed, so there's no window where the checkpoint can be silently lost.

Either way, add a test that deletes the checkpoint store out from under a running instance and confirms the source recovers by re-reading (safe, if slow) rather than by skipping forward (unsafe) — this needs to be proven by actually deleting the file and observing the recovery behavior, not inferred from reading the pagination/cursor code.

### M7.1 — Upgrade the HTTP sink for real APIs

**Problem:** `HTTPSinkConfig` (`internal/adapters/http/http_sink.go`) has only `URL`, `Timeout`, and `OBO`. No method, headers, auth, retry, or `429` handling.

**Acceptance criteria:**
- Method, headers, and auth (bearer token from a secret ref, or — once M7.3 lands — a token from the broker client) are configurable.
- Failures retry with exponential backoff and jitter, and respect a `Retry-After` response header.
- After N attempts, the message goes to the existing error path, not silently dropped.
- Each request sends an `Idempotency-Key` derived from the message ID.

### M7.2 — Add a pull-based REST source

**Problem:** accounting APIs (QuickBooks, Xero) are best read by polling for changes; no source type does this today.

**Scope:** a new `rest` source type, dispatched through the same `buildSourceAdapter` switch M6.1 extends on the sink side and Phase 5 already built on the source side.

**Acceptance criteria:**
- Runs on a schedule, using a request template with secret and token references.
- Handles cursor, page-number, and link-header pagination.
- Persists a checkpoint (e.g. a "modified since" cursor) **in SQLite** for this phase (see sequencing note above) — a restart neither re-reads nor skips records.
- Respects `429` and `Retry-After`.
- Dedupes on the vendor's record ID.
- Tests run against a stub server, covering pagination, a mid-run restart, and rate limiting.
- **A test deletes the checkpoint file out from under a running instance and confirms the source recovers by re-reading from a safe earlier point, never by silently skipping forward** (see the hosted-disk-loss risk above) — this is a release gate for using this source in hosted mode, not an optional edge case.
- Before this source is used in hosted mode against any vendor whose "modified since" semantics treat a missing cursor as "start from now," either the checkpoint file is on a persistent volume proven to survive a scale-to-zero cycle (Phase 8's M8.5) and a reschedule onto another machine, or the Postgres migration (Phase 8's M8.1 carry-forward) has landed first.

### M7.3 — Add a token broker client

**Why this is smaller than it used to be:** the earlier version of this plan had dim deploying and owning Nango directly. Now Nango and the broker in front of it are both the harness's services; dim only needs a client.

**Scope:** a credential provider that calls the harness's broker and authenticates with a per-instance credential — not Nango's shared secret key, which no tenant's dim instance should ever hold, since that key unlocks every tenant's connections.

**Acceptance criteria:**
- Adapters request a valid access token by connection name.
- A failed/expired connection returns a typed `ErrReauthRequired`, flowing to the error path so the harness can prompt the owner to reconnect — not a generic error indistinguishable from a transient failure.
- dim authenticates to the broker using its own per-instance credential (from its secret provider), never Nango's secret key.
- dim caches a token only briefly, respecting its expiry — not persisted to disk, not held past the request that needed it. State this as a rule the retry/backoff logic in M7.1 has to honor explicitly: a retry re-fetches, it never reuses a captured token.
- Non-OAuth secrets (e.g. webhook signing keys from M6.2) stay in the existing secret providers from Phase 5 — the broker is additive, not a replacement.
- A local dev setup (docker compose) runs Nango plus a stub broker, so this can be developed and tested without the harness's real broker existing yet.

### M7.4 — Add standard schemas and vendor templates

**Scope:** `schemas/canonical/` with versioned JSON Schemas, starting with `Invoice`, `Payment`, `Customer`, `Contact`, then `Bill`, `Vendor`, `Order`, `Product`. `templates/<vendor>/` per vendor, each holding its source config, auth mode, and a JSONata mapping to the standard schema. Primarily content-authoring work against dim's existing contract/translate/registry machinery — the main schedule risk is obtaining real or realistic sandbox payloads from three vendor APIs, not the software itself.

**Acceptance criteria:**
- Templates exist for QuickBooks Online and Xero (invoices, payments, customers) and Stripe (payments, invoices).
- Each mapping has golden-file tests built from scrubbed real payloads.
- Every mapped record passes its standard contract.
- A test proves a QuickBooks invoice and a Xero invoice for the same business facts produce the same standard `Invoice`.

---

## Phase 8 — Hosted Single-Tenant Operation (P1)

**Why this is so much lighter than the old Phase 8:** the previous version of this plan spent most of its length on a tenant isolation test suite, because introducing a brand-new scoping dimension (tenant-over-domain) inside dim and proving no leakage across it was judged — correctly, based on how long the equivalent domain-only guarantee took to get right the first time — as the single riskiest piece of work in the whole plan. That work is gone. Each dim instance now serves exactly one tenant, so there's no cross-tenant boundary inside dim to prove safe. What's left is a genuinely smaller problem: making one instance well-behaved as a member of a fleet.

**Why it's still split into sub-milestones rather than left as one unit:** even without the isolation burden, this bundles a schema with migrations, a full management API that has to match file-load validation exactly, a hot-reload mechanism change, a set of fleet-operability hooks, and scale-to-zero behavior — five separable correctness claims. Each has independently been a source of real bugs elsewhere in this project (hot reload took two remediation rounds to actually fix; validation parity between a runtime path and a file-load path is the same "agents get no shortcut" guarantee Phase 4's Track C work had to re-prove more than once). Splitting them keeps each one reviewable and individually provable, rather than accepting one bundled claim of "done."

### M8.1 — Postgres schema and migrations for connections, routes, and route status

**Acceptance criteria:**
- Postgres tables for connections, routes (with versions), and route status, in that instance's own database.
- A migration mechanism that runs on process start, idempotently.
- **Carry-forward from M7.2:** migrate the REST source's SQLite checkpoint storage onto this schema once it exists, so there's exactly one place pull-source state lives going forward. This isn't just tidiness — M7.2 flags that a SQLite checkpoint on local disk can be silently lost when an instance scales to zero (M8.5) or is rescheduled onto another machine, which for some vendors' "modified since" semantics means skipped records rather than a harmless re-read. Treat this migration as removing that risk outright, not as a storage-engine preference.
- Routes can optionally be exported to YAML for audit — a read path only; Postgres remains the record of truth.
- Note for whoever builds this: the existing `internal/cluster/PostgresLineageBackend` is a real, wired Postgres connection pattern already in the codebase, but it has no migration tooling of its own and no live-database test coverage — useful precedent for the Go-level plumbing, not a shortcut for the schema-lifecycle work this milestone actually needs to do.

### M8.2 — Authenticated management API

**Acceptance criteria:**
- An authenticated API, exposed over MCP and REST, to create, update, and disable connections and routes.
- Runs the exact same validation a file-loaded route goes through today — proven by a test that feeds the same invalid route through both paths and confirms both reject it the same way, not just that each path has its own validation logic.
- Only the harness's control plane calls it, authenticating with the per-instance credential — no separate, weaker auth path for "internal" callers.

### M8.3 — Hot reload on database change notifications

**Acceptance criteria:**
- Hot reload moves from the current SIGHUP-driven file watch to `LISTEN/NOTIFY` or polling against the Postgres schema from M8.1.
- A route created or changed through M8.2's API takes effect without a process restart, proven by execution — create a route via the API, send it a message, confirm it's processed, with no SIGHUP or restart involved anywhere in the test.
- YAML files still work as a config source, so standalone and customer-hosted dims behave exactly as they do today.

### M8.4 — Fleet operability hooks

**Acceptance criteria:**
- Health and readiness endpoints that reflect real instance state (not just "process is running" — readiness should fail if the instance can't reach its own Postgres).
- A version/build endpoint.
- Graceful drain on shutdown: in-flight messages finish before the process exits, proven with a test that sends a shutdown signal mid-processing and confirms no message is lost or double-processed.

### M8.5 — Scale to zero

**Acceptance criteria:**
- Cold start and idle footprint meet the targets set after M6.0's measurement.
- The instance starts fast and avoids connecting to idle sources until they're actually needed.
- The harness can wake a scaled-to-zero instance with a webhook or a scheduled tick, proven by actually scaling an instance to zero and sending it a real webhook.
- **This is the exact scenario M7.2 flags as a data-loss risk for the REST source's checkpoint:** before this milestone's scale-to-zero behavior goes live for any tenant using M7.2's REST source, confirm that tenant's checkpoint either lives on a persistent volume proven to survive the cycle, or has already migrated onto this milestone's Postgres schema (M8.1). Don't close this milestone as "done" while a hosted tenant could scale to zero and silently lose pull-source progress.

### M8.6 — Read tools for the harness

**Depends on:** M7.4 (canonical schemas need to exist to have something to query) and M8.1–M8.2 (the connection/route model needs to exist to scope the query by).

**Scope:** MCP tools (and A2A skills) the harness calls — `list_records(schema, filter, since)`, `get_record(schema, id)`, `get_lineage(record_id)` — as new operations on the same reflection-generated operation-handler pattern Phase 5 proved works end-to-end with real MCP and A2A clients.

**Acceptance criteria:**
- Every call authenticates with the per-instance credential and goes through the existing policy layer, failing closed.
- A conformance test runs against an official MCP client SDK in CI — the same technique that produced the strongest verification result in this project's history becomes a permanent fixture here, guarding against hand-written protocol code drifting from spec.

---

## Phase 9 — Function Registry & Sandboxed Execution (P1, after Phase 8)

**Why this is its own phase, not folded into Phase 8 or left as a single item:** this is two genuinely separate L-sized efforts wearing one label in the source document. The registry half is a metadata and governance system with no existing analog in dim. The sandboxing half is, in substance, a full rewrite of `internal/expr/wasm_runtime.go` — today a Phase 1 stub with one shared runtime instance reused across every call, no memory or time limit of any kind, and no way for a function to accept or return anything but a bare number. Splitting them means the registry can be built and reviewed against a stubbed executor, and the sandboxing rewrite can be built and tested against a registry of exactly one hardcoded function, instead of forcing both through review as one unit.

### M9.1 — Function registry and metadata

**Scope:**
- Postgres tables for functions and their versions, each manifest holding: name and plain-language description; input/output types as standard schema references (`Invoice[]` and so on); side effects (`pure` or `effectful`), required tools, and risk class; tests (worked examples); origin (author or agent, model, prompt, authoring session); scope (`run`, `tenant`, `shared`, `platform`); semantic version; and the content hash of the compiled module.
- Module bodies stored by content hash.
- Shared and platform functions pulled from the harness's central catalog by hash, with signature verification before storage — an unsigned shared module is never run.
- Search by input/output type and by description, across local and pinned functions, for the harness's authoring agent to check before writing new code.
- Workflow versions pin functions by hash; upgrades are opt-in, or automatic only for patch versions that pass this tenant's recorded test cases.
- Per-function fingerprints and usage counters (calls, success rate, model calls avoided), exposed for the harness to collect — metadata only, never records or tenant data.
- Lineage records the function hash that produced each record.

**Acceptance criteria:**
- An unsigned or tampered shared module is refused at storage time, not at call time.
- A function search by input/output type returns both locally-authored and pinned-shared functions.
- A workflow pinned to a function hash keeps running that exact version after a newer one is published, until explicitly upgraded (or auto-upgraded under the stated patch-version rule).
- A lineage query for any record produced by a function shows the function's content hash.

### M9.2 — Sandboxed execution engine

**This milestone's acceptance criteria are a gate, not a checklist to work through in order.** Every one of them is an adversarial claim — "a module cannot do X" — and this project's own history (the AMQP fix that turned out to be test-only, the S3 empty-object test that only runs with a live LocalStack and is skipped in CI otherwise) is exactly the record of why a claim like that needs to be demonstrated by actually trying to do X and watching it fail, not inferred from the implementation looking correct or from a mocked unit test passing. The four tests below are the adversarial suite this milestone is not done without, in roughly the order a reviewer should ask to see them run: state does not survive between calls; a module cannot reach the network or the filesystem; an infinite loop is stopped at its deadline; a memory bomb is stopped at its cap. None of the rest of this milestone's scope — the registry integration, the structured I/O, the concurrency cap — should be treated as reducing the bar on these four, since they're the actual boundary between a tenant's own data and arbitrary code, whether a human or an agent wrote it.

**Scope — this replaces, not patches, the current `wasm_runtime.go`:**
- Compile once per content hash, cache the `CompiledModule`, but instantiate a fresh module for every call — never reuse an instance, so no memory or global state survives between calls.
- A memory cap (`WithMemoryLimitPages`) and a deadline (a context built with `WithCloseOnContextDone(true)`) on every call, plus a cap on output size.
- Host functions only through governed paths: `get_record`, `call_tool`, `lookup_term` and similar go through the existing policy layer and the fail-closed resolvers, not direct access.
- No direct I/O: no WASI filesystem, network, clock, or randomness unless explicitly granted. Effectful functions act only through `call_tool`, so permissions, approvals, and audit still apply the same way they do to anything else effectful in dim.
- Structured inputs and outputs: arguments and results are JSON, passed through linear memory, checked against the manifest's input/output contracts from M9.1.
- A concurrency cap per domain, so one workflow's function calls can't starve the instance's other work.

**Acceptance criteria — each needs to be proven by actually running the scenario, not asserted by a passing unit test with a mock:**

The adversarial gate (the four tests referenced above — this milestone is not done without all four, demonstrated against the real executor, not a stand-in):
1. A test writes state to a global in one call and proves it's gone in the next call to the same function — not just a different function, the *same* one, called again.
2. A test gives a function no entry in its manifest for network, filesystem, clock, or randomness, and proves an attempt to reach any of them fails rather than silently succeeding or silently no-opping.
3. A test runs a deliberately infinite loop and proves it's stopped at its configured deadline, with the instance's other in-flight calls unaffected.
4. A test runs a deliberate memory bomb and proves it's stopped at its configured cap, with the instance's other in-flight calls unaffected.

Additional acceptance criteria:
- An unsigned or tampered shared module is refused (shared with M9.1's acceptance criteria — this is the same guarantee checked from the execution side).
- A benchmark measures instantiate-per-call overhead and confirms it stays within budget for a single workflow step — this is a real behavior change (per-call instantiation is slower than the current reuse-forever approach) and needs a number attached, not an assumption that it's fine.

---

## Phase 10 — Hygiene (P2, fold in opportunistically, not a gate on anything above)

### M10.1 — Fix the impact index's connection references

**Problem:** confirmed directly in `internal/lineage/impact_index.go` — a `translate` step with a dynamic JSONata expression creates a `connection`-type `ImpactReference` with `TargetName` left at its zero value (`""`), filed under `ConnectionReferences[""]` and invisible to a query on a real connection name. An `Uncertainty` string is already attached to this reference ("expression contains JSONata; actual references cannot be determined statically") — the bug is narrowly that it's indexed under an empty key, not that the uncertainty goes unrecorded.

**Acceptance criteria:** either the connection name is genuinely extracted, or the existing uncertainty-marked reference is made visible to a query on any named connection, rather than only to a query on the empty string. A test queries a named connection and sees the uncertainty rather than silent omission.

### M10.2 — Make the README match reality

**Problem:** confirmed directly — the status line still reads only through "Phase 4 Remediation Complete" and doesn't mention Phase 5, even though Phase 5 was already merged. Roughly 40 milestone/status `.md` files clutter the repo root.

**Acceptance criteria:**
- A short "what runs today" table (sources, sinks, agent transports) in the README, checked in CI against the factory's own buildable-type registries from M6.1 and Phase 5.
- Milestone and status files moved to `docs/history/`.

### M10.3 — A home for meanings

**Retired 2026-12-24.** The harness decided meanings live in its own semantic layer (harness ADR 0016). See `design/phase-11-implementation-plan.md`, which picks up the records and reads the harness needs instead. The text below is kept as history.

**Only needed if the harness's meaning/term registry ends up living inside dim** — hold this until the harness's own design settles where it lives. If it does land here, it's domain-scoped within one tenant's instance (no tenant dimension needed, since each dim already serves exactly one tenant):

**Acceptance criteria:**
- A `TermStore` providing `Resolve(domain, term)`, copying the fail-closed design of the existing secret store, with errors that distinguish "not defined here" from "defined only in another domain."
- The impact index gains a `term` target type, mirroring the existing `connection`/`step-type` types, so redefining a term lists the routes and contracts that depend on it.
- Terms are stored in the instance's own Postgres (from Phase 8's M8.1), the same place routes live.
- See `design/roadmap.md`'s meaning-registry entry for the fuller design rationale (verifiable/auditable/reproducible justification, the temporal-dimension requirements for grants that have to survive a durable-execution resumption gap) — none of that is dim-specific, and most of it concerns the harness's design more than dim's, but the data-model shape it describes is what this milestone would build if the decision lands here.

---

## Retired from the previous version of this plan

- **The tenant-over-domain Postgres schema, the runtime route/connection API scoped by tenant, and the tenant isolation test suite** (the old Phase 8's M8.1–M8.4) are fully retired, not deferred. The harness's one-instance-per-tenant decision means there is no cross-tenant boundary inside dim for any of this to protect. dim's existing domain-scoped isolation stays as it is (see the preserved-capability note above) but gains no new tenant layer.
- **The durable-execution prototype** (the old Phase 8's M8.5) is retired from dim's roadmap entirely — durable execution is now explicitly the harness's responsibility. The design principle that milestone was meant to establish ("no workflow step relies on an agent's memory of a prior approval; every resumption re-resolves fresh from a store") is still correct and still worth the harness team having, but it's their milestone to own, not dim's.

## Deferred, not part of this plan

The meaning/term registry (`design/roadmap.md`) stays off this plan, pending the harness's own decision on whether it lives inside dim at all. If it does, M10.3 above is where it would be scoped; `design/roadmap.md` is being updated to drop its dependency on a tenant/domain Postgres model that is no longer coming, in favor of a dependency on Phase 8's per-instance Postgres instead.
