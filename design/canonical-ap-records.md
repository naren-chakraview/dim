# Canonical records for accounts payable, and EN 16931 alignment

**Status:** Design, for review
**Date:** 2026-12-24
**Asked for by:** the chakraview automation harness (requirements SL-1 to SL-14, ADR 0016 in the harness repo)

## Summary

dim's canonical schemas cover the receivables side only: `invoice.v1`, `payment.v1` and `customer.v1`.
The harness's accounts payable workflows and its business overview need the payables side too. This
note adds `bill.v1`, `bill_payment.v1`, `vendor.v1` and `account.v1`, and moves `Invoice` to
`invoice.v2`, so that both documents line up with EN 16931, the European semantic model of an
invoice, and carry the account and class of each line.

dim's job stays the shape of records. What an account or a status *means* (that an account of type
"Accounts Payable" holds money owed to suppliers, say) is the harness's semantic layer, not dim's.
dim passes the source app's own account types through unchanged, so the harness can map them.

## Why EN 16931

EN 16931-1:2017 defines the core elements of an electronic invoice, each with a business-term id
(BT-n) and business groups (BG-n). Peppol BIS Billing 3.0 builds on it. It is the most widely used
neutral definition of what an invoice and a credit note hold, and it describes a bill received just as
well as an invoice sent: a bill is an invoice seen from the buyer's side.

dim uses it in two ways:

- **Field tags.** Each field that corresponds to a business term carries an `x-en16931` annotation
  with the term's id, such as `"x-en16931": "BT-9"` on `due_date`. Fields with no counterpart (status,
  source) carry none.
- **Coverage.** Fields the model treats as core and that the harness needs are added: invoice type
  (invoice or credit note), payment terms, order and contract references, and the buyer's accounting
  reference on each line.

The standard's text is CEN's copyright (a copy of EN 16931-1 can be obtained free from any CEN member).
dim's schemas carry business-term ids and dim's own descriptions, not the standard's wording.

dim does not adopt the full model. Seller and buyer tax ids, tax breakdown by category (BG-23),
allowances and charges, and delivery details stay out until a workflow needs them.

## Shared changes in v2 documents

These apply to `invoice.v2` and to `bill.v1`, which is born with them.

| Field | Type | EN 16931 | Notes |
| --- | --- | --- | --- |
| `type` | `"invoice"` or `"credit_note"` | BT-3 (380, 381) | Credit notes change every payables and receivables total, so they must be told apart. Amounts stay positive; `type` says which way they count |
| `status` | adds `"partially_paid"` | none | Derived from amounts in templates: paid when amount due is 0, partially paid when something is paid and something is due |
| `payment_terms` | string or null | BT-20 | As the app states them, such as "Net 30". Null when the document carries only the term's id, as a QuickBooks bill does: the id is never presented as the terms |
| `order_reference` | `{system, id, name}` or null | BT-13 | The purchase order the document is billed against. `id` is the app's id for the order; `name` is the order number people use, or null when the document does not carry it. The id is never presented as the order number |
| `contract_reference` | string or null | BT-12 | The contract it is billed against |
| `preceding_reference` | string or null | BT-25 | On a credit note, the invoice or bill it corrects |
| `lines[].account` | `{system, id, name}` or null | BT-133 | The ledger account the line is posted to. `name` is what the app sends: for QuickBooks the full path, so it matches the account's `full_name`, not its `name`. Null on an item line of a QuickBooks bill, which names only the item; the account is never guessed. A sales line of a QuickBooks invoice carries its own account |
| `lines[].class` | `{system, id, name}` or null | none | QuickBooks class or department; Xero tracking category |
| `lines[].location` | `{system, id, name}` or null | none | QuickBooks location; Xero second tracking category |
| `lines[].item` | `{system, id, name}` or null | BT-153 | The product or service, when the app has one |

Existing fields gain tags: `number` BT-1, `issue_date` BT-2, `currency` BT-5, `due_date` BT-9,
`subtotal_minor` BT-106, `tax_minor` BT-110, `total_minor` BT-112, `amount_paid_minor` BT-113,
`amount_due_minor` BT-115, `lines[].description` BT-154, `lines[].quantity` BT-129,
`lines[].unit_amount_minor` BT-146, `lines[].amount_minor` BT-131.

Money stays integer minor units, as in v1.

`invoice.v2` is a new file, not an edit of `invoice.v1`: the schemas reject unknown properties, so
adding fields breaks v1 validation. `invoice.v1` and its templates stay until no route names them.

