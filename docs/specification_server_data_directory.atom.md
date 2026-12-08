---
id: specification_server_data_directory
status: REVIEW
priority: 2
tags: [v0.1, architecture, live, save]
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.1
human_name: The server data directory and the live log
parents:
  - [[rule_live_log_beside_save]]
  - [[rule_new_game_waits_for_its_player]]
  - [[rule_server_reloads_unfinished_games]]
  - [[rule_server_writes_saves]]
dependents: []
---

# The server data directory and the live log

## INTENT
A server's games survive a leave, a restart and a crash in files laid out one way, so the server reloads them, the snapshot speeds the reload, and the playtest launcher reads what happened in real time.

## THE RULE / LOGIC
- The data directory is --data, by default .archgm/ (git-ignored); /data in the game image. Its games live in <data>/games/, made at start when missing.
- A game's files, named by its id <scenario-id>-<n>, n counting from 1 per scenario, the next after the highest any save in the directory names: <game-id>.save.json, the save (archgm/save version 1), written atomically (write then rename), first when the game is created; <game-id>.save.json.snap, its snapshot, written atomically after the save whenever the save is written at a daily checkpoint, never the authority (deleting it only costs time); <game-id>.live.ndjson, the live log.
- Every unfinished save (status in_progress) in the directory is a game the server reloads at start; a save that cannot be read or loaded is logged and skipped, its file left as it is.
- The live log is appended, one JSON object per line, for every join, leave and speed change, with its keys in this order: event, join, leave or speed; tick, the game's tick then; real_time, the driver's clock then in RFC 3339 UTC to the millisecond (2027-01-20T12:00:00.000Z); status, the game's status after it, running after a join or a speed change, stopped after a leave; target, the target speed after it, 1, 10, 100, 1000, 10000 or max, 1 after a leave; reason, join for a join, leave or shutdown for a leave, and for a speed change player (the player's change), alert (the drop to x1) or until_reached (a run-until bound, back to x1). The game's end is not logged: the save records it. A line that cannot be appended is logged, never a failure. The live log is not game state and never part of the save.

## TECHNICAL INTERFACE
<data>/games/<game-id>.save.json, <game-id>.save.json.snap, <game-id>.live.ndjson; internal/live/store.go (GamesDir, SavePath, LogPath), internal/live/livelog.go (LogLine, LogJoin, LogLeave, LogSpeed, LogTimeLayout); archgm serve --data.

## EXPECTATION
- The save and the snapshot are written at each moment the server writes saves, atomically, and a restarted server reloads every unfinished save, stopped, skipping one it cannot read.
- A deleted or corrupted snapshot only costs a full replay.
- Every join, leave and speed change of a game has its line in the live log, with its event, tick, real time, status, target and reason.
