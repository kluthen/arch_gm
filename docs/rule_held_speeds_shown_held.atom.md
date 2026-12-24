---
id: rule_held_speeds_shown_held
status: STABLE
layer: BUSINESS
version: 0.2
priority: 2
dependents:
  - [[specification_sim_speed_holds_read]]
type: RULE
human_name: Held speeds are shown held
tags: [v0.2, ui, game-screen, speed, alerting]
parents:
  - [[req_ui_game_screen]]
---

# Held speeds are shown held

## INTENT
The player sees why they cannot go faster, and what to do about it.

## THE RULE / LOGIC
While a firing, unacknowledged alert holds the speed at x1, the faster speeds and run until are shown as held, naming the alerts that hold them, and cannot be chosen until those alerts are acknowledged or their rules deleted. What holds the speed is read from the state, not worked out by the UI.

## TECHNICAL INTERFACE
The player view's speed and what holds it.

## EXPECTATION
With an alert firing and unacknowledged, no speed above x1 and no run until can be chosen, and the holding alert is named; once it is acknowledged or its rule deleted, they can be chosen again.
