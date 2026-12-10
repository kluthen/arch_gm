---
id: rule_availability_widened_by_offers
status: DRAFT
dependents:
  - [[specification_availability_state]]
  - [[specification_offer_effects_registry]]
layer: BUSINESS
version: 0.3
priority: 2
parents:
  - [[req_offer_effects]]
  - [[rule_availability_three_layers]]
type: RULE
human_name: Offers widen availability
tags: [v0.3, offers, availability]
---

# Offers widen availability

## INTENT
What a business can do grows with the deals it makes.

## THE RULE / LOGIC
The scenario layer of availability is game state that changes: it starts from the scenario's availability block and is widened by the unlock_actions and unlock_sizes effects of accepted offers. It is part of the state, its hash and the replay. The listing's more_locked flag is computed against the current availability. A precondition still depends only on what the player sees.

## TECHNICAL INTERFACE
The availability state; the actions listing and its more_locked flag.

## EXPECTATION
- After an accepted offer unlocks a size, resize to it appears in the listing; before, it did not.
- Replaying a game in which an offer unlocked an action reproduces the same listings tick by tick.
