---
id: rule_wait_returns_on_arrival
status: DRAFT
priority: 2
human_name: The wait returns when the player arrives
dependents:
  - [[specification_player_location_state]]
type: RULE
layer: BUSINESS
tags: [v0.4, api, wait, repairs]
parents:
  - [[req_blocking_wait]]
  - [[rule_player_location]]
version: 0.4
---

# The wait returns when the player arrives

## INTENT
A player or a playtester travelling to a site need not poll.

## THE RULE / LOGIC
The blocking wait gains the reason arrived: it returns when the player reached a site since its since tick, at once if they already have.

## TECHNICAL INTERFACE
archgm game wait and GET /v1/games/{id}/wait: reason arrived.

## EXPECTATION
A wait issued while the player travels returns with reason arrived at the arrival tick.
