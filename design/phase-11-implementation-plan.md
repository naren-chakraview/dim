# Phase 11 Implementation Plan: Accounts Payable Records and Reads for the Semantic Layer

**Date:** 2026-12-24
**Origin:** the chakraview automation harness's semantic layer (harness ADR 0016, requirements SL-1 to
SL-14, `docs/architecture/semantic-layer.md`). Designs: `design/canonical-ap-records.md` and
`design/records-read-api.md`.

**Relationship to Phases 6-10:** continues from them. M7.4 delivered the receivables schemas and
templates (`invoice.v1`, `payment.v1`, `customer.v1` for QuickBooks Online, Xero and Stripe); this
phase delivers the payables side M7.4 named but did not build. M8.6's read tools (`list_records`,
`get_record`, `get_lineage`) stay as they are; M11.4 adds filtered and grouped reads beside them.
M10.3 ("a home for meanings") is retired: the harness decided on 2026-12-24 that meanings live in its
own semantic layer.

**Decisions carried in, not re-litigated here:**
- dim owns the shape of records; the harness owns what they mean. dim copies an app's account types
  verbatim and never maps them to a common list.
- Documents line up with EN 16931 through business-term tags (`x-en16931`), not by adopting the whole
  model. The repo carries business-term ids and dim's own descriptions, never the standard's text.
- US businesses first, so QuickBooks Online templates come before Xero in each milestone.
- Money stays integer minor units.

**Order:** M11.1, then M11.2 and M11.4 in either order, then M11.3. M11.5 runs alongside all of them.

---

### M11.1 Bills, vendors and bill payments (QuickBooks Online)

**Scope:** `schemas/canonical/bill.v1.schema.json`, `vendor.v1.schema.json` and
`bill_payment.v1.schema.json`, as specified in `design/canonical-ap-records.md`, including
`type` (invoice or credit note), `partially_paid`, `payment_terms`, `order_reference`,
`contract_reference`, `preceding_reference` and the `x-en16931` tags. QuickBooks Online templates for
`Bill` and `VendorCredit`, `Vendor` and `BillPayment`, with `testdata` input, golden and published
files. Line `account`, `class`, `location` and `item` are in the schema from the start, but may be
null in this milestone's templates.

**Acceptance criteria:**
- Each template's golden test covers a bill, a vendor credit, a partly paid bill, a bill with a
  purchase order (`LinkedTxn`) and a bill with no vendor invoice number.
- Every mapped record passes its canonical contract, and `dimctl validate` resolves each template's
  `canonical`.
- A bill payment against two bills produces one `bill_payment.v1` with two `applied_to` entries whose
  amounts sum to the payment.

---

### M11.2 Chart of accounts and line references (QuickBooks Online)

**Depends on:** M11.1.

**Scope:** `schemas/canonical/account.v1.schema.json` with `source_type` and `source_subtype` copied
verbatim, `parent` for sub-accounts, and no balances. QuickBooks Online `Account` template. The
`bill.v1` template fills `lines[].account` and `lines[].class` from `AccountBasedExpenseLineDetail` and
`ItemBasedExpenseLineDetail`, `lines[].item` from `ItemRef`, and `lines[].location` from the header's
`DepartmentRef`.

**Acceptance criteria:**
- Golden tests include a sub-account, an inactive account, and an account whose type has no subtype.
- A test proves the template passes `AccountType` and `AccountSubType` through unchanged, including a
  value dim has never seen before.
- Bill golden files include lines with an account and class, an item line, and a line with neither.

---

### M11.3 Invoice v2, credit notes and Xero

**Depends on:** M11.1 and M11.2.

**Scope:** `invoice.v2.schema.json`, with the same shared changes as `bill.v1`. QuickBooks Online
`invoice.v2` template including `CreditMemo`. Xero templates for `bill.v1` (`ACCPAY` and
`ACCPAYCREDIT`), `bill_payment.v1`, `vendor.v1` (`IsSupplier`), `account.v1` and `invoice.v2`
(`ACCRECCREDIT`), with tracking categories as class and location. `invoice.v1` and its templates stay
until no route names them.

**Acceptance criteria:**
- A test proves a QuickBooks bill and a Xero bill for the same business facts produce the same
  `bill.v1`, as M7.4 did for invoices.
- Credit notes map to `type: credit_note` with positive amounts and `preceding_reference` where the
  app links one.
- Existing `invoice.v1` routes and tests are unchanged.

---

### M11.4 Records read API: filter, group and sum

**Depends on:** M8.6 and at least one canonical record kept by a route (true today).

**Scope:** `aggregate_records` and `query_records` on the management API, MCP and A2A, as specified in
`design/records-read-api.md`: the fixed vocabulary of operators and measures, canonical field paths
checked against the schema before any SQL is built, line-level grouping, as-of time and lineage on
every response, row and time limits with `truncated`, and `as_of` refused until dim keeps history.

**Acceptance criteria:**
- Both operations need `records:read`; a call without it is refused before the database is consulted.
- An unknown field, or a sum over a non-number, is an error naming the field.
- A property test shows `aggregate_records` equals filtering and summing `query_records` pages in
  memory, over generated `bill.v1` records.
- Field paths reach SQL only as fixed JSON path expressions with parameters; a test with a hostile
  field name is refused at validation.
- The conformance test against the official MCP client SDK (M8.6) covers both operations.

---

### M11.5 EN 16931 tag conformance

**Scope:** a test over every canonical schema: each `x-en16931` value is a well-formed business-term or
business-group id (`BT-n` or `BG-n`), no id appears twice in one schema, and the tags on `bill.v1` and
`invoice.v2` agree for the fields they share.

**Acceptance criteria:**
- The test runs in CI and fails on a malformed or duplicated tag.
- `docs/schemas` lists each canonical record with its fields and tags, generated from the schemas.

---

## Later, as harness workflows need them

`classification.v1` (the lists of classes, departments, locations and tracking categories, for the
harness's onboarding discovery), `product.v1` and stock levels (the overview's stock tiles),
`purchase_order.v1` (three-way reconciliation), and bank transactions shaped on ISO 20022 `camt.053`
statement entries (reconciliation). Each gets its own design note before it becomes a milestone.

## Retired

- **M10.3, a home for meanings.** Decided 2026-12-24 in the harness (ADR 0016, CX-8): meanings live in
  the harness's semantic layer. dim builds no `TermStore` and no `term` impact target.
