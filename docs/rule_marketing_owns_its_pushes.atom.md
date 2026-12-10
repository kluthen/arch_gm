---
id: rule_marketing_owns_its_pushes
status: DRAFT
human_name: Marketing owns its pushes
layer: BUSINESS
priority: 2
tags: [v0.4, player-character, pushes]
dependents:
  - [[rule_guidance_pushes_are_marketings]]
type: RULE
version: 0.4
parents:
  - [[req_marketing_pushes]]
  - [[req_player_character]]
---

# Marketing owns its pushes

## INTENT
Campaigns, launches and talks are marketing's; the player meets their consequences.

## THE RULE / LOGIC
The player never designs or starts a campaign. A marketing push reaches the player in one of three ways: announced ahead or at its start, when the player is informed; not announced, when the player meets it as load and sign-ups; or as an offer asking whether the platform can take it, when the player decides the platform's readiness only, never the campaign's design.

## TECHNICAL INTERFACE
marketing_push events and their announce parameter; an offer whose effect starts a push. No player action starts or shapes a push.

## EXPECTATION
- No player action starts, sizes or schedules a marketing push.
- A push put to the player through an offer is presented as marketing's request about the platform's readiness.
