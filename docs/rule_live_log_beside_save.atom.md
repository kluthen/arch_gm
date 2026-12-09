---
id: rule_live_log_beside_save
status: STABLE
type: RULE
layer: BUSINESS
version: 0.1
priority: 2
human_name: A live log beside each save
parents:
  - [[req_live_play]]
dependents:
  - [[specification_server_data_directory]]
tags: [v0.1, live-play, playtest]
---

# A live log beside each save

## INTENT
How a game was played in real time is recorded for the playtest, without becoming part of the game.

## THE RULE / LOGIC
Beside each save the server appends a live log: every join, leave and speed change (the player's, the drop to x1, a run-until bound), and the game's end, each with its tick and the real time. The end line (event end, status ended, reason ended) carries no result, which the save records: it closes the last running span, so the real time played counts up to the end. It is not game state and not part of the save.

## TECHNICAL INTERFACE
<data>/games/<game-id>.live.ndjson; read by the playtest launcher.

## EXPECTATION
Every join, leave and speed change of a live game, and its end, appears in its live log with tick and real time.
