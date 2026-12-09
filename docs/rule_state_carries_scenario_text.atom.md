---
id: rule_state_carries_scenario_text
status: DRAFT
type: RULE
version: 0.2
priority: 2
human_name: A game's state carries its scenario's text
tags: [v0.2, api, visibility, scenarios]
parents:
  - [[req_player_view]]
layer: BUSINESS
dependents:
  - [[entity_state_document]]
---

# A game's state carries its scenario's text

## INTENT
A game never depends on its scenario file still being there: what the player is told about the scenario travels with the game.

## THE RULE / LOGIC
The player view's state carries the scenario's title, start, end, currency, briefing and objectives (each with its kind and parameters), so they stay readable for as long as the game exists, whatever becomes of its scenario file. The briefing is plain text, its paragraphs separated by a blank line; it names the company, which has no field of its own.

## TECHNICAL INTERFACE
GET /v1/games/{id} in the player view: title, start, end, currency, briefing, objectives.

## EXPECTATION
With its scenario no longer in the server's scenarios, a game's state still gives the scenario's title, dates, currency, briefing and objectives.
