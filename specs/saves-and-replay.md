# Saves, replay and golden replays

Status: draft v2 (2026-12-08, saves written by the server). Feeds the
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
- **`tick`** is how far the game has been played; `status` is
  `in_progress` or `ended`.
- **`checkpoints`**: the state hash at the end of every game day
  ([engine.md](engine.md) §6), up to `tick`.
- JSON, pretty-printed with a stable key order, so a save diffs cleanly
  in git.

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
- Loading a save (the server, the author commands) always verifies.
- **`--events`** (authors only) lists each scenario event with its tick
  and whether it fired with or without effect: the playtest launcher uses
  it to flag an event a player dodged ([agents.md](agents.md) §3).
- **`--rerecord`** (authors only) replays the actions under the current
  engine, rewrites the checkpoints and the engine version, and prints the
  new result. It is how a reference solution follows a model change
  (§3).
- **Across engine versions** determinism is promised for one engine
  version on every supported architecture, not across versions: a balance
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
`go test ./... -update-golden` rewrites the files; a change to them in
a commit is a model change and says so in the commit message.

**Two sets** (D52), following the test tiers of [quality.md](quality.md) §1:

- **the short set**, run on every push on amd64 and arm64: synthetic
  saves of a few game days that drive the flow model into saturation,
  into OOM, and into a bankruptcy; a resize; an alert that fires,
  resolves, is acknowledged and is deleted; a live game whose actions
  landed on arbitrary ticks;
- **the whole-game set**, run by the whole-game checks: the simplest
  scenario played idle and played well (its reference solution).

**Reference solutions follow model changes.** A reference solution's
actions were chosen against one engine; after a model change the same
actions at the same ticks may no longer win. When the model changes, the
reference solutions are re-recorded (`archgm replay --rerecord`), and
each must still win; one that no longer wins sends its scenario back to
a playtest.
