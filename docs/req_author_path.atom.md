---
id: req_author_path
status: REVIEW
priority: 1
human_name: The author path: stepping a save file
parents:
  - [[req_engine_api]]
dependents:
  - [[api_author_commands]]
  - [[rule_run_stop_conditions]]
  - [[rule_stepping_runs_past_alerts]]
  - [[specification_command_classes]]
type: REQUIREMENT
layer: BUSINESS
version: 0.1
tags: [v0.1, api, cli, author]
---

# The author path: stepping a save file

## INTENT
Under a live clock an action's tick depends on real time, so authors and tests need a deterministic way to play: stepping a save file at full speed, tick for tick reproducible.

## THE RULE / LOGIC
Commands:
- archgm author new <scenario.yaml> --save <game.json>;
- archgm author state|actions <game.json> [--json] [--view player|omniscient];
- archgm author act <game.json> <kind> [<target>] [--param k=v]...;
- archgm author alert <game.json> set <rule> <condition> | delete <rule> | ack <rule> | list;
- archgm author advance <game.json> <duration>;
- archgm author run <game.json> --until <condition> [--until ...];
- archgm author history <game.json> <observable> [--from] [--to]; notices|ledger <game.json> [--since <tick>]; result <game.json> [--view].
Each loads the save (verified), does one thing, and writes the save back atomically (write, then rename). Time moves only through advance and run, at full speed. Tests also replay hand-written action logs. Stepping is never offered to a player: the server has no stepping endpoint, and the player-only command line refuses the author commands.

## TECHNICAL INTERFACE
The archgm author subcommands.

## EXPECTATION
The same author command sequence always produces the same save; the player-only command line refuses every author command.
