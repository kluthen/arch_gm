---
id: req_player_cli
status: DRAFT
type: REQUIREMENT
priority: 1
human_name: The player commands
dependents:
  - [[api_player_client]]
layer: BUSINESS
version: 0.1
tags: [v0.1, api, cli, player]
parents:
  - [[req_engine_api]]
---

# The player commands

## INTENT
A player, human or agent, plays from a terminal through a thin client of the local server.

## THE RULE / LOGIC
Commands:
- archgm game new [<scenario-id>]: create a game, print its id (without an id, for a playtest server, which has only one scenario);
- archgm game list | join | leave;
- archgm game speed 1|10|100|1000|10000|max [--until <instant>|month-end];
- archgm game wait [--timeout <duration>] [--since <tick>];
- archgm game state [--json] [--view player|omniscient];
- archgm game actions [--json];
- archgm game act <kind> [<target>] [--param k=v]...;
- archgm game alert set <rule> <condition> | delete <rule> | ack <rule> | list;
- archgm game history <observable> [--from <instant>] [--to <instant>];
- archgm game notices [--since <tick>]; archgm game ledger [--since <tick>]; archgm game result.
Each command is one HTTP request; the command line holds no game state and writes no file. The server is --server <url>, else ARCHGM_SERVER, else `http://127.0.0.1:8765`; the game is --game <id>, else ARCHGM_GAME, else the server's only unfinished game. Default output is short readable text; --json gives the API documents. Times print in UTC and in the segment's local time. Exit status: 0 success, 1 rejected (unavailable action, bad parameter, held speed, game already ended), 2 usage, I/O or connection error.

## TECHNICAL INTERFACE
The archgm game subcommands; environment variables ARCHGM_SERVER, ARCHGM_GAME.

## EXPECTATION
A two-day synthetic scenario played through these commands against a test server gives the same save as the same action log stepped on the author path.
