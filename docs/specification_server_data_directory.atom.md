---
id: specification_server_data_directory
status: DRAFT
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
- The data directory is --data, by default .archgm/ (git-ignored); /data in the game image. Its games live in <data>/games/.
- A game's files, named by its id <scenario-id>-<n>, n counting from 1 in the data directory: <game-id>.save.json, the save (archgm/save version 1), written atomically (write then rename); <game-id>.save.json.snap, its snapshot, written atomically whenever the save is written at a daily checkpoint, never the authority (deleting it only costs time); <game-id>.live.ndjson, the live log.
- Every unfinished save (status in_progress) in the directory is a game the server reloads at start.
- The live log is appended, one JSON object per line, for every join, leave and speed change (the player's change, the drop to x1, a run-until bound): what happened, the game tick, the real time in RFC 3339 UTC, and for a speed change the status, the target speed and the reason; a leave on shutdown has the reason shutdown. It is not game state and never part of the save.

## TECHNICAL INTERFACE
<data>/games/<game-id>.save.json, <game-id>.save.json.snap, <game-id>.live.ndjson; internal/live/store.go, internal/live/livelog.go; archgm serve --data.

## EXPECTATION
- The save and the snapshot are written at each moment the server writes saves, atomically, and a restarted server reloads every unfinished save, stopped.
- A deleted or corrupted snapshot only costs a full replay.
- Every join, leave and speed change of a game has its line in the live log, with its tick and real time.
