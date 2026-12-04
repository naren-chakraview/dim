# Published vendor examples (unverified)

Intuit's own sample responses from the QuickBooks Online Accounting API reference, copied verbatim
from the rendered docs pages. Not captured from a sandbox company. Retrieved 2026-12-03.

| File | Source page | Sample |
|---|---|---|
| `invoice.published.json` | `developer.intuit.com/app/developer/qbo/docs/api/accounting/all-entities/invoice` | a create-response Invoice (DocNumber 1037, id 130, three SalesItemLineDetail lines plus a subtotal row) |
| `payment.published.json` | `.../all-entities/payment` | a create-response Payment (id 163, applied to invoice 70) |
| `customer.published.json` | `.../all-entities/customer` | a create-response Customer (id 2, email and phone) |

**Unverified.** The samples omit `CurrencyRef` on the invoice and the payment. The templates fall back to
a hard-coded USD stub for a missing `CurrencyRef` (see the header of each template). The tests check the
mapping with the stub and, separately, that a real `CurrencyRef` overrides it. A real tenant's currency
has to come from the company once a lookup exists.

The pages are rendered in a headless browser; the sample JSON is in the page text, not the static
HTML. Replace with scrubbed sandbox captures when a QuickBooks sandbox company is available.
