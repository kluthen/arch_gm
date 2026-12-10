---
id: rule_objectives_added_by_offers
status: DRAFT
layer: BUSINESS
version: 0.3
tags: [v0.3, winning-losing, objectives, offers]
parents:
  - [[req_offer_effects]]
  - [[req_winning_and_losing]]
dependents:
  - [[rule_offer_added_objective_words]]
  - [[specification_offer_effects_registry]]
  - [[specification_offer_state]]
type: RULE
priority: 2
human_name: Objectives added by offers
---

# Objectives added by offers

## INTENT
An offer's obligation is an objective like any other, named the same way.

## THE RULE / LOGIC
An objective added by an offer takes its index after the scenario's objectives, in acceptance order, for objective_failed:<index>. Its instants may be offsets from the acceptance. A game has at most 32 objectives, those offers add included.

## TECHNICAL INTERFACE
The add_objective effect; result reason objective_failed:<index>.

## EXPECTATION
In a scenario of three objectives, the objective of the first offer accepted has index 3.
