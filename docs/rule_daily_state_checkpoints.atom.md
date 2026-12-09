---
id: rule_daily_state_checkpoints
status: STABLE
layer: BUSINESS
priority: 2
human_name: Daily state checkpoints
parents:
  - [[req_deterministic_simulation]]
dependents:
  - [[specification_session_replay]]
  - [[specification_state_encoding]]
type: RULE
version: 0.1
tags: [v0.1, determinism, saves]
---

# Daily state checkpoints

## INTENT
A divergence between two plays of the same game is found, and dated, to the day.

## THE RULE / LOGIC
The whole game state has one canonical encoding; its SHA-256 is the state hash. The state includes the player's alert rules and their alerts; it does not include the speed. At the end of every UTC day the engine records a checkpoint (tick, state hash). Saves carry the checkpoints, and replay compares them to name the first day that differs.

## TECHNICAL INTERFACE
The save's checkpoints list: {tick, state: "sha256:..."} per game day.

## EXPECTATION
A tampered save replayed with verification names the first diverging day; two identical plays have identical checkpoints.
