# Canonical Records

Generated from schemas/canonical/. Each record lists its fields,
whether they are required, and the EN 16931 business-term tag (x-en16931).

## account.v1.schema.json

**Title:** Account

| Field | Required | EN 16931 Tag |
| --- | --- | --- |
| active | yes |  |
| currency | yes |  |
| full_name | yes |  |
| name | yes |  |
| number | yes |  |
| parent | yes |  |
| source | yes |  |
| source_subtype | yes |  |
| source_type | yes |  |

## bill.v1.schema.json

**Title:** Bill

| Field | Required | EN 16931 Tag |
| --- | --- | --- |
| amount_due_minor | yes | BT-115 |
| amount_paid_minor | yes | BT-113 |
| contract_reference | no | BT-12 |
| currency | yes | BT-5 |
| due_date | no | BT-9 |
| issue_date | yes | BT-2 |
| lines | yes |  |
| lines.account | no | BT-133 |
| lines.amount_minor | yes | BT-131 |
| lines.class | no |  |
| lines.description | yes | BT-154 |
| lines.item | no | BT-153 |
| lines.location | no |  |
| lines.quantity | yes | BT-129 |
| lines.unit_amount_minor | yes | BT-146 |
| number | yes | BT-1 |
| order_reference | no | BT-13 |
| payment_terms | no | BT-20 |
| preceding_reference | no | BT-25 |
| source | yes |  |
| status | yes |  |
| subtotal_minor | yes | BT-106 |
| tax_minor | yes | BT-110 |
| total_minor | yes | BT-112 |
| type | yes | BT-3 |
| vendor | yes |  |

## bill_payment.v1.schema.json

**Title:** Bill payment

| Field | Required | EN 16931 Tag |
| --- | --- | --- |
| amount_minor | yes |  |
| applied_to | yes |  |
| applied_to.amount_minor | yes |  |
| applied_to.bill | yes |  |
| credits_applied | yes |  |
| credits_applied.amount_minor | yes |  |
| credits_applied.credit | yes |  |
| currency | yes |  |
| date | yes |  |
| from_account | yes |  |
| method | yes |  |
| source | yes |  |
| status | yes |  |
| vendor | yes |  |

## customer.v1.schema.json

**Title:** Customer

| Field | Required | EN 16931 Tag |
| --- | --- | --- |
| email | yes |  |
| name | yes |  |
| phone | yes |  |
| source | yes |  |

## invoice.v1.schema.json

**Title:** Invoice

| Field | Required | EN 16931 Tag |
| --- | --- | --- |
| amount_due_minor | yes |  |
| amount_paid_minor | yes |  |
| currency | yes |  |
| customer | yes |  |
| due_date | no |  |
| issue_date | yes |  |
| lines | yes |  |
| lines.amount_minor | yes |  |
| lines.description | yes |  |
| lines.quantity | yes |  |
| lines.unit_amount_minor | yes |  |
| number | yes |  |
| source | yes |  |
| status | yes |  |
| subtotal_minor | yes |  |
| tax_minor | yes |  |
| total_minor | yes |  |

## invoice.v2.schema.json

**Title:** Invoice

| Field | Required | EN 16931 Tag |
| --- | --- | --- |
| amount_due_minor | yes | BT-115 |
| amount_paid_minor | yes | BT-113 |
| contract_reference | no | BT-12 |
| currency | yes | BT-5 |
| customer | yes |  |
| discount_minor | yes | BT-107 |
| due_date | no | BT-9 |
| issue_date | yes | BT-2 |
| lines | yes |  |
| lines.account | no | BT-133 |
| lines.amount_minor | yes | BT-131 |
| lines.class | no |  |
| lines.description | yes | BT-154 |
| lines.item | no | BT-153 |
| lines.location | no |  |
| lines.quantity | yes | BT-129 |
| lines.unit_amount_minor | yes | BT-146 |
| number | yes | BT-1 |
| order_reference | no | BT-13 |
| payment_terms | no | BT-20 |
| preceding_reference | no | BT-25 |
| source | yes |  |
| status | yes |  |
| subtotal_minor | yes | BT-106 |
| tax_minor | yes | BT-110 |
| total_minor | yes | BT-112 |
| type | yes | BT-3 |

## item.v1.schema.json

**Title:** Item

| Field | Required | EN 16931 Tag |
| --- | --- | --- |
| active | yes |  |
| asset_account | yes |  |
| expense_account | yes |  |
| full_name | yes |  |
| income_account | yes |  |
| name | yes |  |
| parent | yes |  |
| source | yes |  |
| source_type | yes |  |

## payment.v1.schema.json

**Title:** Payment

| Field | Required | EN 16931 Tag |
| --- | --- | --- |
| amount_minor | yes |  |
| applied_to | yes |  |
| applied_to.amount_minor | yes |  |
| applied_to.invoice | yes |  |
| currency | yes |  |
| customer | yes |  |
| date | yes |  |
| source | yes |  |
| status | yes |  |

## vendor.v1.schema.json

**Title:** Vendor

| Field | Required | EN 16931 Tag |
| --- | --- | --- |
| active | yes |  |
| default_payment_terms | yes |  |
| email | yes |  |
| name | yes |  |
| phone | yes |  |
| source | yes |  |

