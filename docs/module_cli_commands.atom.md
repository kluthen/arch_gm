---
id: module_cli_commands
status: STABLE
human_name: The command table and exit statuses
tags: [v0.1, architecture, cli]
type: MODULE
version: 0.1
parents:
  - [[req_headless_tools]]
  - [[rule_one_engine_one_binary]]
dependents: []
layer: ARCHITECTURE
priority: 2
---

# The command table and exit statuses

## INTENT
Every archgm command is added the same way, in one place, and a script can tell success, rejection and misuse apart by the exit status alone.

## THE RULE / LOGIC
- cmd/archgm/main.go only hands its arguments to internal/cli and exits with the status it returns.
- internal/cli holds one file per command. Every command is registered in the command table in internal/cli/commands.go, the one list of commands: the player commands under game, the author commands under author, the headless tools at the top level.
- Arguments are parsed with the standard library's flag package.
- Exit statuses: 0 success; 1 rejected or invalid (an unavailable action, a bad parameter, a held speed, a game already ended, an invalid scenario); 2 usage, I/O or connection error. An unknown command prints the usage and exits 2.
- archgm version prints the engine version and the API version.

## TECHNICAL INTERFACE
archgm <command> [args]; internal/cli/commands.go (the command table); internal/cli/<command>.go; exit statuses 0, 1, 2.

## EXPECTATION
- archgm version prints the engine and API versions and exits 0.
- An unknown command prints the usage and exits 2.
