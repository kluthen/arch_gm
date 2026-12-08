---
id: rule_reference_solutions_follow_model_changes
status: DRAFT
priority: 2
parents:
  - [[req_playtest]]
type: RULE
layer: BUSINESS
version: 0.1
human_name: Reference solutions follow model changes
tags: [v0.1, playtest, replay]
dependents: []
---

# Reference solutions follow model changes

## INTENT
A reference solution stays a proof that its scenario can be won by the current engine.

## THE RULE / LOGIC
When the model changes, every reference solution is re-recorded (replay --rerecord) and must still win; one that no longer wins sends its scenario back to a playtest.

## TECHNICAL INTERFACE
archgm replay --rerecord; the whole-game checks.

## EXPECTATION
After a model change, each re-recorded reference solution replays with verification and wins, or its scenario is marked for a new playtest.
