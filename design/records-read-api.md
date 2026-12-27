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

What is owed to each vendor, on open and partly paid bills. Bills and credit notes come back as separate
rows, and so do currencies.

Request:

```json
{
  "record": "bill.v1",
  "where": [ { "field": "status", "in": ["open", "partially_paid"] },
             { "field": "due_date", "before": "2027-02-01" } ],
  "group_by": ["type", "currency", "vendor.id"],
  "measures": [ { "sum": "amount_due_minor" }, { "count": "*" } ],
  "as_of": null,
  "limit": 500
}
```

Response:

```json
{
  "rows": [
    { "type": "invoice", "currency": "USD", "vendor.id": "35", "sum_amount_due_minor": 165500, "count": 3 },
    { "type": "invoice", "currency": "USD", "vendor.id": "46", "sum_amount_due_minor": 20500, "count": 1 },
    { "type": "invoice", "currency": "USD", "vendor.id": "49", "sum_amount_due_minor": 31500, "count": 1 },
    { "type": "invoice", "currency": "USD", "vendor.id": "56", "sum_amount_due_minor": 37500, "count": 1 }
  ],
  "as_of": "2026-12-27T19:40:00Z",
  "truncated": false,
  "lineage": { "routes": ["quickbooks-bills@9f2c41d07a3e"], "contract": "bill.v1", "records": 6 }
}
```

A QuickBooks vendor credit has no due date, so the `due_date` condition above leaves credit notes out.
Without it they come back as rows of type `credit_note`, and the caller subtracts them.

| Part | What it takes |
| --- | --- |
| `record` | A canonical record, such as `bill.v1` |
| `where` | Conditions, all of which must hold. Each has a `field` and one operator: `equals`, `in`, `less_than`, `less_than_or_equal`, `greater_than`, `greater_than_or_equal` (numbers), `before`, `after` (dates), `is_empty` (`true` or `false`) |
| `group_by` | Fields. Leave it out for one row over everything |
| `measures` | `sum`, `min`, `max`, `avg` of a number field, or `count`: `"*"` counts records, and the name of a list, such as `"lines"`, counts its entries |
| `limit` | The most rows to return |

A measure comes back under its name and field, such as `sum_amount_due_minor`, and `count` or
`count_lines`. An average is rounded to six decimals. A measure with no values to work on is null, not 0.
Rows are in the order of their keys, null first.

## `query_records`

The same `record`, `where`, `as_of` and `limit`, plus `fields`, `sort` and a page `cursor`, for
drill-down from a total to the records under it. `sort` is a list of `{ "field": ..., "direction":
"asc" | "desc" }`. Each record comes back with its `record_id`, so `get_lineage` works on any one of
them. `fields` picks document fields, or a whole list such as `lines`; without it the whole record comes
back. When there are more records, `truncated` is true and `next_cursor` gets the next page of the same
request. A page shows the records as they stand when it is read, which its `as_of` says.

## Rules

- **One tenant.** Each dim serves one tenant; requests read only its records, as today.
- **Small, fixed vocabulary.** The operators and measures above, and nothing else. `group_by` takes
  fields and nested fields such as `vendor.id`. No free query language, no joins: the harness joins by
  making two requests. A part of a request that dim does not know is an error, never ignored. So is a
  part given twice, and anything after the request.
- **Canonical fields only.** Fields are paths in the named canonical schema. An unknown field, or a
  measure on a field that is not a number, is an error naming the field, never an empty result. So is a
  value the schema rules out, such as a status that does not exist.
- **Never two currencies in one figure.** A sum, minimum, maximum or average of money is refused unless
  the request filters to one currency or groups by `currency`.
- **Never credit notes in with bills.** On a record that has a `type`, those measures are refused unless
  the request filters to one type or groups by `type`. That holds for quantities as well as money. dim
  does not subtract credit notes: the caller does.
- **Each record once.** A record that was updated or delivered twice counts once, at its latest version,
  whichever route delivered it. Conditions are tested on that version only: a bill that was open and is
  now paid is not an open bill. A record is identified by its `source` system and id, and its `type` when
  it has one. Its latest version is the one dim read last.
- **Array fields.** Filtering or grouping on a line field (`lines.account.id`) works over lines: a sum
  of `lines.amount_minor` grouped by `lines.account.id` adds line amounts per account. Mixing line and
  document fields in one measure is an error: the document's amount would be added once per line. In
  `query_records`, a condition on a line field finds the records with a line that meets every such
  condition.
- **Null is a group.** Lines with no account, class or location come back as their own group with a null
  key, never dropped. The same goes for any other field.
- **An empty list drops no record.** `count` of `"*"` counts every record that met the conditions, also
  when the request works over a list. A record whose list is empty has 0 entries, and when the request
  groups by a field of that list, it is in the row with the null key. A condition on a line field asks
  for a line, so a record with none does not meet it.
- **Every response says where it came from:** as-of time, the routes and route versions read, the
  contract, and how many records met the conditions, including those under rows a limit left out.
- **A row limit never cuts a total.** Rows per request are capped by configuration, and a request may set
  a lower limit. A limit may leave out whole groups, with `truncated` true, but never part of a group's
  total.
- **A time limit is a failure.** When the time per request, also configured, is reached, the request
  fails. It never returns what it had so far.
- **A record that does not fit its contract is a failure.** A route has to check its records strictly
  before it keeps them (ADR 0008), but older ones may not fit. When the latest version of any record of
  that name is missing a field the contract requires, or has null where it may not, the request is refused
  whatever it asks for, naming the record and the field. The same goes for a record with no source id. A
  number field holding something else is refused when the request has to read it.
- **History.** `as_of` (an answer as the records stood at a past time) is refused, with a clear error,
  until dim keeps record history. It is never ignored.
- **Roles.** Both operations need `records:read`, like the existing reads. A separate
  `records:aggregate` role, allowing totals without record contents, is an open question.

### What a total does not cover

dim answers from the records it keeps, and a route keeps each for its `retention_days`. A bill that has
not changed for longer than that is gone from the totals although it may still be owed. A route whose
records feed totals needs a retention longer than its records stay open. dim also does not learn that a
record was deleted in the app: it counts until its retention ends.

## Implementation notes

- Records are kept as JSON in the instance database (`internal/pgstore`). Filters and sums translate
  to SQL over the JSON columns, built from the fixed vocabulary with parameters only, never string
  concatenation of field names: each field path is checked against the canonical schema first and
  then passed as a parameter to a fixed JSON path expression.
- Conditions are tested after the latest version of each record is chosen, so an index on a filtered
  field (`status`, `due_date`, party id) would not be used. One index on the record name finds the
  records to look at.

## Testing

- Conformance tests in `internal/management` for both operations on every transport, including
  refusal without the role, an unknown field, a truncated result and a refused `as_of`.
- A property test that `aggregate_records` equals filtering and summing `query_records` pages in
  memory, over generated records.

## Open questions

1. Whether totals-only access (`records:aggregate`) should exist, so a caller can read figures without
   being able to read record contents.
2. Whether `query_records` replaces `list_records` in time, or both stay.
