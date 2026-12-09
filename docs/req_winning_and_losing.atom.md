---
id: req_winning_and_losing
status: STABLE
type: REQUIREMENT
priority: 1
human_name: Winning and losing
tags: [v0.1, winning-losing, objectives]
layer: BUSINESS
version: 0.1
parents:
  - [[req_run_an_online_service]]
dependents:
  - [[module_simulation]]
  - [[rule_end_of_game_result]]
  - [[rule_failures_on_one_tick_ordered]]
  - [[rule_objective_account_renews]]
  - [[rule_objective_customer_count]]
  - [[rule_objective_customer_count_per_segment]]
  - [[rule_objective_customers_lost_at_most]]
  - [[rule_objective_keep_cash_above]]
  - [[rule_objective_mrr_at_least]]
  - [[rule_objective_on_or_during]]
  - [[rule_objective_status]]
  - [[rule_objective_survive]]
  - [[rule_objectives_added_by_offers]]
---

# Winning and losing

## INTENT
The scenario sets what winning means; the game ends when it is decided and says why.

## THE RULE / LOGIC
- A scenario has at least one objective; survive is the usual first.
- The game ends at the first failure (lost, reason objective_failed:<index>), at bankruptcy (lost, reason bankrupt), or at the scenario's end.
- At the end, every objective resolves to met or failed; the game is won if all are met.
- "At the instant on" means the state after the last tick before on.

## TECHNICAL INTERFACE
Scenario objectives[] of {kind, params}; the game status (running, stopped, ended); the result document.

## EXPECTATION
A game whose objectives are all met at its end is won; any failure before the end ends it at that tick, lost.
