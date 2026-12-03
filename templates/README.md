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

Golden tests live beside each vendor in `<vendor>/testdata/`: `<resource>.input.json` is the
vendor record, `<resource>.golden.json` is the expected canonical output. The tests are in
`internal/templates/templates_test.go`; published vendor examples are mapped in
`internal/templates/published_test.go`.

## Coverage

| Vendor | Resources |
| --- | --- |
| QuickBooks Online | invoice, payment, customer |
| Xero | invoice, payment, customer (Xero Contact) |
| Stripe | invoice, payment (charge) |

Canonical schemas at version 1: `invoice`, `payment`, `customer`.

## Not yet done

- **Real payloads.** The golden inputs are synthetic and not captured from sandboxes. Published vendor
  examples are now tested too, in `testdata/published/` (labelled unverified; see the README there).
  Covered: Xero invoice, payment, contact; QuickBooks invoice, payment, customer (Intuit's rendered docs
  samples; the invoice and payment omit CurrencyRef, so they are refused as published); Stripe invoice
  (a draft) and Stripe charge.
  Not covered: QuickBooks and Stripe samples are docs examples, not sandbox captures.
  Replace with scrubbed sandbox captures when accounts exist.
- **Runnable as routes.** Xero's sources now use `modified_header: If-Modified-Since`,
  `modified_format: ms_date`, page paging, `order` by `UpdatedDateUTC`, a 60 s overlap and a
  `start_from`; the factory builds and validates them (see `internal/factory/xero_template_test.go`).
  They are not yet verified against a live tenant. QBO query paging and Stripe's `has_more` cursor
  are not expressed by the REST source yet, so those sources are still outlines.
- **Canonical schemas** `contact`, `bill`, `vendor`, `order`, `product` are not written.
- **Stripe customer** is not a template; the Stripe invoice and payment carry the customer name.
