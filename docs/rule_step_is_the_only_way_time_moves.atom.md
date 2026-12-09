---
id: rule_step_is_the_only_way_time_moves
status: STABLE
version: 0.1
human_name: Stepping is the only way game time moves
tags: [v0.1, api, session, determinism]
dependents:
  - [[api_session]]
  - [[module_alert_engine]]
type: RULE
layer: BUSINESS
priority: 2
parents:
  - [[req_engine_api]]
---

# Stepping is the only way game time moves

## INTENT
Game time has one door, so live play and authoring move it the same way.

## THE RULE / LOGIC
step(ticks, stop_on_alert) is the only operation that moves a game's clock. It runs up to that many ticks and stops early, after the tick, when the game ends, or when an alert fires if stop_on_alert is set; it returns why it stopped. The live driver calls it in batches paced by the wall clock (always stopping on alerts); the author path calls it at full speed. The session itself never reads the wall clock.

## TECHNICAL INTERFACE
Session operation step; no client calls it directly except through the live driver or the author commands.

## EXPECTATION
The same action log stepped by the live driver and by the author path gives the same game.
