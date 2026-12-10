---
id: rule_offer_wakes_the_wait
status: DRAFT
tags: [v0.3, offers, live-play, wait]
parents:
  - [[req_blocking_wait]]
  - [[req_offers]]
dependents:
  - [[specification_offer_speed_wait_and_strides]]
priority: 2
human_name: An offer wakes the wait
type: RULE
layer: BUSINESS
version: 0.3
---

# An offer wakes the wait

## INTENT
A client waiting for what matters is woken by an offer, so a player or an agent never misses a deadline while it waits.

## THE RULE / LOGIC
The blocking wait gains the reason offer: it returns with reason offer when an offer opened since its since tick, at once if one already did. When an alert fires on the tick an offer opens, the wait returns with reason alert, and the notices since its since tick include the offer_received.

## TECHNICAL INTERFACE
archgm game wait and GET /v1/games/{id}/wait: reason offer.

## EXPECTATION
- A wait started before an offer opens returns with reason offer at its opening; a wait started after it opened, with since before the opening, returns at once.
- A wait over a tick where an alert fires and an offer opens returns with reason alert, its notices including the offer_received.
