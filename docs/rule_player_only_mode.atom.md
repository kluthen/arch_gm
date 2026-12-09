---
id: rule_player_only_mode
status: STABLE
type: RULE
layer: BUSINESS
version: 0.1
parents:
  - [[req_access_model]]
dependents:
  - [[api_player_client]]
  - [[specification_command_classes]]
priority: 2
human_name: Player-only mode of the command line
tags: [v0.1, access, cli]
---

# Player-only mode of the command line

## INTENT
A process confined to the player's interface cannot reach anything an author can.

## THE RULE / LOGIC
Under ARCHGM_PLAYER_ONLY=1 the command line refuses --server, the omniscient view, and every author and headless command but version. A player command takes its server from ARCHGM_SERVER alone, set by the playtest launcher: without ARCHGM_SERVER it is refused, never sent to the default address. Each refusal comes before any request, with forbidden_for_player and exit status 1. forbidden_for_player is the command line's own code, not one of the server's error codes.

## TECHNICAL INTERFACE
Environment variables ARCHGM_PLAYER_ONLY and ARCHGM_SERVER; the command line's code forbidden_for_player.

## EXPECTATION
Under ARCHGM_PLAYER_ONLY=1, validate, schema, catalog (either audience), replay, bench, serve, the author commands, --server and --view omniscient are each refused, and so is a game command with ARCHGM_SERVER unset, with no request sent; version and the game (player) commands still work.
