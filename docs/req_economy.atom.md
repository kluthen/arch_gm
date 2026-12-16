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
  - [[rule_cloud_storage_billing]]
  - [[rule_customers_pay_in_advance]]
  - [[rule_egress_charged]]
  - [[rule_hardware_ledger_entry_kinds]]
  - [[rule_hosting_prorated_to_the_second]]
  - [[rule_ledger_append_only]]
  - [[rule_money_exact_micro_units]]
  - [[rule_refund_requests]]
  - [[rule_single_currency_label]]
  - [[rule_site_box_not_billed_hosting]]
  - [[rule_unbilled_hosting_reported]]
  - [[specification_sim_books_api]]
type: REQUIREMENT
layer: BUSINESS
version: 0.4
priority: 1
parents:
  - [[req_run_an_online_service]]
human_name: Economy: money, ledger, billing, bankruptcy
---

# Economy: money, ledger, billing, bankruptcy

## INTENT
Cash decides the game: it is lost when the money runs out. By default the booking rules stay minimal (everything settles on the 1st of the month); a scenario may opt into cash at realistic times. The ledger has the shape that realistic billing rules need: usage meters, rate lines, dated cash entries of registered kinds.

## THE RULE / LOGIC
- A scenario has one currency, and every amount is exact.
- The ledger is an append-only journal of cash entries of registered kinds.
- Each box with no site meters, per second, the size it is billed at; hosting is charged from the meters. A box on a site is owned hardware: its parts are paid for when bought, never as hosting.
- Hosting charges, the subscription revenue of segments billed on the calendar, the recurring expenses due on the 1st and the service fees (internet lines and support contracts) are booked on the 1st of each calendar month. A scenario with day-level cash (anniversary or contract billing, an expense due on the month's last working day, refunds) also books, in a daily batch at 00:00 UTC, what falls due that day; a refund, an accepted offer's payment, a hardware purchase, a trip and an intervention are booked at their own tick. The cash checks (bankruptcy, cash objectives) run after every batch of cash entries that booked anything and after every entry booked outside a batch.
- Without day-level cash, cash moves only on the 1st and at the entries booked at their own tick, so bankruptcy can only happen then; with it, on any day. Either way the player sees it coming: the balance, the monthly recurring revenue, the recurring expenses and the unbilled hosting are visible, and so are the receivables and the cash movements the company knows of for the next 30 days.

## TECHNICAL INTERFACE
Scenario: currency; economy.starting_cash, economy.overdraft, economy.recurring_expenses[] {id, label, amount, due}; each segment's price_per_month and billing model; each size's price_per_month; each part model's price. Player view: cash, the ledger, MRR, unbilled, receivables and the upcoming movements.

## EXPECTATION
- Money is conserved: the balance always equals the starting cash plus the sum of the ledger's entries.
- Billing is exact to the micro-unit across 28-, 29-, 30- and 31-day months.
