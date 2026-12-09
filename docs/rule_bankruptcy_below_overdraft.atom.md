---
id: rule_bankruptcy_below_overdraft
status: STABLE
human_name: Bankruptcy below the overdraft
dependents:
  - [[module_ledger]]
  - [[rule_cash_checks_on_any_day]]
layer: BUSINESS
version: 0.1
priority: 2
tags: [v0.1, economy, winning-losing]
parents:
  - [[req_economy]]
type: RULE
---

# Bankruptcy below the overdraft

## INTENT
The game is lost when the money runs out.

## THE RULE / LOGIC
After every batch of cash entries in a tick, if the balance is below minus the overdraft, the game ends, lost, with reason bankrupt. The overdraft is a scenario amount, 0.00 by default, so a balance of exactly minus the overdraft (zero by default) survives.

## TECHNICAL INTERFACE
Scenario field economy.overdraft; result reason bankrupt.

## EXPECTATION
A balance of exactly −overdraft survives; one micro-unit below it ends the game, lost, bankrupt.
