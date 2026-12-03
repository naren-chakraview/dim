# Management API

The management API creates, updates and disables connections and routes in the instance
database. It is for the harness's control plane. It is off unless configured.

## Configuration

| Setting | Meaning |
| --- | --- |
| `DIM_MANAGEMENT_ADDR` | Listen address, e.g. `127.0.0.1:8090`. Unset means the API does not run. |
| `DIM_MANAGEMENT_TOKEN_SECRET` | Name of the secret holding the instance credential. |
| `DIM_MANAGEMENT_DOMAIN` | The instance's secret domain; the credential is read only from it. |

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

## Route documents

A route is validated the way a file is: parsed, schema-checked, auth-checked, then given the
daemon's load-time checks (sink and source types, REST options, and that each route's source and
error target are defined). A document must:

- define exactly the route it is sent under;
- not use `imports`, because the API has no file to resolve them against; inline the fragment.

A refused document is not written, and the stored version stays as it was.

## What it does not do yet

- A running `dimd` does not pick up a write until its next reload. Hot reload on database
  changes is M8.3.
- The API stores routes, not their sources and sinks. A route written through it must name
  sources and sinks that exist in the instance's files; that is checked where the document is
  validated, but the stored record holds only the route.
