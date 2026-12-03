# Instance database

Each dim instance has its own Postgres database, set by `DIM_DATABASE_URL`. dim creates its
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
| `routes` | Each route's versions. A version is recorded when a route's canonical hash changes, so a route that changes and changes back gets a new version. |
| `route_status` | Each route's current version, and whether it is `active` or `stopped` in its file. |
| `source_checkpoints`, `source_seen` | A pull source's cursor and the records it has emitted. This replaces the SQLite checkpoint file. |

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
