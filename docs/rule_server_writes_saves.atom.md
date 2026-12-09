---
id: rule_server_writes_saves
status: STABLE
tags: [v0.1, live-play, saves]
version: 0.1
human_name: The server writes each game's save
parents:
  - [[req_live_play]]
dependents:
  - [[module_live_driver]]
  - [[specification_server_data_directory]]
type: RULE
layer: BUSINESS
priority: 2
---

# The server writes each game's save

## INTENT
A live game is never lost by more than a game day, and no client has to manage files.

## THE RULE / LOGIC
The server writes a game's save atomically (write, then rename) after every accepted player action (alert actions included), on leave, at every daily checkpoint (with that day's snapshot beside it), when the game ends, and on a normal shutdown: on an interrupt or terminate signal it leaves every running game, writes its save, and records the leave with the reason shutdown. If the server process dies without a normal shutdown, the game resumes from its last save, at most one game day earlier than where it was. No client writes a live game's save.

## TECHNICAL INTERFACE
<data>/games/<game-id>.save.json under the server's data directory.

## EXPECTATION
The save on disk is current after an action, a leave, a checkpoint, the end and a normal shutdown.
