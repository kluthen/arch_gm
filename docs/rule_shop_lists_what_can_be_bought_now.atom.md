---
id: rule_shop_lists_what_can_be_bought_now
status: DRAFT
human_name: The shop lists what can be bought now
tags: [v0.4, hardware, catalogue, visibility]
dependents: []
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
The player chooses among what they can actually buy, and knows more exists.

## THE RULE / LOGIC
The player's shop lists the part models and sizes that can be bought or used now, with their price and lead time; a more control reveals further options, under conditions.

## TECHNICAL INTERFACE
The player view's shop.

## EXPECTATION
A model the scenario does not make purchasable now is not orderable.
