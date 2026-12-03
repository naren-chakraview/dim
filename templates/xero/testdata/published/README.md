# Published vendor examples (unverified)

These are the vendor's own example records, copied verbatim, not captured from a sandbox account.

| File | Source | Retrieved |
|---|---|---|
| `invoice.published.json` | First element of `Invoices` in the example response for `GET /Invoices`, `xero_accounting.yaml` in `XeroAPI/Xero-OpenAPI` (master) | 2026-12-03 |
| `payment.published.json` | First element of `Payments` in the example response for `GET /Payments`, same spec | 2026-12-03 |
| `customer.published.json` | First element of `Contacts` in the example response for `GET /Contacts`, same spec | 2026-12-03 |

**Unverified.** These show Xero's wire format (for example `Date` as `/Date(ms+0000)/`, and
`DateString` as organisation-local `YYYY-MM-DD HH:MM:SS`). They do not prove the values a real tenant
sends: the example amounts are small and the invoice has no line items. The mapping tests check field
names, shapes and dates, not arithmetic on real data.

Not obtained: a Xero invoice with line items and tax, and a Xero payment against a real invoice total.
Replace these with scrubbed sandbox captures when a Xero sandbox is available (M7.4 criterion).
