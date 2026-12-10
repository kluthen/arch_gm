---
id: rule_contract_invoicing
status: DRAFT
type: RULE
layer: BUSINESS
version: 0.3
parents:
  - [[req_cash_at_realistic_times]]
  - [[req_contract_segments]]
dependents:
  - [[specification_contract_invoices_state]]
priority: 2
human_name: Billing model contract_invoice
tags: [v0.3, economy, cash-timing, contracts, billing]
---

# Billing model contract_invoice

## INTENT
Contracts defer the cash: an account is invoiced per period and pays weeks later, so a big deal can leave a small company short of cash.

## THE RULE / LOGIC
Under the billing model contract_invoice, each account's term total is contract_value x term_months / 12, rounded down to the micro-unit. The term is cut, from its start, into invoicing periods of 12, 3 or 1 months (annual, quarterly, monthly): ceil(term_months / period) periods, the last one shorter when the term is not a whole number of periods. An invoice is issued at the start of each period: a full period's invoice is contract_value x period / 12, rounded down; the last takes the remainder of the term's total (a 14-month term invoiced annually has invoices of 12 and 2 months' value). An invoice is paid at the first daily batch at or after its issue instant plus payment_terms_days days, as an invoice_payment entry; a net-0 invoice issued at 00:00 is therefore paid that same day. Until paid it is a receivable, not cash. Invoices issued before the start and paid strictly after it are receivables at the start. An account that does not renew still pays what it was invoiced. Every invoice is paid on time.

## TECHNICAL INTERFACE
Billing trait model contract_invoice; account fields invoicing and payment_terms_days; ledger kind invoice_payment; receivables in the player view.

## EXPECTATION
- A 12-month contract of 12,000.00 invoiced quarterly at net 60 issues four invoices of 3,000.00, each paid 60 days after its issue.
- The invoices of a term always add up to the term's total, to the micro-unit.
