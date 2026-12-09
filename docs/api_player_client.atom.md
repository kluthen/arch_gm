---
id: api_player_client
status: REVIEW
parents:
  - [[req_player_cli]]
  - [[rule_player_only_mode]]
layer: ARCHITECTURE
version: 0.1
priority: 2
human_name: client: the player commands' client
dependents: []
type: API
tags: [v0.1, architecture, api, cli, player]
---

# client: the player commands' client

## INTENT
Every player command reaches the right server and the right game without the player repeating them, and a player-only process can reach only the server it was given.

## THE RULE / LOGIC
- internal/client is the Go client of the HTTP API (api_http_server): one method per route, sending and decoding that route's documents, a refusal returned as the API's error document (code, message, path) and a transport failure (no connection, a response that is not the API's) as an error of its own. It holds no game state and writes no file. Its wait asks with an HTTP timeout above the wait's own (the wait's timeout plus 30 s). cli's game commands (internal/cli/game.go, game_alert.go; class player) use it and nothing else to reach a game.
- The server: --server <url>, else ARCHGM_SERVER, else `http://127.0.0.1:8765`. The URL is the server's base (scheme http, host and port, no path); anything else is a usage error, exit status 2.
- The game, for every command but new and list: --game <id>, else ARCHGM_GAME, else the server's only unfinished game (status stopped or running), found by one GET /v1/games before the command's own request. No unfinished game, or more than one, is a usage error, exit status 2, its message naming the unfinished games and saying to pass --game; nothing else is sent. game new prints the id it created and sets nothing; without a scenario id it sends {}, which only a playtest server accepts, as its one scenario.
- Player-only mode on the client side, checked before any request: under ARCHGM_PLAYER_ONLY=1 a --server flag is refused, and so is --view omniscient, each with forbidden_for_player and exit status 1, whatever else the command line says; ARCHGM_SERVER must then be set, and when it is not the command is refused forbidden_for_player, exit status 1, rather than falling back to the default address, so a player-only process reaches no server but the one it was given. --game and ARCHGM_GAME still apply.
- Text output: game state prints its times in UTC and in the segments' local time, once per distinct UTC offset among the segments (the state document's utc_offset); every other game command prints UTC only, its one request carrying no utc_offset. --json prints the route's document.
- Exit statuses: 0 success; 1 a refusal the server or the guard returned (its code printed, the document with --json); 2 usage, I/O or a transport failure.

## TECHNICAL INTERFACE
internal/client: client.go (Client, New(baseURL), one method per route, Error). internal/cli/game.go, game_alert.go: archgm game new|list|join|leave|speed|wait|state|actions|act|alert|history|notices|ledger|result [--server <url>] [--game <id>] [--json]; ARCHGM_SERVER, ARCHGM_GAME, ARCHGM_PLAYER_ONLY; error forbidden_for_player; exit statuses 0, 1, 2.

## EXPECTATION
- With no --server and no ARCHGM_SERVER the client asks `http://127.0.0.1:8765`; ARCHGM_SERVER overrides it and --server overrides both.
- With no --game and no ARCHGM_GAME and exactly one unfinished game, the command acts on it; with none or two, it exits 2 naming them and sends no other request.
- Under ARCHGM_PLAYER_ONLY=1, --server, --view omniscient and a missing ARCHGM_SERVER are each refused forbidden_for_player, exit status 1, before any request.
- No game command writes a file.
- game new without an id creates a game on a playtest server.
