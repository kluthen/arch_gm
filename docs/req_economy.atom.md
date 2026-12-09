---
id: req_economy
status: STABLE
tags: [v0.1, economy]
dependents:
  - [[module_ledger]]
  - [[req_cash_at_realistic_times]]
  - [[rule_bankruptcy_below_overdraft]]
  - [[rule_billing_on_the_first]]
  - [[rule_box_billed_in_every_state]]
  - [[rule_customers_pay_in_advance]]
  - [[rule_hosting_prorated_to_the_second]]
  - [[rule_ledger_append_only]]
  - [[rule_money_exact_micro_units]]
  - [[rule_refund_requests]]
  - [[rule_single_currency_label]]
  - [[rule_unbilled_hosting_reported]]
type: REQUIREMENT
layer: BUSINESS
version: 0.1
priority: 1
parents:
  - [[req_run_an_online_service]]
human_name: Economy: money, ledger, billing, bankruptcy
---

# Economy: money, ledger, billing, bankruptcy

## INTENT
Cash decides the game: it is lost when the money runs out. The booking rules stay minimal (everything settles on the 1st of the month), while the ledger already has the shape that realistic billing rules need: usage meters, rate lines, dated cash entries of registered kinds.

## THE RULE / LOGIC
- A scenario has one currency, and every amount is exact.
- The ledger is an append-only journal of cash entries of registered kinds.
- Each box meters, per second, the size it is billed at; hosting is charged from the meters.
- Subscription revenue, hosting charges and recurring expenses are booked on the 1st of each calendar month; the cash checks (bankruptcy, cash objectives) run after every batch of cash entries.
- Cash moves only on the 1st, so bankruptcy can only happen then; the player sees it coming, since the balance, the monthly recurring revenue, the recurring expenses and the unbilled hosting are all visible.

## TECHNICAL INTERFACE
Scenario: currency; economy.starting_cash, economy.overdraft, economy.recurring_expenses[] {id, label, amount}; each segment's price_per_month; each size's price_per_month. Player view: cash, the ledger, MRR, unbilled.

## EXPECTATION
- Money is conserved: the balance always equals the starting cash plus the sum of the ledger's entries.
- Billing is exact to the micro-unit across 28-, 29-, 30- and 31-day months.
