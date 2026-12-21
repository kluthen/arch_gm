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
  - [[rule_every_offer_binds_the_player]]
  - [[rule_listing_target_kind]]
  - [[rule_offer_accept_decline_lapse]]
  - [[rule_offer_answer_actions]]
  - [[rule_offer_drops_speed_to_x1]]
  - [[rule_offer_requirements_are_words]]
  - [[rule_offer_wakes_the_wait]]
  - [[rule_offers_name_who_brings_them]]
  - [[rule_playtester_answers_offers]]
  - [[rule_validator_accept_run]]
  - [[specification_offer_state]]
  - [[specification_sim_market_api]]
  - [[specification_sim_market_front]]
type: REQUIREMENT
---

# Offers

## INTENT
An offer is a trade-off put to the player: a big account brings revenue and obligations, a tool or a discount brings a cost or a constraint. The game master schedules it with its terms, its requirements in words and a deadline; the player accepts or declines. Every later version reuses offers to bring its theme in.

## THE RULE / LOGIC
- An offer is made by a scenario event of kind opportunity. Its parameters: category (business or tech, a label), title (text), offer (text), requirements (text, optional), answer_within (1 hour to 30 days), effects (1 to 16). Business offers bring customers and deals; tech offers bring tools, discounts or free tiers.
- When the event fires, the offer opens, its id the event's id (for an occurrence n of a background event, counted from 1, the id is <event-id>:<n>, a colon being a character no identifier contains, so it cannot collide with another event's id), with the notice offer_received (info).
- The offer's deadline is its opening tick plus answer_within, in game time.
- The player view lists every offer that has opened, in opening order: its id, category, title, offer and requirements text, opening instant, deadline, status (open, accepted, declined or lapsed), the instant it was answered (absent while open), and each effect with its kind, its fields and a sentence the server writes to describe it ("Adds the account Hartley Group to Accounting firms, 400 users, 36000.00 a year for 12 months, invoiced quarterly at net 60."). An added objective's sentence words the objective as the player view words objectives, by labels, never by its kind id or raw parameters, with an offset from the acceptance in words ("A new objective: at least 8 customers in Bakeries by 30 days after accepting."). A client shows that sentence and words no effect itself. Answers also stand in the action log.
- What the roadmap calls a constraint is written as an objective the offer attaches, not as an effect of its own.
- A sales pipeline is not modelled; offers stand in for it.

## TECHNICAL INTERFACE
Scenario event {id, kind: opportunity, timing, expect: offered, params: {category, title, offer, requirements, answer_within, effects}}; the player view's offers[] {id, category, title, offer, requirements, opened, deadline, status: open | accepted | declined | lapsed, answered, effects[] {kind, its fields, text}}; notice offer_received {offer, title, deadline}.

## EXPECTATION
- An opportunity event opens an offer at its tick, visible in the player view with its deadline and status open.
- An answered offer stays in the player view with its status and the instant it was answered.
- Every effect in the player view carries the server's sentence describing it.
- An opportunity with 17 effects, or an answer_within of 31 days, is refused.
