---
id: rule_playtest_summary_from_saves
status: REVIEW
layer: BUSINESS
version: 0.1
human_name: The playtest summary is computed from the saves
tags: [v0.1, playtest]
type: RULE
priority: 2
parents:
  - [[req_playtest]]
dependents:
  - [[entity_playtest_summary]]
---

# The playtest summary is computed from the saves

## INTENT
A playtest's outcome rests on what the games recorded, not on the agent's word.

## THE RULE / LOGIC
summary.json is computed from the saves and live logs: per game, the outcome and result, the events that fired with or without effect (the same replay as replay --verify --events), whether the player left mid-game, whether the time limit cut it, and the real time and speeds played. The summary is a tested function of the saves and live logs.

## TECHNICAL INTERFACE
scenarios/<id>/playtest/summary.json.

## EXPECTATION
On hand-written saves and live logs, the summary reports each game's outcome, events, mid-game leave and time-limit cut correctly.
