# Saves, replay and golden replays

Status: draft v9 (2026-12-09, v0.3, §5, spec D201); v8 (2026-12-08, the whole-game set's layout, `make golden`
and `make whole-game`: D142); v7 (an author command's snapshot: D130); v6
(the save's `engine`, the replay's output,
a re-record that ends earlier, the snapshot's integrity: D123–D126;
`make golden` and `--rerecord`: D119;
the snapshot's outputs: D120; snapshots: D61; input limits: D64; one
platform: D74). Feeds the
master spec §15; the master spec is authoritative.

A game is its scenario plus the player's actions. The save records both,
and replaying it reproduces the game exactly (D27). A live game's actions
land on ticks that depend on real time; the save records those ticks, so
a game played live replays exactly like one stepped by an author.

## 1. The save document

```json
{
  "format": "archgm/save",
  "version": 1,
  "engine": "0.1.0",
  "scenario": {"id": "first-server", "sha256": "…", "document": { … canonical scenario JSON … }},
  "tick": 1814400,
  "status": "in_progress",
  "actions": [
    {"tick": 0, "kind": "alert_set", "params": {"rule": "app-down", "condition": "app.cpu=nodata"}},
    {"tick": 1336020, "kind": "restart", "target": "app", "params": {}},
    {"tick": 1336025, "kind": "alert_ack", "params": {"rule": "app-down"}}
  ],
  "checkpoints": [
    {"tick": 86400, "state": "sha256:…"},
    {"tick": 172800, "state": "sha256:…"}
  ]
}
```

- **Self-contained:** the scenario is embedded in its canonical form, so
  a save plays anywhere, even if the scenario file changes later; the hash
  identifies the version played. Because it embeds the events, **a save
  is an author's document**: the server hands one out only to an author
  ([api.md](api.md) §6).
- **`actions`** holds the accepted player actions only, in order, each
  stamped with the tick it applied at, alert actions included. Rejected
  actions changed nothing and are not recorded. The speed is not recorded:
  it is not game state.
- **`engine`** is the version of the engine that wrote the save. Loading
  verifies every checkpoint under the running engine, so a save resumed
  and written again by another version carries that version, and its
  snapshot can be used (§4; D123).
- **`tick`** is how far the game has been played; `status` is
  `in_progress` or `ended`.
- **`checkpoints`**: the state hash at the end of every game day
  ([engine.md](engine.md) §6), up to `tick`.
- JSON, pretty-printed with a stable key order, so a save diffs cleanly
  in git. A save is read like a scenario given as JSON: at most 16 MiB,
  unknown fields refused, nothing after the document ([api.md](api.md)
  §6; D64).

### Who writes the save, and when — D41

- **In a live game, the server** writes it, atomically, after every
  accepted player action, on leave, at every daily checkpoint and when
  the game ends ([api.md](api.md) §2). No client writes a live game's
  save, and the CLI's player commands write no file at all.
- **On the author path, each `archgm author` command** writes the save
  file it was given, atomically (write then rename), after it acted.
- Resuming a game is loading its save: the server does it at start for
  every unfinished save in its data directory.

## 2. Replay

`archgm replay <save>` loads the embedded scenario, runs it, applies each
action at its stamped tick, and stops at `tick`.

- **`--verify`** compares every checkpoint and fails at the first
  difference, naming the day: "state differs from the recording at the end
  of 2027-01-21 (tick 1555200)".
- Loading a save (the server, the author commands) always verifies: by
  replaying it in full, or from a valid snapshot beside it, whose state
  is checked against the save's checkpoint for that day before the rest
  is replayed (§4). `archgm replay` itself always replays in full.
- **Its output** is the game's result in the view asked (none while the
  game runs); `--events` prints the events in its place. With `--json`,
  the output is that one document: the result (`null` while the game
  runs) or the list of events. `--stream` writes its file and leaves
  this output as it is (D124).
- **`--events`** (authors only) lists each scenario event with its tick
  and whether it fired with or without effect: the playtest launcher uses
  it to flag an event a player dodged ([agents.md](agents.md) §3).
- **`--rerecord`** (authors only) replays the actions under the current
  engine, rewrites the checkpoints and the engine version, and prints the
  new result. It is how a reference solution follows a model change
  (§3). Given with `--verify`, it is a usage error (exit status 2)
  (D119).
- **Across engine versions** determinism is promised for one engine
  version on the supported platform ([engine.md](engine.md) §5), not across versions: a balance
  change legitimately changes a game. A save recorded by another engine
  version replays, and if a checkpoint differs the error says so
  ("recorded with archgm 0.1.0, replayed with 0.2.0"). Golden replays are
  regenerated deliberately when the model changes, and the diff is
  reviewed.

## 3. Golden replays and reference solutions

`testdata/golden/<name>/` holds:

- `game.save.json`: a save with its checkpoints, or a scenario plus a
  hand-written action log, from which the test builds the save;
- `result.json`: the expected end-of-game result, omniscient view;
- `stream.ndjson`: the expected headless stream at a 1-hour cadence,
  omniscient view.