`invoice.v2` also has `discount_minor` (BT-107), which `bill.v1` does not. See `invoice.v2` below.

## New records

### `invoice.v2`

An invoice sent to a customer, or a credit note given to one (M11.3). The fields of `bill.v1`, with
`customer` in place of `vendor`, and `discount_minor`.

**Amounts.** `subtotal_minor` less `discount_minor` plus `tax_minor` is `total_minor`. `discount_minor` is
the discount on the whole document, and is 0 when there is none. All amounts are positive for both types;
`type` says which way they count.

**Amount paid means settled, not money received.** `amount_paid_minor` is the total less what is still due,
however it was settled. It includes credits: 54.00 of the 254.00 paid on invoice 1038 is a credit memo. It
includes a deposit taken on the invoice itself: the 40.00 paid on 1039, for which QuickBooks has no payment
record. So adding up the amounts paid does not give the money received, and joining payments to invoices
does not explain every amount paid.

**Credit notes.** `amount_paid_minor` is the part of the credit that is used and `amount_due_minor` the
part that is left, and `status` follows them: "paid" means used up. A QuickBooks credit memo has no due
date, and QuickBooks does not say which invoice it corrects, so `due_date` and `preceding_reference` are
null.

**Lines.** `quantity` and `unit_amount_minor` may be null: a billed expense has neither (invoice 1009).
`lines` may be empty while the amounts are not 0: invoice 1013 bills a statement charge, which QuickBooks
does not list as a line. So the line amounts add up to the subtotal unless there are no lines, and a
consumer that adds up lines misses such an invoice.

**A line's account** is the one the app says that line was posted to. For QuickBooks that is
`ItemAccountRef` on the line. It is never looked up from the item: an item's account can change after the
sale, and it differs from the line's on 10 of the 63 captured lines. When a line carries none, `account` is
null.

**The number** may be null, as on `bill.v1`, and is never the app's own id.

JSON Schema cannot add up, so the template checks the amounts, as for `bill_payment.v1`. A record is
refused, with a null `subtotal_minor`, when the subtotal less the discount plus the tax is not the total, or
when there are lines and those that the mapping reads do not add up to the subtotal. A line of any kind
counts, whether or not it has an amount. So a document whose money is on a kind of line that the mapping does
not read, such as a bundle (`GroupLineDetail`), is refused: without that line, money would be missing with no
sign of it. Only a document with no lines at all, such as 1013, is kept with an empty list.

#### Known gap: credits on `payment.v1`

When a customer's credit is used, QuickBooks makes a payment of $0 with two lines, one for the invoice it
settles and one for the credit memo. `payment.v1` has no place for the credit, so the record says that
nothing was received and that 54.00 was applied (payment 162). `amount_minor` is right: it is the money
received. Adding up `applied_to` gives what was settled, and **overstates the money received**: by 154.00 in
the capture, over payments 162 and 74. Consumers that want money received add up `amount_minor`.

`payment.v1` stays as it is. A `payment.v2` that shows the credit is proposed in the Phase 11 plan, under
"Later".

### `bill.v1`

The same shape as `invoice.v2`, with `vendor` in place of `customer`. The harness's accounts payable
rule for spending limits across bills (its ADR 0017) reads `order_reference` and `contract_reference`.

Required: `source`, `type`, `number`, `status`, `issue_date`, `currency`, `vendor`, `lines`,
`subtotal_minor`, `tax_minor`, `total_minor`, `amount_paid_minor`, `amount_due_minor`.

`number` is the vendor's invoice number (BT-1 on their invoice). Apps often allow it to be empty on a
bill, so it is required but may be null: a record must say that there is no number. A template never
puts the app's own id there; that id is in `source.id`.

Chosen while building M11.1, from what the sandbox records hold:

- A line's `description`, `quantity` and `unit_amount_minor` are required but may be null, unlike
  `invoice.v1`. A bill line posted straight to an account has no quantity or price, and often no text.
- In every `{system, id, name}` reference, `name` may be null: QuickBooks sometimes gives only the id.
  `vendor.name` may not.
- A bill linked to more than one purchase order fails the contract, because `order_reference` holds one.

### `bill_payment.v1`

