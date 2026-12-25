# Records read API: filter, group and sum at the source

**Status:** Design, for review
**Date:** 2026-12-24
**Asked for by:** the chakraview automation harness. This is the contract its semantic layer needs
(harness ADR 0016 and `docs/architecture/semantic-layer.md`, section 3), moved here as dim's own note.

## Summary

The harness answers questions about a tenant's business ("how much do we owe vendors, by vendor?") by
asking that tenant's dim. Today dim offers `list_records`, `get_record` and `get_lineage` over the
records a route keeps. The harness would have to fetch every record and add them up itself, which it
must not keep doing past pilot volumes: it is slow, and it moves raw customer records into the harness,
which holds no copies of them by design.

This note adds two operations to the management API, with the same roles, transports (HTTP, MCP and
A2A) and audit as the existing record reads.

## `aggregate_records`

Request:

```json
{
  "record": "bill.v1",
  "where": [ { "field": "status", "in": ["open", "partially_paid"] },
             { "field": "due_date", "before": "2026-12-31" } ],
  "group_by": ["vendor.id"],
  "measures": [ { "sum": "amount_due_minor" }, { "count": "*" } ],
  "as_of": null,
  "limit": 500
}
```

Response:

```json
{
  "rows": [ { "vendor.id": "v_102", "sum_amount_due_minor": 120000, "count": 1 } ],
  "as_of": "2026-12-23T19:40:00Z",
  "truncated": false,
  "lineage": { "routes": ["quickbooks-bills@7"], "contract": "bill.v1", "records": 41 }
}
```

## `query_records`

The same `record` and `where`, plus `fields`, `sort` and a page `cursor`, for drill-down from a total
to the records under it. Each record comes back with its id, so `get_lineage` works on any one of them.

## Rules

- **One tenant.** Each dim serves one tenant; requests read only its records, as today.
- **Small, fixed vocabulary.** Operators: equals, in, less and greater than (and or-equal), before and
  after for dates, is empty. Measures: sum, count, minimum, maximum, average. `group_by` takes fields
  and nested fields such as `vendor.id`. No free query language, no joins: the harness joins by making
  two requests.
- **Canonical fields only.** Fields are paths in the named canonical schema. An unknown field, or a
  measure on a field that is not a number, is an error naming the field, never an empty result.
- **Array fields.** Filtering or grouping on a line field (`lines.account.id`) works over lines: a sum
  of `lines.amount_minor` grouped by `lines.account.id` adds line amounts per account. Mixing line and
  document fields in one measure is an error.
- **Every response says where it came from:** as-of time, the routes and route versions read, the
  contract version, and how many records it covered.
- **Limits.** Rows and time per request are capped by configuration. `truncated` is true when a cap cut
  the result, never silently.
- **History.** `as_of` (an answer as the records stood at a past time) is refused, with a clear error,
  until dim keeps record history. It is never ignored.
- **Roles.** Both operations need `records:read`, like the existing reads. A separate
  `records:aggregate` role, allowing totals without record contents, is an open question.

## Implementation notes

- Records are kept as JSON in the instance database (`internal/pgstore`). Filters and sums translate
  to SQL over the JSON columns, built from the fixed vocabulary with parameters only, never string
  concatenation of field names: each field path is checked against the canonical schema first and
  then mapped to a fixed JSON path expression.
- Indexes on the fields the harness filters most (`status`, `due_date`, party id) are added per
  canonical record when a route keeps it.

## Testing

- Conformance tests in `internal/management` for both operations on every transport, including
  refusal without the role, an unknown field, a truncated result and a refused `as_of`.
- A property test that `aggregate_records` equals filtering and summing `query_records` pages in
  memory, over generated records.

## Open questions

1. Whether totals-only access (`records:aggregate`) should exist, so a caller can read figures without
   being able to read record contents.
2. Whether `query_records` replaces `list_records` in time, or both stay.
