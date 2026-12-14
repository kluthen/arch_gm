---
id: rule_two_views
status: STABLE
parents:
  - [[req_visibility_and_availability]]
dependents:
  - [[entity_state_document]]
  - [[module_view]]
  - [[rule_omniscient_box_cause]]
  - [[rule_omniscient_customer_observables]]
  - [[specification_observable_names]]
  - [[specification_v03_view_documents]]
  - [[specification_v04_view_documents]]
  - [[specification_v05_durability_view]]
  - [[specification_v05_view_documents]]
layer: BUSINESS
priority: 2
type: RULE
version: 0.1
human_name: Two views: player and omniscient
tags: [v0.1, visibility]
---

# Two views: player and omniscient

## INTENT
Players see the player's view; authors can see everything when they ask for it.

## THE RULE / LOGIC
A view is a projection of the full game state. The player view is used by a human player, the playtester and, later, observers. The omniscient view, used by the validator, the game master while tuning, tests and debugging, sees everything, including the event schedule and every flow and customer quantity. The player view is the default everywhere; the omniscient view must be asked for explicitly and is served to authors only.

## TECHNICAL INTERFACE
--view player|omniscient on commands; ?view= on HTTP reads and the stream.

## EXPECTATION
A read without a view parameter returns the player view.
