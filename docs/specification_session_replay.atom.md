---
id: specification_session_replay
status: STABLE
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.1
parents:
  - [[req_save_and_replay]]
  - [[rule_daily_state_checkpoints]]
  - [[rule_replay_events_and_rerecord]]
  - [[rule_replay_verifies_checkpoints]]
priority: 2
human_name: session: the one replay
tags: [v0.1, architecture, session, replay]
dependents: []
---

# session: the one replay

## INTENT
A save is turned back into the game it records one way only, so a load, a verified replay, a re-recording and a recorded stream can never disagree about what the save means, and a divergence is found and dated to the day.

## THE RULE / LOGIC
- There is one replay, in internal/session/replay.go. It runs a save's actions on a session from the tick that session is at, a new game at tick 0 or a session restored from a snapshot (specification_snapshot_validity), to the save's tick. Load, archgm replay, the golden tests and the headless stream all go through it; none of them steps a save another way.
- Replay(set *registry.Set, doc *save.Document, opt ReplayOptions) (*Session, error) first checks the save document's shape (doc.Check), then builds the game from the save's embedded scenario (read as JSON with scenario.Load, refused when it does not hash to the save's sha256) and replays the save in full. Load calls the same replay with verification on, from a new game or from a restored session. ReplayOptions: Verify, compare the checkpoints; Observer, func(*Session), called after every tick replayed, for the headless stream (when it is set, the replay steps one tick at a time; without it, in strides); Rerecord, re-record instead of comparing. Verify and Rerecord together are refused with an error before anything is replayed.
- The actions, in the save's order, those stamped before the tick the session started at skipped (a restored session already holds them in its state and its action log): the replay steps the session to the action's tick, then submits the action through the session's own submission checks (Act, AlertSet, AlertDelete, AlertAck, its kind naming which), so a save cannot queue what a player could not have. An action the checks refuse, one stamped before the tick the session is at, or one stamped after the save's tick, stops the replay with an *ActionError naming the action's index, its tick and the refusal. Actions stamped with the save's tick itself are submitted once the session is there: they are queued for tick n, the save's tick, which the save has not run, as when it was written.
- Then it steps to the save's tick. The game ending before the save's tick stops the replay with an *EndedError holding the tick the replayed game ended at, the save's tick and the replayed game's result (its outcome and reason), so that a re-recorded reference solution whose game now ends earlier is reported as no longer winning, with its new end. The save's status (in_progress or ended) differing from the game's at that tick stops the replay with an error.
- Verification: every checkpoint the session records is compared with the save's checkpoint at the same place in the list, and at the end the two lists must have the same length. The first checkpoint that differs, or that the save has and the replay does not, stops the replay with a *DivergenceError holding the checkpoint's tick, the UTC day that ended there, the engine that recorded the save and the running engine. Its message: state differs from the recording at the end of <day> (tick <tick>); when the two engines differ it adds (recorded with archgm <recorded>, replayed with <running>).
- Re-recording (Rerecord): the checkpoints are not compared, and the end checks are kept (a game that now ends before the save's tick is an EndedError); the session's checkpoints are the ones this engine records, and its Save() carries them with the running engine's version.
- Events() []sim.EventStatus, in replay.go, gives each scenario event with its drawn tick and outcome, read from the simulation: what archgm replay --events prints.
- The replay never reads the wall clock and never writes a file.

## TECHNICAL INTERFACE
internal/session/replay.go: Replay, ReplayOptions (Verify, Observer, Rerecord), ActionError, DivergenceError, EndedError (Tick, SaveTick, Result), Session.Events. Called by session.Load, internal/cli/replay.go, the golden harness (internal/save/golden_test.go, internal/save/rerecord_test.go) and the headless stream.

## EXPECTATION
- A save replayed with verification matches every checkpoint and ends at the save's tick with the save's status.
- A save tampered with fails verification with a DivergenceError naming the first diverging day; one recorded by another engine version names both versions.
- A save holding an action the submission checks refuse (an unavailable action, a second action on a box in one tick, a 33rd rule) fails to replay with an ActionError, never a panic.
- Replay with an Observer calls it once per tick replayed, and gives the same session as without one.
- Rerecord gives a session whose save carries this engine's checkpoints and version; asked with Verify, the replay is refused.
- A won save whose embedded scenario now makes the game end earlier fails Rerecord with an EndedError carrying the replayed game's tick, outcome and reason.
