---
id: rule_replay_verifies_checkpoints
status: STABLE
layer: BUSINESS
version: 0.4
tags: [v0.1, saves, replay, determinism]
parents:
  - [[req_save_and_replay]]
dependents:
  - [[api_replay_command]]
  - [[specification_session_replay]]
type: RULE
priority: 2
human_name: Replay verifies checkpoints and names the first diverging day
---

# Replay verifies checkpoints and names the first diverging day

## INTENT
Any divergence between a recording and the engine is found and dated.

## THE RULE / LOGIC
archgm replay --verify compares every checkpoint and fails at the first difference, naming the day ("state differs from the recording at the end of 2027-01-21 (tick 1555200)"). Loading a save (the server, the author commands) always verifies, by a full replay or from a valid snapshot; archgm replay itself always replays in full. Determinism is promised within one engine version, and until v1.0 no later engine owes a save compatibility: a save replayed by another version reports a differing checkpoint naming both versions ("recorded with archgm 0.1.0, replayed with 0.2.0").

## TECHNICAL INTERFACE
archgm replay <save> --verify.

## EXPECTATION
A save altered by hand fails verification naming the first diverging day.
