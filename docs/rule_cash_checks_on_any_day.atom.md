---
id: rule_cash_checks_on_any_day
status: DRAFT
layer: BUSINESS
human_name: Cash checked on any day
parents:
  - [[req_cash_at_realistic_times]]
  - [[rule_bankruptcy_below_overdraft]]
dependents:
  - [[specification_daily_batch_queue_entry]]
type: RULE
version: 0.3
priority: 2
tags: [v0.3, economy, cash-timing, winning-losing]
---

# Cash checked on any day

## INTENT
Cash can run out on any day, and the game says so the moment it does.

## THE RULE / LOGIC
An entry booked outside a daily batch (a refund, an offer's payment) is booked at its tick and the cash checks run at once. Bankruptcy and cash objectives can therefore be decided on any day, not only on the 1st.

## TECHNICAL INTERFACE
The cash checks; result reason bankrupt.

## EXPECTATION
An invoice payment day, an anniversary revenue day or a refund can each be the tick a game goes bankrupt, between two 1sts.
