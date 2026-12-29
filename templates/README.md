# Vendor templates

Each template maps one vendor resource to a standard (canonical) record. A template is one file,
`<vendor>/<resource>.template.yaml`, with:

- `canonical`: the standard schema the output must satisfy, in `schemas/canonical/` (for example
  `invoice.v1` → `invoice.v1.schema.json`).
- `source`: the REST source settings for reading the vendor resource. Placeholders such as
  `{realm_id}` and `{tenant_id}` are set per tenant when a route is created.
- `auth`: exactly one of `bearer` (a `${SECRET:...}` reference, for API keys) or `broker`
  (`connection` plus a `${SECRET:...}` instance credential, for OAuth vendors via the token
  broker, M7.3). A literal credential is rejected by the tests.
- `mapping`: a JSONata expression. It runs against `body` (the vendor record), so the first token
  is `body.{ ... }`.
  Put every list in brackets, as in `[Line.{ ... }]`: without them JSONata gives a list with one entry as
  the entry itself, and the contract refuses it (`internal/templates/lists_test.go`).
  A mapping that multiplies amounts by 100 must refuse currencies whose minor unit is not two
  decimals, such as yen and dinar, with the same list as the other templates
  (`internal/templates/currency_test.go` checks this). Stripe reports minor units, so its mappings do
  not multiply.

Golden tests live beside each vendor in `<vendor>/testdata/`: `<resource>.input.json` is the
vendor record, `<resource>.golden.json` is the expected canonical output. A template with several
cases has `<resource>.<case>.input.json` and `<resource>.<case>.golden.json`, listed in `goldenCases`.
`dimctl validate <template>` checks that `canonical` names a schema and that the mapping compiles.
The tests are in `internal/templates/templates_test.go`, `payables_test.go`, `accounts_test.go`, `items_test.go`,
`invoices_v2_test.go`, `lists_test.go` and `currency_test.go`; published vendor examples are mapped in
`internal/templates/published_test.go`.

## Coverage

| Vendor | Resources |
| --- | --- |
| QuickBooks Online | invoice, payment, customer, bill, vendor_credit (as `bill.v1`), vendor, bill_payment, account, item, invoice_v2 and credit_memo (both as `invoice.v2`) |
| Xero | invoice (customer invoices only), payment (payments of customer invoices only), customer (Xero Contact) |
| Stripe | invoice, payment (charge) |

Canonical schemas at version 1: `invoice`, `payment`, `customer`, `bill`, `vendor`, `bill_payment`, `account`, `item`. At
version 2: `invoice`. The `invoice` templates still map to `invoice.v1`; `invoice_v2` and `credit_memo` map to `invoice.v2`.

## What `invoice.v2` and `payment.v1` amounts mean

- **The amount paid is what is settled, not money received.** On an invoice it includes credits used and
  deposits taken on the invoice, and a QuickBooks deposit has no payment record.
- **For money received, add up `amount_minor` on `payment.v1`, never `applied_to`.** When a credit is used,
  QuickBooks makes a payment of $0 that settles an invoice. `payment.v1` can't show the credit, so adding up
  `applied_to` overstates the money received. See "Known gap" in `design/canonical-ap-records.md`.

## Not yet done

- **Real payloads.** The QuickBooks bill, vendor credit, vendor, bill payment, account, item, `invoice_v2` and
  `credit_memo` inputs are scrubbed sandbox captures (see `quickbooks-online/testdata/README.md`). The other golden inputs are synthetic. Published vendor
  examples are now tested too, in `testdata/published/` (labelled unverified; see the README there).
  Covered: Xero invoice, payment, contact; QuickBooks invoice, payment, customer (Intuit's rendered docs
  samples; the invoice and payment omit CurrencyRef and fall back to the USD stub); Stripe invoice
  (a draft) and Stripe charge.
  Not covered: QuickBooks and Stripe samples are docs examples, not sandbox captures.
  Replace with scrubbed sandbox captures when accounts exist.
- **Runnable as routes.** Xero's sources now use `modified_header: If-Modified-Since`,
  `modified_format: ms_date`, page paging, `order` by `UpdatedDateUTC`, a 60 s overlap and a
  `start_from`; the factory builds and validates them (see `internal/factory/xero_template_test.go`).
  They are not yet verified against a live tenant. QBO query paging and Stripe's `has_more` cursor
  are not expressed by the REST source yet, so those sources are still outlines.
- **Canonical schemas** `contact`, `order`, `product` are not written.
- **Stripe customer** is not a template; the Stripe invoice and payment carry the customer name.
