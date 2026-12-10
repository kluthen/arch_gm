---
id: req_contract_segments
status: DRAFT
type: REQUIREMENT
layer: BUSINESS
version: 0.3
human_name: Contract segments and accounts
parents:
  - [[req_full_customer_model]]
dependents:
  - [[rule_contract_invoicing]]
  - [[rule_objective_account_renews]]
  - [[rule_renewal_after_end_pending]]
  - [[rule_renewal_by_draw]]
  - [[rule_renewal_outcome]]
  - [[rule_renewal_outlook]]
  - [[specification_contract_account_state]]
priority: 1
tags: [v0.3, customer-model, contracts]
---

# Contract segments and accounts

## INTENT
Business customers under contract defer the bill: an account does not cancel during an outage; it decides months later, at renewal, on how the whole term went and how it ended.

## THE RULE / LOGIC
- The segment kind contract holds accounts. An account is one customer with many users; its users make the traffic, through the segment's journeys, and share the segment's satisfaction.
- Account fields: id (unique in the segment), label, users (1 to 100,000), contract_value (money per year, at most 10,000,000.00), term_months (1 to 36), started (the current term's start, an instant that may be before the scenario's start; required in the file, absent from an account an offer adds), invoicing (annual, quarterly or monthly), payment_terms_days (0 to 120, default 30). A contract segment has 0 to 100 accounts, those offers add included.
- Accounts leave only at renewal and join only through offers: the segment has no churn and no acquisition.
- An account is active or lost. Every account that has been in the game stays in the state to the end; a lost one keeps the instant it was lost and its cause.
- The segment's customers are its active accounts; its monthly recurring revenue is the sum of its active accounts' contract_value divided by 12, rounded down to the micro-unit. A lost account counts in neither.
- The player sees each account's label, users, contract value, term, invoicing, payment terms and status; for an active account its renewal date and outlook, for a lost one when it was lost and why; never its renewal probability.

## TECHNICAL INTERFACE
Segment kind contract with accounts[] of {id, label, users, contract_value, term_months, started, invoicing, payment_terms_days}; the player view's accounts per contract segment, each with status active or lost (lost_at, cause once lost).

## EXPECTATION
- A contract segment's customer count is its number of active accounts, and its MRR the sum of their yearly values over 12.
- An account lost at renewal stays listed with status lost, and leaves the segment's customers and MRR.
- An account in the file without started, or with 101 accounts in one segment, is refused.
- An outage never makes an account leave before its renewal.
