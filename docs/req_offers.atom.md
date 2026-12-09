---
id: req_offers
status: DRAFT
version: 0.3
priority: 1
tags: [v0.3, offers, events]
parents:
  - [[req_run_an_online_service]]
layer: BUSINESS
human_name: Offers
dependents:
  - [[req_offer_effects]]
  - [[rule_listing_target_kind]]
  - [[rule_offer_accept_decline_lapse]]
  - [[rule_offer_answer_actions]]
  - [[rule_offer_drops_speed_to_x1]]
  - [[rule_offer_requirements_are_words]]
  - [[rule_offer_wakes_the_wait]]
  - [[rule_validator_accept_run]]
type: REQUIREMENT
---

# Offers

## INTENT
An offer is a trade-off put to the player: a big account brings revenue and obligations, a tool or a discount brings a cost or a constraint. The game master schedules it with its terms, its requirements in words and a deadline; the player accepts or declines. Every later version reuses offers to bring its theme in.

## THE RULE / LOGIC
- An offer is made by a scenario event of kind opportunity. Its parameters: category (business or tech, a label), title (text), offer (text), requirements (text, optional), answer_within (1 hour to 30 days), effects (1 to 16). Business offers bring customers and deals; tech offers bring tools, discounts or free tiers.
- When the event fires, the offer opens, its id the event's id (for an occurrence n of a background event, counted from 1, the id is <event-id>:<n>, a colon being a character no identifier contains, so it cannot collide with another event's id), with the notice offer_received (info).
- The offer's deadline is its opening tick plus answer_within, in game time.
- The player sees each open offer (id, category, title, offer and requirements text, deadline, each effect described in words) and the answered ones in the log.
- What the roadmap calls a constraint is written as an objective the offer attaches, not as an effect of its own.
- A sales pipeline is not modelled; offers stand in for it.

## TECHNICAL INTERFACE
Scenario event {id, kind: opportunity, timing, expect: offered, params: {category, title, offer, requirements, answer_within, effects}}; the open offers in the player view; notice offer_received.

## EXPECTATION
- An opportunity event opens an offer at its tick, visible in the player view with its deadline.
- An opportunity with 17 effects, or an answer_within of 31 days, is refused.
