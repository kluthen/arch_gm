---
id: req_player_cli
status: STABLE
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
- archgm game new [<scenario-id>]: create a game, print its id (without an id it sends a body naming no source, {}, which only a playtest server, with its one scenario, accepts; any other server refuses it invalid_request);
- archgm game list | join | leave;
- archgm game speed 1|10|100|1000|10000|max [--until <instant>|month-end];
- archgm game wait [--timeout <duration>] [--since <tick>];
- archgm game state [--json] [--view player|omniscient];
- archgm game actions [--json];
- archgm game act <kind> [<target>] [--param k=v]...;
- archgm game alert set <rule> <condition> | delete <rule> | ack <rule> | list;
- archgm game history <observable> [--from <instant>] [--to <instant>];
- archgm game notices [--since <tick>]; archgm game ledger [--since <tick>]; archgm game result.
Each command is one HTTP request, preceded by one GET /v1/games when the command line has to find the game itself; the command line holds no game state and writes no file. The server is --server <url>, else ARCHGM_SERVER, else `http://127.0.0.1:8765`; the game is --game <id>, else ARCHGM_GAME, else the server's only unfinished game (stopped or running), read from the games listing; with none, or more than one, the command is a usage error (exit status 2) naming the unfinished games, and sends nothing else. Default output is short readable text; --json gives the API documents. In text, game state prints times in UTC and in the segments' local time (the state document carries utc_offset); every other player command prints UTC only. Exit status: 0 success, 1 rejected (unavailable action, bad parameter, held speed, game already ended), 2 usage, I/O or connection error.

## TECHNICAL INTERFACE
The archgm game subcommands; environment variables ARCHGM_SERVER, ARCHGM_GAME.

## EXPECTATION
A two-day synthetic scenario played through these commands against a test server gives the same save as the same action log stepped on the author path. With no --game and no ARCHGM_GAME, one unfinished game is found by one listing; none or two exit 2 naming them, with no other request sent.