Money paid to a vendor, the counterpart of `payment.v1`. Fields: `source`, `status` (same values as
`payment.v1`), `date`, `currency`, `amount_minor`, `vendor`, `method` (string or null, as the app
states it), `from_account` (`{system, id, name}` or null: the bank or card account paid from),
`applied_to` (bills, each with `bill` `{system, id}` and `amount_minor`), and `credits_applied` (vendor
credits used, each with `credit` `{system, id}` and a positive `amount_minor`; empty when none is).

`amount_minor` is the money paid. A bill can be settled partly by a credit, so the `applied_to` amounts
less the `credits_applied` amounts are the money paid. A consumer that adds up `applied_to` counts what
was settled, not what was spent.

A payment for which that does not hold is refused, because the record would be wrong about where the
money went. JSON Schema cannot add up two lists, so the template checks it: when the amounts do not
agree, `amount_minor` is null and the contract refuses the record. A template for another app has to
make the same check.

The check compares sums; it does not look at what each line is linked to. In QuickBooks it refuses a
payment with money not applied to any bill, and one whose `TotalAmt` counts a line the mapping cannot
place (linked to anything but a bill or a vendor credit, or to nothing) or a line linked to both a bill
and a credit. When the sums agree without such a line, the payment is delivered: a line the mapping
cannot place is left out without a sign, and a line linked to both is in both lists. No capture shows
QuickBooks sending such a payment.

A separate schema rather than a direction on `payment.v1`, because the parties differ (customer and
vendor) and a payment's `applied_to` names invoices while this one names bills.

### `vendor.v1`

The counterpart of `customer.v1`: `source`, `name`, `email`, `phone`, plus `active` (boolean) and
`default_payment_terms` (string or null). `email` and `phone` may be null, unlike `customer.v1`,
because many vendors in small businesses' books have neither.

### `account.v1`

One entry in the chart of accounts. Fields: `source`, `name`, `full_name`, `number` (string or null),
`active`, `currency` (string or null), `parent` (`{system, id}` or null, for sub-accounts), and
`source_type` and `source_subtype` (string or null): the app's own classification, copied verbatim
(QuickBooks `AccountType` and `AccountSubType`; Xero `Type` and `Class`).

`name` is the account's own name. `full_name` is its path from its top parent, as the app writes it
(QuickBooks `FullyQualifiedName`, such as "Job Expenses:Cost of Labor:Installation"). For an account
with no parent the two are the same.

Consumers match accounts by id, not by name, because names repeat and change. Two accounts in the
sandbox are both named "Installation", under different parents. QuickBooks also adds " (deleted)" to
`name` and `full_name` when an account is made inactive. dim copies both as sent, and never strips or
reads that ending: `active` is what says whether the account is in use.

`currency` is null when the app sends none. It is not guessed, as the bill templates' USD stub does, and
no currency is refused, because an account holds no amounts.

dim does not translate `source_type` into a common list. The harness keeps a per-connector mapping
from these values to its standard concepts, and the owner corrects single accounts there. A common
list inside dim would be a second, competing set of meanings.

Balances are left out: they are figures the semantic layer computes or reads from reports, not part of
the account's identity.

### `item.v1`

A product or service the business buys or sells (M11.6). Fields: `source`, `name`, `full_name`,
`active`, `parent` (`{system, id}` or null, for sub-items), `source_type` (the app's own item type, copied
verbatim), and `expense_account`, `income_account` and `asset_account` (`{system, id, name}`, each null
when the app sends none). Prices, costs and quantities are left out.

`name` is the item's own name. `full_name` is its path from its top parent, as the app writes it
(QuickBooks `FullyQualifiedName`, such as "pumps:Pump"). For an item with no parent the two are the same.

Match items by id, never by name. A name changes when an item is moved under a parent or made inactive: a
bill line captured before Pump was moved still says "Pump", and the item's `full_name` is now "pumps:Pump".
QuickBooks also adds " (deleted)" to `name` and `full_name` when an item is made inactive. dim copies both
as sent, and never strips or reads that ending: `active` is what says whether the item is in use.

QuickBooks returns categories as items. dim keeps them, with `source_type` "Category" and all three accounts
null, so that a sub-item's parent can be found. A category can't be bought, so a consumer that lists items
should leave them out.

A bill line's `account` stays null for an item line. dim never fills it in from the item. A consumer that
works out a purchase's account uses the item's asset account if it has one, otherwise its expense account,
otherwise none, and labels it as derived. A stock item has both: its expense account (Cost of Goods Sold)
applies when it is sold, not when it is bought.

