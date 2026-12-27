# Management API

The management API creates, updates and disables connections and routes in the instance
database. It is for the harness's control plane. It is off unless configured.

## Configuration

| Setting | Meaning |
| --- | --- |
| `DIM_MANAGEMENT_ADDR` | Listen address, e.g. `127.0.0.1:8090`. Unset means the API does not run. |
| `DIM_MANAGEMENT_TOKEN_SECRET` | Name of the secret holding the instance credential. |
| `DIM_MANAGEMENT_DOMAIN` | The instance's secret domain; the credential is read only from it. |
| `DIM_MANAGEMENT_ROLES` | Comma-separated roles the credential holds. Unset means none, so record and usage reads are denied. Roles: `records:read`, `functions:read`, `usage:report`. |
| `DIM_RECORDS_MAX_ROWS` | The most rows one `aggregate_records` or `query_records` answer has. Default 500. |
| `DIM_RECORDS_TIMEOUT_MS` | The most time one such request may take, in milliseconds. Default 5000. |

The API also needs `DIM_DATABASE_URL`. If `DIM_MANAGEMENT_ADDR` is set and any of these is
missing, `dimd` refuses to start and names the setting. There is no unauthenticated fallback.

The credential is read from the secret provider on every request, so a rotated secret takes
effect without a restart. If it cannot be read, or is empty, every request is refused with 503.

## Authentication

Every REST, MCP and A2A request carries `Authorization: Bearer <instance credential>`. A missing or
wrong token gets 401. All three share one check; no internal caller gets a weaker path.

## REST

| Method and path | Body | Result |
| --- | --- | --- |
| `PUT /v1/connections/{name}` | `{"kind": "...", "settings": {...}}` | Creates or replaces, and enables. |
| `POST /v1/connections/{name}/disable` | none | Disables; the connection is kept. |
| `PUT /v1/routes/{name}` | a route document (YAML) | Validates, then records a new version if the route changed. Re-enables a disabled route. |
| `POST /v1/routes/{name}/disable` | none | Disables; versions are kept. |
| `POST /v1/records/aggregate` | an `aggregate_records` request | See "Totals over records". |
| `POST /v1/records/query` | a `query_records` request | See "Totals over records". |

A route write (`PUT /v1/routes/{name}`, or `put_route` over MCP and A2A) answers with the stored
route and a `warnings` list. A route key the loader does not read is refused, so the list is empty
for any route that is stored; it is kept in the response for future warnings. An unknown key is
refused with an error that names the route and the key, for example
`route "stock-update": unknown key "desc"; check the spelling or remove it`.

Refusals are 422 with `{"error": ..., "code": "validation_failed"}`. The error text is the same
text the daemon gives for the same document in a file.

## MCP

`POST /mcp` speaks JSON-RPC 2.0 with `initialize`, `tools/list` and `tools/call`. The write tools are
`put_connection`, `disable_connection`, `put_route` and `disable_route`. They call the same code as
the REST routes. The read tools are described below.

## A2A

`POST /a2a` takes a JSON-RPC `SendMessage`. The message carries one data part,
`{"operation": "<tool name>", "request": {...}}`, where the operation is any tool above. The answer is
a task: `TASK_STATE_COMPLETED` with the tool's result as its artifact, or `TASK_STATE_FAILED` when the
tool refused, with the refusal in the artifact. An unknown operation is a JSON-RPC error.

`GET /.well-known/agent-card.json` lists each tool as a skill, with the endpoint URL. A2A calls go
through the same role checks and validation as MCP calls.

### Record reads

`list_records`, `get_record` and `get_lineage` read the records a route keeps (its `records` block).
They need the `records:read` role in `DIM_MANAGEMENT_ROLES`. Without it every read is refused with
`read denied`, before the database is consulted. Other roles do not grant reads.

`get_lineage` reports the route, route version and contract version dim recorded on delivery
(`basis: dim_capture`). It is dim's first observation, not the source's own lineage.

### Totals over records

`aggregate_records` filters, groups and measures the kept records of one canonical record.
`query_records` finds the records under a figure, a page at a time. Both are served over REST, MCP and
A2A, and need `records:read`. `design/records-read-api.md` has the request and response, and every rule.
What to know before using a figure:

- **Money needs one currency.** A `sum`, `min`, `max` or `avg` of money is refused unless the request
  filters to one currency or groups by `currency`.
- **Credit notes are not subtracted.** On a record with a `type`, a `sum`, `min`, `max` or `avg` is refused
  unless the request filters to one type or groups by `type`. Subtracting credit notes from bills is the
  caller's step. A `count` is not refused: without `type`, it counts bills and credit notes together.
- **Each record counts once**, at its latest version.
- **`truncated: true` means that whole groups were left out**, never that a total is partial. A request
  that reaches the time limit fails.
