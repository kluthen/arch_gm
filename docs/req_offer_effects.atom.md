---
id: req_offer_effects
status: DRAFT
type: REQUIREMENT
version: 0.4
human_name: Offer effects
layer: BUSINESS
priority: 1
tags: [v0.3, v0.4, offers, registries]
parents:
  - [[req_offers]]
dependents:
  - [[rule_availability_widened_by_offers]]
  - [[rule_objectives_added_by_offers]]
  - [[rule_unlock_models_offer_effect]]
  - [[specification_offer_effects_registry]]
  - [[specification_segment_activation]]
  - [[specification_sim_registry_ports]]
---

# Offer effects

## INTENT
What accepting an offer does is a set of typed effects from a registry, so every later version adds effects rather than structure.

## THE RULE / LOGIC
Effects form a new registry, each entry a typed effect:
- cash: amount (signed money, at most 1,000,000,000.00 in absolute value); books an offer_payment at once, and the cash checks run.
- add_expense: a recurring expense line, its due schedule included; added, and first paid on its next due date.
- activate_segment: a segment declared inactive becomes active with its initial customers or accounts; notice segment_activated (info).
- add_account: a contract segment, active at the start or activated by an earlier effect of the same offer (any other is refused by the validator), and an account without started; the account joins, its term starting at the next 00:00 UTC, its first invoice issued then.
- add_objective: an objective, added after the scenario's objectives in acceptance order; its instants may be offsets from the acceptance, written +30d.
- unlock_actions: action kinds added to the availability.
- unlock_sizes: a box and sizes added to its resize list (a discount or a free tier is a cheaper size made available).
- unlock_models: part models of the scenario marked shown in the shop, so they can be ordered.
- start_push: a self-serve segment, a marketing push's parameters and an optional delay (0 to 30 days); the push starts at the acceptance tick plus delay, announced at its start.
Providers and monitoring arrive in later versions as more effects or more unlockable entries.

## TECHNICAL INTERFACE
Offer params.effects[] of {kind, ...}: cash, add_expense, activate_segment, add_account, add_objective, unlock_actions, unlock_sizes, unlock_models, start_push.

## EXPECTATION
- Each effect, accepted, does what its entry says at the accepting tick (or, for add_account and start_push, at the stated later instant).
- An effect of an unknown kind is refused with the list of known kinds.
