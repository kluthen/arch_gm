---
id: req_engine_api
status: STABLE
layer: BUSINESS
priority: 1
human_name: One engine API for every client
tags: [v0.1, api]
dependents:
  - [[entity_actions_listing]]
  - [[entity_state_document]]
  - [[module_internal_packages]]
  - [[req_author_path]]
  - [[req_browser_ui]]
  - [[req_game_image]]
  - [[req_headless_tools]]
  - [[req_http_api]]
  - [[req_player_cli]]
  - [[req_session_operations]]
  - [[req_state_stream]]
  - [[rule_api_errors_have_stable_codes]]
  - [[rule_api_grows_by_addition]]
  - [[rule_one_engine_one_binary]]
  - [[rule_open_box_state_and_upcoming_kind]]
  - [[rule_step_is_the_only_way_time_moves]]
  - [[specification_package_dependencies]]
type: REQUIREMENT
version: 0.1
parents: []
---

# One engine API for every client

## INTENT
One API and one set of JSON documents for every client, so all clients agree on the rules and none can see or do more than a player.

## THE RULE / LOGIC
- Three layers: the session (the deterministic game: every operation on a game, and the only code that moves its clock); the live driver inside the server (paces the session against the wall clock, handles joining and leaving, the speed, the drop to x1 and the blocking wait); the author path (commands that step a save file at full speed, for the game master, the validator and the tests, never for a player).
- Every client goes through the session and the view: the command line, the HTTP server, the stream and the playtester.
- The command line's --json output and the HTTP bodies are the same documents. Every document carries "api": 1.
- JSON Schemas for the scenario, the save, the API documents, the stream messages and the validation report are generated from the engine's own types and committed under schema/; CI fails when a committed schema differs from the generated one.

## TECHNICAL INTERFACE
The session operations, the HTTP API, the player commands, the author commands, the headless tools and the state stream; schemas printed by archgm schema [scenario|save|api|stream].

## EXPECTATION
Every session operation is reachable: the live operations through HTTP and the player commands, the stepping operations through the author commands. A two-day synthetic scenario played through the player commands against a server, and stepped on the author path with the same action log, gives identical saves.
