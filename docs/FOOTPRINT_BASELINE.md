# dim footprint baseline (M6.0)

Measured on a real running `dimd` process, not estimated from code. These are the
targets Phase 8's M8.5 (scale to zero) is scoped against.

## Method

- Binary: `go build ./cmd/dimd` at `1ee15c2` (go1.27.4, linux/amd64).
- Config: `examples/footprint/five-routes.yaml` — five routes, one shared HTTP source
  (`/ingest`), file sinks for `output` and `errors`, no observability block (tracing
  and metrics off).
- Harness: `scripts/measure-footprint.sh <dimd> <config> <runs> <idle-seconds>`.
  Per run it starts `dimd start`, waits for the listener, sends one real message
  (`X-Route: route-2`, `amount: 150`), waits for it to land in the output sink, then
  idles with no traffic and samples `/proc/<pid>/status` (VmRSS, Threads) and
  `/proc/<pid>/stat` (CPU ticks).
- Command: `scripts/measure-footprint.sh .superpowers/measure/dimd examples/footprint/five-routes.yaml 3 30`
- Environment: WSL2 (Linux 6.18), 32 logical CPUs, 32 GiB RAM. Numbers are for this
  machine; re-run on the target hardware before relying on absolute values.

## Results (3 runs, 30 s idle each)

| Metric | Run 1 | Run 2 | Run 3 | Median |
|---|---|---|---|---|
| Cold start: process start → listener accepting | 125 ms | 138 ms | 122 ms | **125 ms** |
| Cold start: process start → first message handled (in sink) | 131 ms | 143 ms | 128 ms | **131 ms** |
| Idle RSS | 29.9 MB | 29.3 MB | 29.7 MB | **29.7 MB** |
| Idle OS threads | 16 | 13 | 15 | **15** |
| Idle CPU (30 s window) | 0.000 % | 0.000 % | 0.000 % | **0.000 %** |

Idle CPU reads 0 because `/proc` CPU accounting has 10 ms tick resolution and the
process consumed no ticks in 30 s. Read it as "below 0.01 %".

Raw output: `.superpowers/measure/run-committed-fixture.txt` (workspace, not committed).

### Not measured (be explicit about these)

- **Adapters that need a live broker or database** (AMQP, Kafka, database, S3, SFTP).
  No broker was running in this environment. The numbers above cover HTTP + file only.
- **Tracing and metrics enabled.** The fixture has no observability block. Enabling
  metrics adds the startup sleep listed below.
- **Phase 8 targets for scaled-to-zero instances** need a second measurement once
  adapters with eager connections are in the config.

## M8.5 re-measurement: broker-backed output, before and after

The first gap the baseline named was item 1 (eager broker connections). This measured the shape
that has one: an HTTP source whose output is an AMQP sink (RabbitMQ 3.13 at localhost:5672), with
the error path on a file. Fixture: `examples/footprint/amqp-output.yaml`. Each binary ran three
cold starts, with 10 s idle and no traffic after each start.

| Metric | origin/master (eager) | this branch (lazy) |
|---|---|---|
| Cold start: process start → listener accepting, runs 1/2/3 | 121 / 124 / 124 ms | 124 / 118 / 141 ms |
| Idle RSS, runs 1/2/3 | 29.9 / 29.8 / 30.2 MB | 28.8 / 28.8 / 28.8 MB |
| Established connections to the broker while idle | 2 | 0 |

- **Item 1 (AMQP sink connects on first write):** the idle sink holds no broker connection, and
  idle RSS is about 1.1 MB lower. Cold start is unchanged: the sink's dial was not on the
  listener's critical path. The dial is now paid by the first message instead.
- **Item 2 (100 ms metrics sleep):** removed, and the listener is bound before the start
  function returns. This shape has metrics off. **Not measured end to end**: the route schema
  (`schemas/route.schema.json`) has no `observability` key, so a schema-valid config cannot
  enable metrics. The loader's struct accepts the key. That mismatch predates M8.5.
- **Item 3 (viewer always on :8081):** deferred; see the ledger.

**Scale-to-zero acceptance is not met by this table.** The milestone requires an instance scaled
to zero and woken by a real webhook. That needs a hosting target, which the plan does not name.
The numbers above are the in-repo part only.

## Measurement pitfalls found along the way (for whoever re-runs this)

