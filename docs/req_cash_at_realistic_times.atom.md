---
id: req_cash_at_realistic_times
status: DRAFT
parents:
  - [[req_economy]]
dependents:
  - [[rule_anniversary_billing]]
  - [[rule_cash_checks_on_any_day]]
  - [[rule_cash_timing_in_view]]
  - [[rule_contract_invoicing]]
  - [[rule_daily_batch]]
  - [[rule_new_ledger_entry_kinds]]
  - [[rule_payroll_last_working_day]]
layer: BUSINESS
priority: 1
human_name: Cash at realistic times
tags: [v0.3, economy, cash-timing]
type: REQUIREMENT
version: 0.3
---

# Cash at realistic times

## INTENT
Cash moves at its own times: revenue on each customer's billing date, invoices paid weeks after they are sent, payroll at month end. A profitable company can still run out of cash, and the player sees what is coming.

## THE RULE / LOGIC
- A scenario that uses none of the following books exactly as with billing on the 1st alone.
- Self-serve customers may pay on their own anniversary of sign-up, monthly or yearly (billing model anniversary); contract accounts are invoiced per period and pay at net terms (billing model contract_invoice); a recurring expense may fall due on the month's last working day (payroll); unhappy customers' refunds arrive days later.
- Money invoiced and not yet paid is a receivable, not cash.
- The player sees the receivables and the cash movements the company knows of for the next 30 days.
- Left out: late payers and bad debt; cloud usage charged on the 3rd of the next month; hardware paid at order. Hosting stays charged on the 1st.

## TECHNICAL INTERFACE
Billing trait models anniversary and contract_invoice; the recurring expense field due; ledger kinds invoice_payment, refund, offer_payment; the player view's receivables and upcoming movements.

## EXPECTATION
- A scenario with only monthly_calendar segments and expenses due on the 1st books exactly as before, entry for entry.
- A company whose MRR exceeds its costs can still go bankrupt while a large invoice is unpaid.
