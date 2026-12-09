---
id: rule_server_reloads_unfinished_games
status: REVIEW
version: 0.1
priority: 2
human_name: The server keeps and reloads its games
tags: [v0.1, live-play, saves]
parents:
  - [[req_live_play]]
dependents:
  - [[specification_server_data_directory]]
type: RULE
layer: BUSINESS
---

# The server keeps and reloads its games

## INTENT
Games survive a server restart.

## THE RULE / LOGIC
The server keeps its games in its data directory (.archgm/ by default, not versioned). On start it reloads every unfinished save there, through a verified load, each stopped until its player joins. A server restart is therefore a leave.

## TECHNICAL INTERFACE
archgm serve --data <dir>.

## EXPECTATION
After a server restart a game resumes exactly where it was saved, stopped until joined.
