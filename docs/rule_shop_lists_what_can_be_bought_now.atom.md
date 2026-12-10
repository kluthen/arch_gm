---
id: rule_shop_lists_what_can_be_bought_now
status: DRAFT
human_name: The shop lists what can be bought now
tags: [v0.4, hardware, catalogue, visibility]
dependents:
  - [[specification_shop_state]]
type: RULE
layer: BUSINESS
version: 0.4
priority: 2
parents:
  - [[req_hardware_catalogue]]
  - [[req_visibility_and_availability]]
---

# The shop lists what can be bought now

## INTENT
The player chooses among what they can actually buy, knows more exists, and learns why it cannot be had yet.

## THE RULE / LOGIC
The game master marks each part model and each size of a scenario for the shop: shown (the default), listed with its price and lead time (and a part model's kind fields) and orderable; more, listed under a more control with the game master's reason it cannot be bought, not orderable; hidden, absent from the shop until an offer's unlock_models or a catalogue_change event marks it otherwise. A size without a mark keeps its earlier behaviour: one an offer's unlock_sizes adds is hidden until the offer is accepted, the others are listed.

## TECHNICAL INTERFACE
The player view's shop: entries with their mark (shown | more) and, for more, the reason; a model's or size's optional shop (shown | more | hidden) and reason in the scenario.

## EXPECTATION
- A model marked more appears under the more control with its reason and cannot be ordered.
- A model marked hidden is absent from every player document until unlocked.
- A size without a mark is listed as before.
