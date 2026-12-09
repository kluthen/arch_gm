---
id: rule_player_only_mode
status: DRAFT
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
Under ARCHGM_PLAYER_ONLY=1 the command line refuses --server (the address comes from ARCHGM_SERVER, set by the playtest launcher), the omniscient view, and every author and headless command but version, with forbidden_for_player and exit status 1.

## TECHNICAL INTERFACE
Environment variable ARCHGM_PLAYER_ONLY; error forbidden_for_player.

## EXPECTATION
Under ARCHGM_PLAYER_ONLY=1, validate, schema, catalog (either audience), replay, bench, serve, the author commands, --server and --view omniscient are each refused; version and the game (player) commands still work.
