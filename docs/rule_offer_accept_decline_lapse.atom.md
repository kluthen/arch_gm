---
id: rule_offer_accept_decline_lapse
status: DRAFT
version: 0.3
human_name: Accepted, declined or lapsed
tags: [v0.3, offers, notices]
dependents:
  - [[specification_offer_state]]
type: RULE
layer: BUSINESS
priority: 2
parents:
  - [[req_offers]]
---

# Accepted, declined or lapsed

## INTENT
An offer always ends one way or another, and the player is told which.

## THE RULE / LOGIC
Accepting applies the offer's effects in order at the action's tick, with the notice offer_accepted (info). Declining closes the offer, with the notice offer_declined (info). An offer unanswered at its deadline lapses, with the notice offer_lapsed (warning), with the same effect as declining. A closed offer cannot be answered.

## TECHNICAL INTERFACE
Notices offer_accepted, offer_declined, offer_lapsed, each {offer, title}; the offer's status (accepted, declined, lapsed) and answered instant in the player view.

## EXPECTATION
- An accepted offer's effects all apply at the accepting tick, in their listed order.
- An offer left unanswered lapses at its opening tick plus answer_within and applies nothing.