- **A null key is a group**: lines with no account, for example, and records with no lines at all, which
  add 0 to `count_lines`.
- **A record missing a field fails the request.** When the latest version of any kept record of that name is
  missing a field its contract requires, every request for that name is refused, and the refusal names the
  record, its route and the field. Such a record was kept before routes had to check theirs. See
  `docs/decisions/0008-kept-records-are-checked.md` for what clears it.
- **A figure covers what dim still keeps.** A record that has not changed for longer than its route's
  `retention_days` is gone from the figures, although a bill may still be owed. Give a route whose records
  feed totals a retention longer than its records stay open. A record deleted in the app counts until its
  retention ends.

Over REST a wrong request is 422, a missing role 403, a kept record that does not fit its contract 409, no
instance database 503, and the time limit 504. Over MCP and A2A each is a tool error with the same text.

### Function usage

`function_usage` takes a function `name` and returns each stored version's counters, keyed by module
hash: `calls`, `successes`, `success_rate` (null until a call has run), and `model_calls_avoided`.
It needs the `functions:read` role. It is metadata only: no records and no tenant data. A call is
counted when it reaches the sandbox.

### Reporting avoided model calls

`report_avoided_model_calls` (MCP and A2A) is how the harness reports model calls it skipped in
favour of a function. It takes `name`, `module_hash`, `correlation_id` and `count` (at least 1). It
needs the `usage:report` role; `functions:read` does not grant it.

- The function must have succeeded for that `correlation_id`. Otherwise it is refused, and nothing is
  counted. Report after the message has completed.
- A repeat with the same count returns `already_recorded` and changes nothing.
- A different count for the same `correlation_id` is refused; the first report stands.
- Successes are kept for 7 days. A report after that is refused.

The total in `model_calls_avoided` is what the harness reported. Successful calls are counted
separately by the function step.

## Route documents

A route is validated the way a file is: parsed, schema-checked, auth-checked, then given the
daemon's load-time checks (sink and source types, REST options, and that each route's source and
error target are defined). A document must:

- define exactly the route it is sent under;
- not use `imports`, because the API has no file to resolve them against; inline the fragment.

Each route's steps are also built, as they are at startup, so a step that does not compile (a
filter or translate expression, a route with two step types) is refused here too. Function steps
must name a function the route pins; that is checked against the database.

What a route keeps is checked too:

- **Records under a canonical name** (the ID of the route's first contract, such as `bill.v1`) must be
  checked against that contract, strictly, before they are kept. The contract needs `strict: true` and the
  schema dim ships, a `contract` step must name it, and no later step may change the record. A file is
  refused for the same reasons, in the same words. See `docs/decisions/0008-kept-records-are-checked.md`.
- **Lineage settings** (`retention_policy`, `retention_policy_expr`, `subject_id_expr`) are refused when the
  instance keeps no lineage (`DIM_LINEAGE_PATH`), and so is a `retention_policy` that is not in
  `DIM_LINEAGE_RETENTION_POLICIES`. A file with such settings runs, with a warning in the log.

A write is stored and takes effect, or is refused with the reason. So these are refused too:

- a key that dim does not read, at any depth in the route, with its place (`error_path.retires`). A file with
  such a key below the top level of a route loads without it;
- a `contract_version` other than the one dim works out. An exported route contains the right one;
- a source, a sink, an `error_path` target or an `on_export_failure` sink that the instance is not running. A
  source or sink added to the config needs a restart first;
- a change of `from`, `domain`, `sinks` or `error_path` target on a running route. Disable the route, and write
  it again once it has stopped. For a route of the file, change the file and restart instead: a disabled route
  starts again only through the API;
- with `DIM_ROUTE_POLL_INTERVAL=0`, a route that the file defines: the file would replace it.

A change of any other setting is a new version. See `docs/decisions/0009-route-version-covers-every-setting.md`.

A write that arrives while the daemon starts waits until the routes run.

A refused document is not written, and the stored version stays as it was.

## When a change takes effect

A running `dimd` checks the database for route changes every `DIM_ROUTE_POLL_INTERVAL` (default
`2s`; `0` turns the check off). A route the API creates, changes or disables is applied at the next
check, with no restart and no SIGHUP. At a restart it starts with the daemon, before the sources do. See
`docs/instance-database.md`.

A changed `records` block, `retention_policy`, `retention_policy_expr` or `subject_id_expr` applies to the
messages that the new version of the route processes. Records and lineage already kept stay as they are, with
the expiry they were given.

With the check off, a write is stored and runs from the next SIGHUP or start. The answer says so in `warnings`.

The same rules hold when the daemon reads a route from the database or the file. A route it cannot run, or a
change that a running route cannot take, is refused, and the refusal is logged once.
