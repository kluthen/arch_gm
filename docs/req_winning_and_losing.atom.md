---
id: req_winning_and_losing
status: STABLE
type: REQUIREMENT
priority: 1
human_name: Winning and losing
tags: [v0.1, winning-losing, objectives]
layer: BUSINESS
version: 0.4
parents:
  - [[req_run_an_online_service]]
dependents:
  - [[module_simulation]]
  - [[req_objective_wording]]
  - [[rule_end_of_game_result]]
  - [[rule_failures_on_one_tick_ordered]]
  - [[rule_objective_account_renews]]
  - [[rule_objective_customer_count]]
  - [[rule_objective_customer_count_per_segment]]
  - [[rule_objective_customers_lost_at_most]]
  - [[rule_objective_keep_cash_above]]
  - [[rule_objective_mrr_at_least]]
  - [[rule_objective_on_or_during]]
  - [[rule_objective_push_prospects_lost_at_most]]
  - [[rule_objective_status]]
  - [[rule_objective_survive]]
  - [[rule_objectives_added_by_offers]]
  - [[rule_service_tiers_and_objectives]]
---

# Winning and losing

## INTENT
The scenario sets what winning means; the game ends when it is decided and says why.

## THE RULE / LOGIC
- A scenario has at least one objective; survive is the usual first. Offers may add objectives during play.
- Each objective is judged at an instant (on) or over a period (during), each kind with its default; survive, account_renews and push_prospects_lost_at_most take neither.
- The game ends at the first failure (lost, reason objective_failed:<index>, the scenario's objectives indexed from 0 in file order, then those offers added, in acceptance order), at bankruptcy (lost, reason bankrupt), or at the scenario's end.
- At the end, every objective resolves to met or failed, except one that cannot be judged by then, which stays unresolved; the game is won if none failed: an unresolved objective never costs the win.
- "At the instant on" means the state after the last tick before on.

## TECHNICAL INTERFACE
Scenario objectives[] of {kind, params} (params may carry on or during); objectives added by offers; the game status (running, stopped, ended); the result document.

## EXPECTATION
A game that reaches its end with no objective failed is won; any failure before the end ends it at that tick, lost.
