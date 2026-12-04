# Management API

The management API creates, updates and disables connections and routes in the instance
database. It is for the harness's control plane. It is off unless configured.

## Configuration

| Setting | Meaning |
| --- | --- |
| `DIM_MANAGEMENT_ADDR` | Listen address, e.g. `127.0.0.1:8090`. Unset means the API does not run. |
| `DIM_MANAGEMENT_TOKEN_SECRET` | Name of the secret holding the instance credential. |
| `DIM_MANAGEMENT_DOMAIN` | The instance's secret domain; the credential is read only from it. |
| `DIM_MANAGEMENT_ROLES` | Comma-separated roles the credential holds. Unset means none, so record reads are denied. |

The API also needs `DIM_DATABASE_URL`. If `DIM_MANAGEMENT_ADDR` is set and any of these is
missing, `dimd` refuses to start and names the setting. There is no unauthenticated fallback.

The credential is read from the secret provider on every request, so a rotated secret takes
effect without a restart. If it cannot be read, or is empty, every request is refused with 503.

## Authentication

Every REST and MCP request carries `Authorization: Bearer <instance credential>`. A missing or
wrong token gets 401. REST and MCP share one check; no internal caller gets a weaker path.

## REST

| Method and path | Body | Result |
| --- | --- | --- |
| `PUT /v1/connections/{name}` | `{"kind": "...", "settings": {...}}` | Creates or replaces, and enables. |
| `POST /v1/connections/{name}/disable` | none | Disables; the connection is kept. |
| `PUT /v1/routes/{name}` | a route document (YAML) | Validates, then records a new version if the route changed. Re-enables a disabled route. |
| `POST /v1/routes/{name}/disable` | none | Disables; versions are kept. |

Refusals are 422 with `{"error": ..., "code": "validation_failed"}`. The error text is the same
text the daemon gives for the same document in a file.

## MCP

`POST /mcp` speaks JSON-RPC 2.0 with `initialize`, `tools/list` and `tools/call`. The tools are
`put_connection`, `disable_connection`, `put_route` and `disable_route`. They call the same code as
the REST routes.

### Record reads

`list_records`, `get_record` and `get_lineage` read the records a route keeps (its `records` block).
They need the `records:read` role in `DIM_MANAGEMENT_ROLES`. Without it every read is refused with
`read denied`, before the database is consulted. Other roles do not grant reads.

`get_lineage` reports the route, route version and contract version dim recorded on delivery
(`basis: dim_capture`). It is dim's first observation, not the source's own lineage.

## Route documents

A route is validated the way a file is: parsed, schema-checked, auth-checked, then given the
daemon's load-time checks (sink and source types, REST options, and that each route's source and
error target are defined). A document must:

- define exactly the route it is sent under;
- not use `imports`, because the API has no file to resolve them against; inline the fragment.

A refused document is not written, and the stored version stays as it was.

## When a change takes effect

A running `dimd` checks the database for route changes every `DIM_ROUTE_POLL_INTERVAL` (default
`2s`; `0` turns the check off). A route the API creates, changes or disables is applied at the next
check, with no restart and no SIGHUP. See `docs/instance-database.md`.

A route that needs a restart is refused, and the refusal is logged once: a new source, a new error
sink, or a changed `error_path` on a running route.
