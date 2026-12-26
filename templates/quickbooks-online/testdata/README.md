# QuickBooks Online test fixtures

Goldens are the expected canonical output, written by hand from each input's values. They are not
copied from the mapping's output, so a mapping that drifts from the intended result fails.

## Payables (M11.1): sandbox captures

`bill.*`, `vendor_credit.*`, `vendor.*` and `bill_payment.*` inputs are single records from query
responses of a QuickBooks Online sandbox company, captured 2026-12-25. Only the records the tests need are here.

| Input | What it shows |
| --- | --- |
| `bill.dim-1` | Unpaid, two account lines, a `SalesTermRef` with only an id |
| `bill.dim-2` | Partly paid: 145.00 of 300.00 |
| `bill.dim-3` | A linked purchase order: an item line from the order and an account line |
| `bill.dim-4` | No `DocNumber` (the sandbox memo, `PrivateNote`, says DIM-4) |
| `bill.dim-6`, `bill.dim-7` | Paid, by one payment |
| `vendor_credit.dim-5` | A vendor credit, none of it used |
| `bill_payment.two-bills` | 135.00 by credit card, for DIM-6 (55.00) and DIM-7 (80.00) |
| `bill_payment.credit-card` | 145.00 by credit card, for DIM-2 |
| `bill_payment.check` | 250.00 by check. Not a payment of a DIM- bill: the only check payment of one also uses a credit, so this is one of the sandbox's own sample payments. The bill and vendor it names are not here |
| `bill_payment.vendor-credit` | 150.00 of DIM-3 settled with 50.00 of credit DIM-5 and 100.00 by check. Captured after `bill.dim-3` and `vendor_credit.dim-5`, so their balances do not show it |
| `vendor.computers-by-jenni`, `vendor.bobs-burger-joint` | The two vendors of the DIM- bills, one with contact details and one without |

Replaced, and nothing else:

- every `MetaData.LastModifiedByRef.value`, with `0000000000000000`;
- every `V4IDPseudonym`, with zeros;
- contact details, with made-up ones: the contact person's name (`GivenName`, `FamilyName`, and the
  same name in `VendorAddr`), the street, city and postal code in `VendorAddr` and `BillAddr`, the phone,
  mobile and fax numbers, and the email address.

Company names, ids, amounts, dates and account names are as captured. No capture has a `TxnTaxDetail`, a
currency other than USD, or an inactive vendor; `internal/templates/payables_test.go` derives those by
changing one thing in a captured record.

## Invoice, payment and customer (M7.4): synthetic

Inputs are synthetic records shaped after each vendor's documented API responses. Identifiers,
names and contact details are invented and scrubbed. They are NOT captured from a live vendor
sandbox: M7.4's acceptance criterion for golden files built from scrubbed real payloads is not
met until sandbox captures are supplied and replace these inputs.
