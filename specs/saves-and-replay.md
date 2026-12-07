# Saves, replay and golden replays

Status: draft v1

A game is its scenario plus the player's actions. The save records both,
and replaying it reproduces the game exactly (D27).

## 1. The save document

```json
{
  "format": "archgm/save",
  "version": 1,
  "engine": "0.1.0",
  "scenario": {"id": "first-server", "sha256": "…", "document": { … canonical scenario JSON … }},
  "tick": 1814400,
  "status": "running",
  "actions": [
    {"tick": 1336020, "kind": "restart", "target": "app", "params": {}}
  ],
  "checkpoints": [
    {"tick": 86400, "state": "sha256:…"},
    {"tick": 172800, "state": "sha256:…"}
  ]
}
```

- **Self-contained:** the scenario is embedded in its canonical form, so
  a save plays anywhere, even if the scenario file changes later; the hash
  identifies the version played.
- **`actions`** holds the accepted player actions only, in order, each
  stamped with the tick it applied at. Rejected actions changed nothing
  and are not recorded.
- **`tick`** is how far the game has been played; `status` is `running`
  or `ended`.
- **`checkpoints`**: the state hash at the end of every game day
  ([engine.md](engine.md) §6), up to `tick`.
- JSON, pretty-printed with a stable key order, so a save diffs cleanly
  in git.

## 2. Replay

`archgm replay <save>` loads the embedded scenario, runs it, applies each
action at its stamped tick, and stops at `tick`.

- **`--verify`** compares every checkpoint and fails at the first
  difference, naming the day: "state differs from the recording at the end
  of 2027-01-21 (tick 1555200)".
- Loading a save (CLI `game` commands, `serve`) always verifies.
- **Across engine versions** determinism is promised for one engine
  version on every supported architecture, not across versions: a balance
  change legitimately changes a game. A save recorded by another engine
  version replays, and if a checkpoint differs the error says so
  ("recorded with archgm 0.1.0, replayed with 0.2.0"). Golden replays are
  regenerated deliberately when the model changes, and the diff is
  reviewed.

## 3. Golden replays

`testdata/golden/<name>/` holds:

- `game.save.json`: a save with its checkpoints;
- `result.json`: the expected end-of-game result, omniscient view;
- `stream.ndjson`: the expected headless stream at a 1-hour cadence,
  omniscient view.

The golden test replays each save on the machine running the tests and
requires identical checkpoints, result and stream. CI runs it on amd64
and arm64 ([quality.md](quality.md)). `go test ./... -update-golden`
rewrites the files; a change to them in a commit is a model change and
says so in the commit message.

v0.1's golden set: the simplest scenario played idle, played well (the
playtest's reference solution), and a resize scenario; plus synthetic
saves that drive the flow model into saturation, into OOM, and into a
bankruptcy.
