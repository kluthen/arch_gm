---
id: req_headless_tools
status: STABLE
priority: 1
human_name: The headless tools
parents:
  - [[req_engine_api]]
dependents:
  - [[api_replay_command]]
  - [[entity_validation_report]]
  - [[module_cli_commands]]
  - [[specification_command_classes]]
type: REQUIREMENT
version: 0.1
tags: [v0.1, api, cli, author]
layer: BUSINESS
---

# The headless tools

## INTENT
Authors and checks have deterministic tools that need no server.

## THE RULE / LOGIC
- archgm validate <scenario.yaml> [--json] [--write]: the validator.
- archgm schema [scenario|save|api|stream|validation-report]: print a JSON Schema: the scenario format, the save, the API documents, the stream, or the validator's report.
- archgm catalog [--audience gm|player|hardware] [--format md|json] [--hardware <dir> --out <dir>]: the generated catalogue, player reference, or hardware references.
- archgm replay <game.json> [--verify] [--rerecord] [--events] [--stream <out.ndjson>] [--cadence <duration>] [--view ...]: replay a save.
- archgm bench <scenario.yaml> [--days <n>] [--hardware <dir>]: the cost per tick.
- archgm serve [...]: the local server.
- archgm version.
Default output is short readable text; --json gives the documents. Exit status: 0 success, 1 rejected or invalid, 2 usage or I/O error.

## TECHNICAL INTERFACE
The archgm subcommands above.

## EXPECTATION
Each tool runs headless at full speed; the validation report and the replay stream validate against their committed schemas.