- **Connect-probing a not-yet-listening port hangs on WSL2.** A refused TCP connect
  to `127.0.0.1` blocked for more than 30 s in this environment, so a `/dev/tcp`
  readiness probe reported ~1 s of "startup" that was really probe latency. The
  script reads the kernel's LISTEN state from `/proc/net/tcp{,6}` instead. Kernel
  listen-time (via `strace -e trace=bind`) confirmed ~150 ms to bind.
- **Schema path is cwd-relative.** `dimd` loads `schemas/route.schema.json` relative to
  its working directory, so the daemon must start from the repo root. The script
  rewrites sink paths into a per-run temp directory instead of changing directory.
- **Filter and translate expressions read `body.*`.** The step context is
  `{body, headers, metadata}` (`internal/steps/filter.go:37`). A bare `amount` is
  undefined, the filter returns nil, and the message is silently dropped, while the
  viewer reports it as `success`. Quoted keys are also required in `translate`
  (`{"r": 2}`, not `{r: 2}`) — a bare key is a JSONata field lookup and fails with
  `object key r does not evaluate to a string`.
- **Both `examples/test-route.yaml` and `examples/dual-route.yaml` use bare `amount`**
  in their expressions, so their messages are silently dropped. This is a defect in
  the examples, not the engine. See Phase 10 M10.2.

## Startup costs found, with fix-effort estimates

Ordered by how much they matter to scale-to-zero. Effort is a rough developer-day
estimate, not a commitment.

| # | Startup cost | Where | Measured? | Fix effort |
|---|---|---|---|---|
| 1 | **Eager broker/database connections at construction.** AMQP source and sink `amqp.Dial` in the constructor; database source and sink `db.Ping` in the constructor. An idle instance connects to its sources whether or not they are needed. | `internal/adapters/amqp/amqp_source.go:75`, `amqp_sink.go:71`, `internal/adapters/database/database_source.go:73`, `database_sink.go:69` | No (no broker) | **S (~1 day)**: move connect into `Start` with lazy first-use retry. This is the largest item for M8.5's "avoid connecting to idle sources". |
| 2 | **Fixed 100 ms sleep in metrics startup** ("give server time to start"). Runs only when metrics are enabled. | `internal/daemon/executor.go:100` | No (metrics off in fixture) | **XS (<1 h)**: bind the listener synchronously and return; drop the sleep. |
| 3 | **Viewer always listens on :8081**, unconditionally at start, even when no one reads it. | `internal/daemon/daemon.go:58` | Included in the 125 ms; not isolated | **XS (<1 h)** to gate it on config. Also reduces the open-port surface for M6.2 hardening. |
| 4 | **Route schema read and compile on every config load.** 17 KB schema, compiled with `santhosh-tekuri/jsonschema/v5`. | `internal/config/loader.go:103–139` | Yes: `dimd validate` (config load only) takes 10 ms wall | **XS** to cache the compiled schema per process. Not worth doing for cold start (10 ms). |
| 5 | **Go package init** for kafka-go, jsonschema, grpc, protobuf, encoding/gob. Measured with `GODEBUG=inittrace=1`: ~314 init entries, individual inits 0.1–1.7 ms. | all linked packages | Yes, roughly 10 ms total | **M (~3 days)** to drop unused adapters from the default binary (build tags or plugin split). Low value for cold start; defer. |
| 6 | **Pipeline build** (per-route JSONata compile, step build, file-sink open, route-version hash). | `internal/factory/pipeline.go` | Included in the 125 ms; not isolated | **Not worth attacking now**: 5 routes build inside the measured window. Re-measure at 50 routes. |
| 7 | **Tracing provider init.** Struct setup and a debug log; no exporter connection on construction. | `internal/observability/tracing.go:53` | No (tracing off) | **XS**; measure with tracing on before deciding anything. |

## Idle footprint, what it is made of

- 5 routes × 4 workers = 20 worker goroutines blocked on channel receive. No polling.
- No eager connections in this config (HTTP listener + file sinks only), so the
  idle figure is the floor for this shape. Item 1 above will raise it for any
  instance with AMQP or database sources.

## What this means for M8.5

- For an HTTP + file instance with five routes, the measured cold start is ~130 ms to
  first message and idle RSS is ~30 MB at zero CPU. These are the figures M8.5's
  targets get set against; this doc does not set the targets.
- The shape that is **not** covered by these numbers is the one scale-to-zero matters
  most for: broker- or database-backed sources. Item 1 is the first thing to fix and
  the first thing to re-measure.
