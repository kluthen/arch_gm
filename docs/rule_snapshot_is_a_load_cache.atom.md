---
id: rule_snapshot_is_a_load_cache
status: REVIEW
version: 0.1
parents:
  - [[req_save_and_replay]]
dependents:
  - [[entity_snapshot_file]]
  - [[specification_snapshot_validity]]
type: RULE
layer: BUSINESS
priority: 2
human_name: A snapshot is a cache, never the authority
tags: [v0.1, saves, snapshots]
---

# A snapshot is a cache, never the authority

## INTENT
A game loads fast at any point of a long game, without ever trusting anything but the save.

## THE RULE / LOGIC
A snapshot holds the whole session state at one of the save's daily checkpoints, normally its last: the simulation state in the canonical encoding whose hash is that checkpoint, plus what the session keeps for the views (the journals and the 14-day histories), the engine version, the scenario's hash, the checkpoint's tick, and the number and hash of the actions stamped before that tick. It lies beside its save (same name plus .snap), is not versioned, is never handed to a player, and is written whenever its save is written at a daily checkpoint. It is used only when every recorded field matches the save and the running engine and the decoded state hashes to the save's checkpoint; then only the ticks after it are replayed, every later checkpoint verified. Otherwise it is ignored and the save is replayed in full; a save from another engine version is always replayed in full. Deleting a snapshot only costs time.

## TECHNICAL INTERFACE
<save>.snap beside each save.

## EXPECTATION
A session loaded from a snapshot equals the same session loaded by a full replay (state, views, journals, histories, and the game that follows); a mismatched or corrupted snapshot is ignored, never used; loading from a snapshot takes at most 1 s on the reference machine for a game of up to 366 days.
