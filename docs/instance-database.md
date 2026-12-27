# Instance database

Each dim instance has its own Postgres database, set by `DIM_DATABASE_URL`. When it is set,
`DIM_FUNCTION_TRUST` must be set too: a list of signer keys, or `none`. dim refuses to start
otherwise (see [FUNCTIONS.md](FUNCTIONS.md)). dim creates its
tables there; it does not create the database. Without the variable, a config with a pull
(`rest`) source fails to build and names the setting. Other configs run as before.

```sh
export DIM_DATABASE_URL='postgres://dim:…@host:5432/dim_instance?sslmode=require'
dimd start route.yaml
```

## What is stored

| Table | Holds |
| --- | --- |
| `connections` | Named external systems. Settings hold non-secret values only; a secret is a `${SECRET:...}` reference. Written by the management API (Phase 8, M8.2). |
| `routes` | Each route's versions. A version is recorded when a route's hash changes. The hash covers every setting of the route (`docs/decisions/0009-route-version-covers-every-setting.md`). So a route that changes and changes back gets a new version. |
| `route_status` | Each route's current version, and whether it is `active` or `stopped` in its file. |
| `source_checkpoints`, `source_seen` | A pull source's cursor and the records it has emitted. This replaces the SQLite checkpoint file. |
| `records` | Messages delivered to a route's sinks, kept for routes with a `records` block, for their retention window. Read by the management API's record tools (`records:read` role). |
| `function_modules`, `functions`, `function_versions`, `function_usage`, `function_pins`, `function_upgrade_attempts` | The function registry (M9.1): content-addressed signed modules, their versions, usage counters, route pins to exact module hashes, and automatic patch-upgrade attempts. See [FUNCTIONS.md](FUNCTIONS.md). |

Migrations run on every start. They are idempotent, applied in order, and serialised by an
advisory lock, so instances starting together do not conflict.

## Routes and reloads

- At start, the daemon records each route it built. A route whose definition is unchanged is not
  re-recorded. A route dropped from the file is marked `stopped`; its history is kept.
- On SIGHUP, only the routes that the reload actually applied are recorded. A route refused for
  needing a restart keeps its recorded version.
- `dimctl route export <route>` prints the current recorded definition as YAML, for audit. The
  output is a fragment (`routes: {name: spec}`), not a runnable file, and it does not include the
  sources and sinks the route names. Loaded back, it has the same version hash as the record.

## Runtime changes

With a database, `dimd` checks it at start, before its sources run, and then every
`DIM_ROUTE_POLL_INTERVAL` (default `2s`; `0` disables the repeated check). A route written through the management API is started, changed, or stopped at the
next check. No restart and no SIGHUP are needed.

- A route whose source or sinks are not already running needs a restart. It is refused and
  logged, not half-started. So is a change of `from`, `domain`, `sinks` or `error_path` target on a running
  route. The management API refuses such a write before it is stored.
- A route that keeps records under a canonical name without checking them strictly is refused, and logged, also
  when it was written before that rule. See `docs/decisions/0008-kept-records-are-checked.md`.
- The YAML file still works. It is read at startup and on SIGHUP, and its routes are recorded as
  their new versions. Between those reads the database decides what runs.
- A route the file defines is stopped when the file drops it. A route written through the API is not
  stopped by a file read that does not list it; disable it through the API instead.
- Without `DIM_DATABASE_URL`, nothing changes: routes come from the file, a SIGHUP takes over changed
  routes, and a route the file adds needs a restart.

## Health, readiness and shutdown

`dimd` serves these on the probe listener (`DIM_OPS_ADDR`, default `:8081`, all interfaces). The debug
endpoints are on a separate loopback-only listener (`DIM_VIEWER_ADDR`, default `127.0.0.1:8082`). See
`docs/decisions/0001-split-probe-and-debug-listeners.md`.

- `GET /health`: liveness. `200` while the process answers, whatever the database or draining state.
  Orchestrators should restart on this, not on `/ready`.
- `GET /ready`: readiness. `200` when the instance is running and, with a database, its own database
  answers a ping (bounded at 2s). `503` while draining, or when the database check fails. The body
  names the failed check (`checks.database` or `checks.lifecycle`) and never the cause, because a
  database error can carry a host or a user name.
- `GET /version`: `version`, `commit`, `build_date`, `go_version`. Set `version`, `commit` and
  `build_date` at link time with `-ldflags "-X github.com/naren-chakraview/dim/internal/ops.Version=..."`
  (likewise `Commit`, `BuildDate`). Unset, `commit` comes from the Go build info when present.

On SIGTERM or SIGINT, the instance stops being ready at once and finishes the work it has accepted:

1. Sources stop taking new input. A message refused after this point gets no `2xx`, so the client
   knows to retry it.
2. Routers forward what they hold, and each route's executors finish their queued and in-flight
   messages.
3. Sinks write everything they hold, then stop.

Shutdown waits at most 30s for this. Messages that were accepted (`2xx`) reach their sink exactly
once. The live test `TestShutdownMidProcessingLosesNoAcceptedMessage` checks this with a slow sink
and a SIGTERM sent mid-flight.

## Pull-source state

A `rest` source keeps its cursor and dedupe records in `source_checkpoints` and `source_seen`.
If the checkpoint row is removed while the daemon runs, the source re-reads from `start_from`:
records it already emitted are not emitted again, and the records that arrive meanwhile are. It
never skips forward. This is proven against a live database by
`TestPostgresCheckpointRowDeletedRereadsWithoutSkipping`.

## Running the database tests

The schema and state tests run against a real Postgres. Set `DIM_TEST_DATABASE_URL` to a server
you can create schemas on; without it those tests skip.

```sh
docker run -d --name dim-test-pg -p 127.0.0.1:5433:5432 \
  -e POSTGRES_DB=dim_test -e POSTGRES_USER=dim_test -e POSTGRES_PASSWORD=test_password postgres:16-alpine
DIM_TEST_DATABASE_URL='postgres://dim_test:test_password@127.0.0.1:5433/dim_test?sslmode=disable' go test ./internal/pgstore ./internal/adapters/rest
```