The golden test replays each save on the machine running the tests and
requires identical checkpoints, result and stream.
`make golden` rewrites the files of both sets (`go test -tags wholegame
./internal/save/ -run '^(TestGolden|TestWholeGame)$' -update-golden`:
the flag is the golden test's own, so `go test ./...` with it would
fail in every other package) (D119, D142); a change to them in a commit
is a model change and says so in the commit message. `make whole-game`
only checks them (D142).

**Two sets** (D52), following the test tiers of [quality.md](quality.md) §1:

- **the short set**, run on every push: synthetic
  saves of a few game days that drive the flow model into saturation,
  into OOM, and into a bankruptcy; a resize; an alert that fires,
  resolves, is acknowledged and is deleted; a live game whose actions
  landed on arbitrary ticks;
- **the whole-game set**, run by the whole-game checks, in
  `testdata/wholegame/` behind the `wholegame` build tag: the simplest
  scenario played idle (`<scenario-id>/`, a scenario and an empty action
  log) and played well (its reference solution, `<scenario-id>-solution/`),
  each with the short set's files (D142).

**Reference solutions follow model changes.** A reference solution's
actions were chosen against one engine; after a model change the same
actions at the same ticks may no longer win. When the model changes, the
reference solutions are re-recorded (`archgm replay --rerecord`), and
each must still win; one that no longer wins sends its scenario back to
a playtest. A win ends only at the scenario's `end`, so a re-record
whose game now ends earlier fails, and the golden harness reports it
as a reference solution that no longer wins, with the tick and reason of
the new end; `archgm replay --rerecord` alone reports the session's
error with the new end's result (D142). The idle entry of the whole-game set is a scenario with an
empty action log, rebuilt from it when the golden files are rewritten,
wherever its game now ends (D125).

## 4. Snapshots: a cache for loading — D61

A verified replay costs the whole game's ticks: at the tick budget
([quality.md](quality.md) §4), about 10 s for a 60-day game and about a
minute for a year-long one. A server start and every author command load
a save, so v0.1 keeps a **snapshot** beside each save and loads from it.

- **What it holds:** the session's whole state at one of the save's
  daily checkpoints, normally its last: the simulation state, in the
  canonical encoding whose hash is that checkpoint ([engine.md](engine.md)
  §6), the ledger's journal included; the simulation's outputs the
  views read and the encoding leaves out (the last tick's flow output,
  the last minute's Apdex and error rate), so a restored game's
  omniscient view equals a replayed one's before its next tick (D120);
  and what the session keeps beside it for the views (the notices
  journal, the alert log and the 14-day minute histories). It also
  records the engine version,
  the scenario's hash, the checkpoint's tick, and the number and hash of
  the actions stamped before that tick.
- **Integrity:** a checksum over the whole file; the decoded simulation
  state must also hash to the save's checkpoint. A snapshot over 64 MiB
  is not read (a year-long game's is about 3.3 MB; D126).
- **Where:** beside its save, same name plus `.snap`
  (`<data>/games/<game-id>.save.json.snap`, `game.json.snap`). A binary
  file, git-ignored, never handed to a player, and never the authority:
  deleting it only costs time.
- **Written** whenever its save is written at a daily checkpoint: by the
  server ([api.md](api.md) §2), and by an author command that passed one,
  of the last checkpoint it passed, captured while the session is at
  that checkpoint's tick (nothing steps back to it; D130).
- **Used** only when every recorded field matches the save and the
  running engine, and the decoded simulation state hashes to the save's
  checkpoint at that tick. Then the session replays only the ticks after
  it (less than one game day when the snapshot is the last checkpoint's),
  verifying every later checkpoint. Otherwise the snapshot is ignored and
  the save is replayed in full. A save from another engine version is
  always replayed in full.
- **Checked by tests:** a session loaded from a snapshot equals the same
  session loaded by a full replay (state, views, journals, histories,
  and the game that follows), and a snapshot that does not match its
  save, or is corrupted, is ignored, never used.

## 5. v0.3: saves and golden replays (D201)

- The save format stays version 1: the new action kinds are entries of
  the action log as any other.
- **v0.1's and v0.2's golden replays and whole-game saves replay to the
  same checkpoints**, unchanged: the state encoding writes v0.3's state
  only for a scenario that has it (a section absent from a v0.1-shaped
  scenario is not encoded), and the flow reduces bit for bit
  (flow-model §6). If a chunk finds this impossible, it stops and asks:
  regenerating them is a ruling, not a chunk's choice.
- **New golden cases** for v0.3: several segments and journeys, a
  contract renewal both ways, an offer accepted and one lapsed, a push,
  a background event, anniversary billing and invoices with a
  bankruptcy between two 1sts.

## 6. Until v1.0, saves owe nothing to the past (D302, D295)

Owner's ruling, 2026-12-10: "saved games can be lost for now (up until
v1.0)". Until v1.0, no version owes compatibility to earlier saves:
players' saved games, committed whole-game and playtest saves,
reference solutions and the golden replays' recordings may be
re-recorded, replaced or dropped when a change needs it, each time
with a logged reason; §5's "regenerating is a ruling" no longer holds.
What is kept is kept on its merits: the save format stays 1 while
nothing calls for another; state sections encoded only when present
keep a game without a feature free of its bytes, and golden replays
that still pass are a cheap proof a change did not touch them. From
v1.0, save compatibility is decided anew. The contract says so from
0.2.0 (D306): a save replays under the version that recorded it.
