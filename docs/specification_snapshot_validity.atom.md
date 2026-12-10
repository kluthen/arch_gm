---
id: specification_snapshot_validity
status: STABLE
type: SPECIFICATION
priority: 2
tags: [v0.1, architecture, session, snapshots]
layer: ARCHITECTURE
version: 0.1
human_name: session: snapshot capture, validity and restore
parents:
  - [[req_save_and_replay]]
  - [[rule_snapshot_is_a_load_cache]]
dependents: []
---

# session: snapshot capture, validity and restore

## INTENT
A save loads from the snapshot beside it in well under a second, and the result is always the session a full replay would have given, or the snapshot is not used.

## THE RULE / LOGIC
- Capture, in internal/session/snapshot.go: Session.Snapshot() (*save.Snapshot, error), only when the tick the game is at is its last checkpoint's tick (refused otherwise): the running engine's version, the save's scenario hash, that tick, the number and ActionsHash of the actions stamped before it, and the payload.
- The payload, in this order, each section an int64 byte length then its bytes: the simulation state in its canonical encoding (Game.Encode, specification_state_encoding), whose hash is the checkpoint; the simulation's outputs the views read and the encoding leaves out, the last tick's flow output and the last minute's Apdex and error rate (Game.EncodeOutputs), so the omniscient view of a restored game equals a replayed one's before its next tick; the session's own part: the notices journal, the alert log and the minute histories. The action log and the checkpoints are not in it: they are the save's.
- The decoder, in internal/sim/decode.go: sim.Restore(s *scenario.Scenario, set *registry.Set, state, outputs []byte) (*Game, error) builds the game as New does but without tick 0's start-time work, with no event left out, then sets its state from the encoding and its outputs from theirs: the headers and versions checked, every section read with the counts the scenario fixes, nothing left over, and the state re-encoding to the same bytes. A state at tick 0 restores as New's game itself, that start-time work included, refused unless that game's state and outputs encode to the same bytes. Its notices outbox is empty, and its Checkpoints() lists only those recorded after it.
- Validity, checked by Load when LoadOptions.Snapshot is given: the snapshot's engine is the running engine and the save's; its scenario hash is the save's; its tick is one of the save's checkpoint ticks; its action count and ActionsHash match the save's actions stamped before that tick; the payload decodes; and the restored state hashes to the save's checkpoint at that tick. Then the session is the restored one, its checkpoints the save's up to that tick, and the one replay (specification_session_replay) runs the rest of the save with verification.
- Any mismatch or decoding failure makes the snapshot ignored: the save is replayed in full, as with no snapshot. A snapshot is never an error for the caller. Session.FromSnapshot() reports whether the load used it.
- Who writes the snapshot, and when, is the live driver's and the author commands'.

## TECHNICAL INTERFACE
internal/session/snapshot.go: Session.Snapshot, the payload's encoding and decoding, the validity check; internal/session/session.go: LoadOptions.Snapshot, Session.FromSnapshot; internal/sim/decode.go: sim.Restore, Game.EncodeOutputs.

## EXPECTATION
- A session loaded from a snapshot equals the same session replayed in full: state in both views, journals, histories, and the next days of play.
- A snapshot that mismatches its save in any recorded field, or is corrupted, is ignored and the save replays in full.
- Loading from a snapshot takes at most 1 s on the reference machine at day 60 and at day 366 of a synthetic game.
