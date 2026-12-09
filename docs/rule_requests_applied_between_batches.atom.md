---
id: rule_requests_applied_between_batches
status: REVIEW
type: RULE
layer: BUSINESS
version: 0.1
priority: 2
human_name: Requests are applied between batches
dependents:
  - [[module_live_driver]]
tags: [v0.1, live-play, actions]
parents:
  - [[req_live_play]]
---

# Requests are applied between batches

## INTENT
Every client sees a consistent game, and every action lands on a definite tick.

## THE RULE / LOGIC
A player request is applied between two batches of ticks, at the tick the game is then at: an action, or an alert action, is checked and accepted for that tick, stamped with it, and applied in that tick's queue phase at the start of the next batch. Which tick an action lands on depends on real time; the save records it, so the game replays exactly. Reads (state, history, journals) are served between batches too, so a client always sees the state between two ticks. A batch stops early after the tick at which an alert fires, the game ends, or a run-until bound is reached.

## TECHNICAL INTERFACE
The live game routes and player commands.

## EXPECTATION
A live game whose actions landed on arbitrary ticks replays identically from its save.
