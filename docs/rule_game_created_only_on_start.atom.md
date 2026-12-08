---
id: rule_game_created_only_on_start
status: DRAFT
type: RULE
layer: BUSINESS
priority: 2
human_name: A game is created only when the player starts it
tags: [v0.2, ui, player]
parents:
  - [[req_browser_ui]]
dependents: []
version: 0.2
---

# A game is created only when the player starts it

## INTENT
Looking at a scenario costs nothing: backing out of a briefing leaves no game behind.

## THE RULE / LOGIC
Choosing a scenario shows its briefing and objectives. The game is created and joined only when the player starts it, as one step for the player; the clock then starts at x1.

## TECHNICAL INTERFACE
The scenarios listing; game creation and join.

## EXPECTATION
Opening a briefing and backing out leaves the server's games list unchanged; starting a game leaves it joined and running at x1.
