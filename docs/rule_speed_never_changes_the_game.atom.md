---
id: rule_speed_never_changes_the_game
status: STABLE
type: RULE
priority: 2
layer: BUSINESS
version: 0.1
human_name: Speed never changes the game
tags: [v0.1, determinism, speed]
parents:
  - [[req_deterministic_simulation]]
dependents: []
---

# Speed never changes the game

## INTENT
How fast a game is played changes only how long it takes, never what happens in it.

## THE RULE / LOGIC
Speed is not game state: it is not in the save, not in the state hash, and a given action log produces the same game at any speed, whether played live or stepped. Headless runs (the author path, the validator, replay, the benchmark) run at full speed without pacing.

## TECHNICAL INTERFACE
The save has no speed field; the state hash excludes the speed.

## EXPECTATION
The same action log gives the same checkpoints and result at x1, at x10,000 and stepped on the author path.
