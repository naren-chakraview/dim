# Published vendor examples (unverified)

**`invoice.published.json`** is the example Invoice object on Stripe's API reference
(`https://docs.stripe.com/api/invoices/object`), copied verbatim. Retrieved 2026-12-03. It is not a
sandbox capture. Its amounts are zero and it is a draft with no `number` and no lines, so it proves the
field names and draft handling, not amounts or tax.

Not obtained: a published Stripe Charge example. The charges reference page could not be read in full
here, and the OpenAPI spec (`stripe/openapi` master) has no examples. A tax case is built from this
example in `internal/templates/published_test.go` and labelled derived.

Replace with scrubbed sandbox captures when a Stripe test account is available (M7.4 criterion).
