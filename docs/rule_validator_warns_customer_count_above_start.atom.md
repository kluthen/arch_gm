---
id: rule_validator_warns_customer_count_above_start
status: DRAFT
parents:
  - [[rule_customer_count_objective_is_a_floor]]
  - [[rule_validator_warnings]]
dependents: []
human_name: Validator warning: a customer count above the start
type: RULE
layer: BUSINESS
version: 0.4
priority: 2
tags: [v0.4, player-character, validator, objectives]
---

# Validator warning: a customer count above the start

## INTENT
The validator flags a customer count the player has no lever to reach.

## THE RULE / LOGIC
The validator adds a teaching warning, which does not fail validation, when a customer_count objective's at_least is above its segment's customers at the start (every segment's, without a segment) and no offer in the scenario can add customers to that segment.

## TECHNICAL INTERFACE
A warning in the validation report.

## EXPECTATION
- A scenario asking at least 75 customers of a segment that starts with 50, with no offer adding customers to it, validates with the warning.
- A scenario asking at least 8 of a segment's 10 starting customers gets no such warning.
