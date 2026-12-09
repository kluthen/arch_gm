---
id: rule_one_engine_one_binary
status: STABLE
type: RULE
layer: BUSINESS
priority: 2
human_name: One engine, one binary
tags: [v0.1, api]
parents:
  - [[req_engine_api]]
version: 0.1
dependents:
  - [[module_cli_commands]]
  - [[module_internal_packages]]
  - [[module_webui]]
---

# One engine, one binary

## INTENT
The game master's validator, the playtester's server and a future UI's server can never disagree about the rules.

## THE RULE / LOGIC
A single binary, archgm, is the command line, the validator, the replayer, the benchmark and the server. Every tool that runs a game runs the same engine.

## TECHNICAL INTERFACE
The archgm binary and its subcommands; the playtest launcher is a separate program that drives it and is not linked into it.

## EXPECTATION
The validator, replay, bench and serve are subcommands of the same build of archgm.
