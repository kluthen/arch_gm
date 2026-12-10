---
id: rule_renewal_outcome
status: DRAFT
parents:
  - [[req_contract_segments]]
dependents:
  - [[specification_contract_account_state]]
  - [[specification_contract_renewal_step]]
type: RULE
layer: BUSINESS
version: 0.3
human_name: What a renewal does
priority: 2
tags: [v0.3, customer-model, contracts, notices]
---

# What a renewal does

## INTENT
A renewal's outcome is told as a business learns it: the account signs again, or leaves and takes its revenue with it.

## THE RULE / LOGIC
An account that renews starts a new term at the renewal instant, whose first invoice is issued then; notice account_renewed (info). An account that does not renew is lost: its status becomes lost, with the renewal instant as the instant it was lost and its cause; the segment's customers drop by one and its MRR loses the account's share; its users stop making traffic; notice account_lost (critical); the invoices already issued are still paid. A lost account stays in the state to the end, with no renewal date and no outlook. Its cause is unhappy with the service when R_bar was below the renewal threshold, and other reasons otherwise (a draw that went against good odds: budgets, a merger); that cause counts in the result's customers lost by cause and in the objective customers_lost_at_most.

## TECHNICAL INTERFACE
Notices account_renewed {segment, account, next_renewal} and account_lost {segment, account, cause: unhappy | other}; the account's status lost with lost_at and cause in the state; the result's account outcomes renewed and lost, its counts renewed and lost_accounts, and customers lost by cause.

## EXPECTATION
- A lost account's issued invoices are still paid on their due dates.
- A lost account is still in the state at the end, with status lost, lost_at at its renewal instant and its cause.
- An account lost with R_bar above the threshold counts as lost for other reasons.
