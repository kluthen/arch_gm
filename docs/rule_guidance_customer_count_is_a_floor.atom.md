---
id: rule_guidance_customer_count_is_a_floor
status: DRAFT
version: 0.4
priority: 2
tags: [v0.4, player-character, objectives, authoring]
human_name: Guidance: a customer count is a floor
type: RULE
parents:
  - [[req_scenario_authoring]]
  - [[rule_customer_count_objective_is_a_floor]]
dependents: []
layer: BUSINESS
---

# Guidance: a customer count is a floor

## INTENT
The game master's guidance for customer_count keeps a count a floor.

## THE RULE / LOGIC
The catalogue's guidance on when to use customer_count tells the game master to set at_least a little below the segment's starting customers, and never above them unless an offer in the scenario can bring them (an objective the offer adds, or a deal the briefing names): a count above the start is otherwise growth the player has no lever for.

## TECHNICAL INTERFACE
customer_count's registry entry guidance, generated into the game master's catalogue.

## EXPECTATION
The game master's catalogue entry for customer_count says the count is never above the starting customers unless an offer in the scenario can bring them, an objective the offer adds or a deal the briefing names.
