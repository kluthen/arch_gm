---
id: rule_unlock_models_offer_effect
status: DRAFT
version: 0.4
priority: 2
human_name: Offer effect: unlock part models
parents:
  - [[req_hardware_catalogue]]
  - [[req_offer_effects]]
type: RULE
tags: [v0.4, offers, hardware, catalogue]
dependents:
  - [[specification_shop_state]]
layer: BUSINESS
---

# Offer effect: unlock part models

## INTENT
A deal can open hardware the company could not buy before: a vendor's partnership, a new supplier.

## THE RULE / LOGIC
The offer effect unlock_models takes one parameter, models: 1 to 16 part model ids, each listed in the scenario's hardware models. Accepted, it marks each of them shown in the shop, so the player can see and order them from the accepting tick.

## TECHNICAL INTERFACE
Offer params.effects[] entry {kind: unlock_models, models: [1 to 16 model ids listed in the scenario]}.

## EXPECTATION
- A model marked hidden is absent from the shop until the offer naming it in unlock_models is accepted, then shown and orderable.
- An unlock_models effect naming a model the scenario does not list, or with no model or more than 16, is refused.
