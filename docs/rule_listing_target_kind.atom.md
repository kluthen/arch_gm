---
id: rule_listing_target_kind
status: DRAFT
layer: BUSINESS
human_name: The listing names each target's kind
tags: [v0.3, offers, api, availability]
version: 0.3
priority: 2
parents:
  - [[req_offers]]
  - [[req_visibility_and_availability]]
dependents:
  - [[specification_offer_answer_actions]]
type: RULE
---

# The listing names each target's kind

## INTENT
A client can tell what an action's target is without guessing from its name.

## THE RULE / LOGIC
Each entry of the actions listing carries target_kind: box or offer.

## TECHNICAL INTERFACE
Listing entries {kind, target, target_kind, label, params}.

## EXPECTATION
Restart and resize entries have target_kind box; accept_offer and decline_offer entries have target_kind offer.
