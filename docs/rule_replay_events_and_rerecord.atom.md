---
id: rule_replay_events_and_rerecord
status: STABLE
human_name: Replay's author options: events and re-recording
tags: [v0.1, saves, replay, author]
dependents:
  - [[api_replay_command]]
  - [[specification_session_replay]]
type: RULE
version: 0.1
parents:
  - [[req_save_and_replay]]
layer: BUSINESS
priority: 2
---

# Replay's author options: events and re-recording

## INTENT
Authors can see what each event did in a game, and carry a recorded game across a model change.

## THE RULE / LOGIC
--events (authors only) lists each scenario event with its tick and whether it fired with or without effect. --rerecord (authors only) replays the actions under the current engine, rewrites the checkpoints and the engine version, and prints the new result.

## TECHNICAL INTERFACE
archgm replay <save> --events; archgm replay <save> --rerecord.

## EXPECTATION
--events reports a crash on a box that was not up as fired without effect; --rerecord writes checkpoints that the current engine then verifies.
