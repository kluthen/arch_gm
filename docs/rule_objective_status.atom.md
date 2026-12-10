---
id: rule_objective_status
status: STABLE
type: RULE
version: 0.4
human_name: Objective status
parents:
  - [[req_winning_and_losing]]
layer: BUSINESS
priority: 2
tags: [v0.1, winning-losing, objectives]
dependents: []
---

# Objective status

## INTENT
The player always knows where each objective stands, including one the game could not judge.

## THE RULE / LOGIC
An objective's status is pending during play, then met, failed, or unresolved: unresolved when the game ended before the objective could be judged (a customer_count dated after a loss, an objective whose period had not ended when the game was lost, an account_renews added by an offer whose renewal falls at or after the end, a push_prospects_lost_at_most whose push had not ended). An unresolved objective never costs the win. An objective met before the end is announced by a notice.

## TECHNICAL INTERFACE
Objective statuses in the player view and the result; notices objective_met and objective_failed.

## EXPECTATION
A customer_count dated after the tick at which the game was lost reports unresolved.
