---
id: rule_tick_is_one_game_second
status: STABLE
type: RULE
version: 0.1
priority: 2
human_name: One tick is one game second
tags: [v0.1, determinism, clock]
dependents:
  - [[specification_sim_clock]]
layer: BUSINESS
parents:
  - [[req_deterministic_simulation]]
---

# One tick is one game second

## INTENT
Game time has one fixed step, so a game is the same whatever the speed it is played at.

## THE RULE / LOGIC
One tick is one game second, and it is the engine's only step. The clock is an integer tick count since the scenario's start instant: "the game is at tick n" means ticks 0 to n−1 have been processed and the game time is start + n seconds; tick t covers the game interval [start + t, start + t + 1). The step never changes with the speed.

## TECHNICAL INTERFACE
Every API document that describes a game carries its tick; instants and ticks convert exactly.

## EXPECTATION
A game played at any speed, or stepped, processes the same ticks in the same order.
