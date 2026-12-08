---
id: specification_command_classes
status: REVIEW
tags: [v0.1, architecture, cli, access]
dependents: []
version: 0.1
human_name: Command classes and the player-only guard
parents:
  - [[req_author_path]]
  - [[req_headless_tools]]
  - [[rule_player_only_mode]]
type: SPECIFICATION
layer: ARCHITECTURE
priority: 2
---

# Command classes and the player-only guard

## INTENT
A player-only command line can never step a save or run an author's tool, including a command added later, because what each command may do under player-only mode is read from one place.

## THE RULE / LOGIC
- Every command in the command table (internal/cli/commands.go) has exactly one class: player (the game commands), author (the author commands), headless (the top-level tools: validate, schema, replay, bench, and those added later such as catalog and serve) or version (archgm version alone). The class is declared where the command is registered, in the command table, not in the command's own file.
- The player-only guard: when ARCHGM_PLAYER_ONLY=1, before a command runs, the command line refuses every command of class author or headless with forbidden_for_player and exit status 1, and nothing else happens; version runs; player commands run, under their own refusals of --server and the omniscient view.
- The guard reads only the class, so a command registered later is covered by the class it is registered with.

## TECHNICAL INTERFACE
internal/cli/commands.go (each entry's class), internal/cli/cli.go (the command entry and the dispatch), internal/cli/playeronly.go (the guard); ARCHGM_PLAYER_ONLY; error forbidden_for_player, exit status 1.

## EXPECTATION
Under ARCHGM_PLAYER_ONLY=1, every author command and every headless command registered (validate, schema, replay, bench) is refused with forbidden_for_player and exit status 1, and version still works.
