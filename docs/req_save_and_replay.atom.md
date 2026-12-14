---
id: req_save_and_replay
status: STABLE
type: REQUIREMENT
layer: BUSINESS
version: 0.4
priority: 1
human_name: Saves and replay
tags: [v0.1, saves, replay]
parents:
  - [[req_deterministic_simulation]]
dependents:
  - [[entity_save_document]]
  - [[module_save]]
  - [[rule_replay_events_and_rerecord]]
  - [[rule_replay_verifies_checkpoints]]
  - [[rule_save_document_contents]]
  - [[rule_save_input_bounded]]
  - [[rule_saves_resume_with_backups_in_flight]]
  - [[rule_snapshot_is_a_load_cache]]
  - [[specification_session_replay]]
  - [[specification_snapshot_validity]]
---

# Saves and replay

## INTENT
A game is its scenario plus the player's actions: the save records both, and replaying it reproduces the game exactly, whether it was played live or stepped.

## THE RULE / LOGIC
- A save is a self-contained document: the scenario embedded in its canonical form with its hash, the accepted player actions stamped with their ticks, how far the game has been played, and the daily checkpoints.
- Replay loads the embedded scenario, applies each action at its stamped tick, and stops at the save's tick.
- Loading a save always verifies it, by a full replay or from a snapshot checked against the save's checkpoint.
- A save replays identically under the engine version that recorded it. Until v1.0 no later engine owes it compatibility: a save replayed by another version reports a differing checkpoint naming both versions.

## TECHNICAL INTERFACE
The save document (format archgm/save, version 1); archgm replay; the session's load and save operations.

## EXPECTATION
A save replayed with verification matches every checkpoint; one tampered with names the first diverging day.
