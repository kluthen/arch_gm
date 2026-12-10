---
id: rule_resize_price_shown_first
status: STABLE
tags: [v0.2, ui, game-screen, economy]
version: 0.2
human_name: A resize shows its price before it is sent
parents:
  - [[req_ui_game_screen]]
dependents: []
type: RULE
layer: BUSINESS
priority: 2
---

# A resize shows its price before it is sent

## INTENT
The player knows what a resize costs and what it does before committing to it.

## THE RULE / LOGIC
Before a resize is sent, the player sees the chosen size's specs and monthly price beside the current size's, and that the box will be down while it restarts at its new size.

## TECHNICAL INTERFACE
The resize action's parameters; the sizes and prices in the player view.

## EXPECTATION
No resize is sent without the new and current specs and prices, and the restart downtime, having been shown.