Match accounts by id. An item gives an account's short name, and a bill gives its full path.

### Classes and locations

`lines[].class` and `lines[].location` reference the app's own ids and names. A canonical record for
the lists themselves (`classification.v1`, with a `kind` of class, department, location or tracking
category) comes with onboarding discovery in the harness, and is not needed for the first slice.

## Templates

Each new schema gets QuickBooks Online and Xero templates, with `testdata` input, golden and
published files like the existing ones.

| Canonical | QuickBooks Online | Xero |
| --- | --- | --- |
| `bill.v1` | `Bill`, and `VendorCredit` as `type: credit_note`. Lines from `AccountBasedExpenseLineDetail` (account, class) and `ItemBasedExpenseLineDetail` (item, class, and a null account). The header's `DepartmentRef` as every line's location. `payment_terms` is null, because `SalesTermRef` on a bill has only the term's id. `LinkedTxn` of type `PurchaseOrder` as `order_reference`: `id` is the linked order's id, `name` is null. `number` is null when `DocNumber` is missing | `Invoices` with `Type = ACCPAY`, and `CreditNotes` with `Type = ACCPAYCREDIT`. Tracking categories as class and location. `Reference` as `number` when `InvoiceNumber` is empty |
| `bill_payment.v1` | `BillPayment`, `Line[].LinkedTxn` of type `Bill` as `applied_to` and of type `VendorCredit` as `credits_applied`; refused unless the first less the second is `TotalAmt`. `CheckPayment.BankAccountRef` or `CreditCardPayment.CCAccountRef` as `from_account` | `Payments` against `ACCPAY` invoices |
| `vendor.v1` | `Vendor` | `Contacts` with `IsSupplier = true` |
| `account.v1` | `Account`, inactive ones included. `FullyQualifiedName` as `full_name` | `Accounts` |
| `item.v1` | `Item`, inactive ones and categories included. `FullyQualifiedName` as `full_name`. `ExpenseAccountRef`, `IncomeAccountRef` and `AssetAccountRef` as the accounts | Not planned yet |
| `invoice.v2` | `Invoice`, and `CreditMemo` as `type: credit_note`. Lines from `SalesItemLineDetail`: `ItemAccountRef` as account, `ItemRef`, `ClassRef`. The header's `DepartmentRef` as every line's location. `SubTotalLineDetail` as the subtotal and `DiscountLineDetail` as the discount. `SalesTermRef.name` as `payment_terms`, null when only the id is sent. The purchase order and contract are null: QuickBooks has no standard field for the customer's | As v1, plus `ACCRECCREDIT` credit notes and tracking categories |

A QuickBooks reference that is sent without an id (a line's account, class, location or item, an
account's parent, or an item's parent or accounts) fails the contract. Null means that the app sent no
reference, never that it sent one that cannot be identified.

The payables and `invoice.v2` templates multiply amounts by 100, so they refuse a currency whose minor unit is not two
decimals (ISO 4217: yen, Kuwaiti dinar and others) instead of giving a wrong amount.

The QuickBooks home-currency stub in the existing templates (a missing `CurrencyRef` maps to USD)
applies to the new ones too, until the per-company currency lookup exists.

## Order of work

1. `bill.v1`, `vendor.v1`, `bill_payment.v1`, with QuickBooks templates. These unblock the harness's
   accounts payable workflows and the overview's payables tiles on real customer data.
2. `account.v1` and the line references (`account`, `class`, `location`) in `bill.v1`. These unblock
   breakdowns by department and account, and the harness's account mapping.
3. `invoice.v2` with credit notes, and the Xero templates for everything above.
4. Later, as harness workflows need them: `classification.v1`, `product.v1` and stock levels,
   `purchase_order.v1` (three-way reconciliation), and bank transactions shaped on ISO 20022
   (`camt.053` statement entries) for reconciliation.

## Testing

- Each schema validates its golden files, and `dimctl validate` resolves each template's `canonical`.
- Each template's golden test covers a credit note, a partly paid document, a line with no account,
  and a document with an order reference.
- A conformance test checks that every `x-en16931` value is a well-formed business-term id and that no
  id appears twice in one schema.

## Open questions

1. Decided 2026-12-25: `bill.v1.number` is required but may be null (see `bill.v1` above).
2. Whether credit notes should be their own records (`credit_note.v1`) rather than a `type` on invoices
   and bills. A `type` keeps one record for totals; separate records match how the apps store them.
