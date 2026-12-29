# QuickBooks Online test fixtures

Goldens are the expected canonical output, written by hand from each input's values. They are not
copied from the mapping's output, so a mapping that drifts from the intended result fails.

## Payables (M11.1), accounts (M11.2) and items (M11.6): sandbox captures

`bill.*`, `vendor_credit.*`, `vendor.*`, `bill_payment.*`, `account.*` and `item.*` inputs are single
records from query responses of a QuickBooks Online sandbox company, captured 2026-12-25 (accounts
2026-12-26 and items 2026-12-27, both with inactive ones). Only the records the tests need are here.

| Input | What it shows |
| --- | --- |
| `bill.dim-1` | Unpaid, two account lines, a `SalesTermRef` with only an id |
| `bill.dim-2` | Partly paid: 145.00 of 300.00 |
| `bill.dim-3` | A linked purchase order: an item line from the order and an account line |
| `bill.dim-4` | No `DocNumber` (the sandbox memo, `PrivateNote`, says DIM-4) |
| `bill.dim-6`, `bill.dim-7` | Paid, by one payment |
| `bill.sub-account` | One of the sandbox's own sample bills (id 108): no location, no class, and a line posted to a sub-account, which it names by the full path |
| `bill.items-only` | Another (id 126): no location, and two item lines with no class |
| `vendor_credit.dim-5` | A vendor credit, none of it used |
| `bill_payment.two-bills` | 135.00 by credit card, for DIM-6 (55.00) and DIM-7 (80.00) |
| `bill_payment.credit-card` | 145.00 by credit card, for DIM-2 |
| `bill_payment.check` | 250.00 by check. Not a payment of a DIM- bill: the only check payment of one also uses a credit, so this is one of the sandbox's own sample payments. The bill and vendor it names are not here |
| `bill_payment.vendor-credit` | 150.00 of DIM-3 settled with 50.00 of credit DIM-5 and 100.00 by check. Captured after `bill.dim-3` and `vendor_credit.dim-5`, so their balances do not show it |
| `vendor.computers-by-jenni`, `vendor.bobs-burger-joint` | The two vendors of the DIM- bills, one with contact details and one without |
| `account.office-expenses` | Id 15, the only captured account with a number. `bill.dim-1` and `bill.dim-3` post to it |
| `account.accounting` | Id 69, a sub-account with no number. `bill.sub-account` posts to it |
| `account.installation-income`, `account.installation-expense` | Ids 52 and 60, both named "Installation", each two levels below its top parent |
| `account.prepaid-expenses-inactive`, `account.repair-maintenance-inactive` | Ids 3 and 18, inactive, with the " (deleted)" that QuickBooks adds to their names |
| `item.capture` | The whole query response, all 22 items, so that a test can look for every parent. The `item.*` inputs below are records from it |
| `item.rock-fountain` | Id 5, a stock item with all three accounts. `bill.items-only` buys it |
| `item.computer-repair` | Id 19, a service with an expense account and no income account. `bill.dim-3` buys it |
| `item.design` | Id 4, a service with no expense account |
| `item.gooble` | Id 20, a non-stock item |
| `item.throwaway-inactive` | Id 21, inactive, with the " (deleted)" that QuickBooks adds to its names |
| `item.pump` | Id 11, a stock item under the category "pumps". `bill.items-only` buys it, and was captured before the move, so it says "Pump" |
| `item.pumps-category` | Id 22, a category, which QuickBooks returns as an item. It has no accounts |

Balances are removed from the accounts (`CurrentBalance`, `CurrentBalanceWithSubAccounts`).

Nothing in the items is replaced: they hold no contact details, user ids, company id or tokens.

Replaced in the other captures, and nothing else:

- every `MetaData.LastModifiedByRef.value`, with `0000000000000000`;
- every `V4IDPseudonym`, with zeros;
- contact details, with made-up ones: the contact person's name (`GivenName`, `FamilyName`, and the
  same name in `VendorAddr`), the street, city and postal code in `VendorAddr` and `BillAddr`, their `Lat` and `Long` (with zeros), the phone,
  mobile and fax numbers, and the email address.

Company names, ids, amounts, dates and account names are as captured. No capture has a `TxnTaxDetail`, a
currency other than USD, an inactive vendor, or an account with no `AccountSubType`;
`internal/templates/payables_test.go` and `accounts_test.go` derive those by changing a captured record.

## Invoices and credit memos (M11.3): sandbox captures

Captured 2026-12-28 from the same company. The `*.capture.json` files are whole query responses, so that a
test can check every record; the other inputs are records from them.

| Input | What it shows |
| --- | --- |
| `invoice_v2.capture` | All 33 invoices, 63 lines |
| `credit_memo.capture` | All 3 credit memos |
| `payment.capture` | All 18 payments. 162 and 74 are payments of 0 that use a credit |
| `invoice_v2.credit-applied` | 1038: 254.00 of 540.00 settled, 200.00 by a payment and 54.00 by credit memo 1040. A class and a location |
| `invoice_v2.deposit` | 1039: a deposit of 40.00, with no payment record |
| `invoice_v2.discount-10-percent`, `invoice_v2.discount-5-percent` | 1012 (30.50 off) and 1015 (50.25 off) |
| `invoice_v2.no-quantity` | 1009: a billed expense, with no quantity or price |
| `invoice_v2.no-lines` | 1013: a subtotal row and no lines. It bills a statement charge |
| `credit_memo.unused`, `credit_memo.used` | 1041 and 1040, with a class, a location and tax |
| `credit_memo.no-class` | 1026, used, with no class, location or tax |

Replaced in these captures, and nothing else:

- every `MetaData.LastModifiedByRef.value`, with `0000000000000000`;
- in `BillAddr`, `ShipAddr` and `ShipFromAddr`: people's names, the street, city, state and postal code, and `Lat` and
  `Long` (with zeros). Company names are kept;
- every email address;
- customer names that are a person's name (customers 10, 13, 17 and 26) or a street address (8 and 9), in
  `CustomerRef`;
- a person's first name in the `PrivateNote` of a payment.

Customer names in these files therefore differ from the ones in the sandbox. Ids, amounts and dates are as
captured.

## Invoice, payment and customer (M7.4): synthetic

The `invoice.input`, `payment.input` and `customer.input` files are synthetic records shaped after each vendor's documented API responses. Identifiers,
names and contact details are invented and scrubbed. They are NOT captured from a live vendor
sandbox: M7.4's acceptance criterion for golden files built from scrubbed real payloads is not
met until sandbox captures are supplied and replace these inputs.
