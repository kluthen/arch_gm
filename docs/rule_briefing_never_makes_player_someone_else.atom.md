---
id: rule_briefing_never_makes_player_someone_else
status: DRAFT
type: RULE
layer: BUSINESS
version: 0.4
tags: [v0.4, player-character, objectives]
parents:
  - [[req_objective_wording]]
  - [[req_player_character]]
priority: 2
dependents: []
human_name: The briefing never makes the player someone else
---

# The briefing never makes the player someone else

## INTENT
The game speaks to the player as the technical co-founder and never casts them as someone else (OW6).

## THE RULE / LOGIC
The briefing, the offers and their requirements never make the player someone else or put a role the player holds in another's mouth: no "your engineer estimates", since the player is the engineer. An estimate or a claim comes from a party who could make it, named (a customer's IT team, marketing, a vendor).

## TECHNICAL INTERFACE
The scenario's briefing; the opportunity event's offer and requirements texts.

## EXPECTATION
No shipped briefing or offer text attributes to "your engineer", or to any other role the player holds, an estimate or a decision.
