# Published vendor examples (unverified)

**`invoice.published.json`** is the example Invoice object on Stripe's API reference
(`https://docs.stripe.com/api/invoices/object`), copied verbatim. Retrieved 2026-12-03. It is not a
sandbox capture. Its amounts are zero and it is a draft with no `number` and no lines, so it proves the
field names and draft handling, not amounts or tax.

**`charge.published.json`** is the example Charge object on Stripe's API reference
(`https://docs.stripe.com/api/charges/object`), copied verbatim. Retrieved 2026-12-03. It is a
succeeded USD charge of 1099 with no customer or invoice, so it proves the field names and the
null-customer path, not refunds or invoice links.

A tax case is built from the invoice example in `internal/templates/published_test.go` and labelled
derived.

Replace with scrubbed sandbox captures when a Stripe test account is available (M7.4 criterion).
