---
id: api_author_commands
status: DRAFT
version: 0.1
priority: 2
human_name: The author commands
parents:
  - [[req_author_path]]
  - [[rule_run_stop_conditions]]
  - [[rule_stepping_runs_past_alerts]]
layer: ARCHITECTURE
tags: [v0.1, architecture, cli, author]
dependents: []
type: API
---

# The author commands

## INTENT
An author or a test steps a save file deterministically at full speed, one command doing one thing, so a game can be reproduced tick for tick and no live clock is involved.

## THE RULE / LOGIC
- archgm author new|state|actions|act|alert|advance|run|history|notices|ledger|result, each one file of the command line, of class author in the command table (specification_command_classes).
- author new <scenario.yaml> --save <game.json> reads and checks the scenario (its findings reported, exit status 1 when invalid), builds the game with session.New and writes its save.
- Every other author command reads the save (save.ReadFile, bounded), loads it with session.Load, LoadOptions.Snapshot read beside it by save.ReadSnapshot (a read error is no snapshot, never a failure; the load verifies either way), does one thing, then writes the save back atomically (save.WriteFile) from Session.Save(), which records the running engine's version, so that a save from another engine whose checkpoints match is written back with this engine's and its snapshot is used on the next load. When the command passed a daily checkpoint, the snapshot of the last one it passed is written beside the save, atomically, captured while the session is at that checkpoint.
- Time moves only through advance <duration>, which runs that much game time whatever fires (a zero duration refused invalid_params, as Step refuses 0), and run --until (specification_author_stop_conditions). Neither drops a speed: there is none.
- act and alert submit through the session's checks, each refusal its session error; a game_ended refusal shows the game's result in the player view.
- state and result take --view player|omniscient; history, notices and ledger take their ranges as the session's reads do; every command prints short text by default and the API documents with --json.
- Exit statuses: 0 success; 1 refused or invalid (a session error, an invalid scenario or save, a refused condition); 2 usage or I/O error.

## TECHNICAL INTERFACE
archgm author new <scenario.yaml> --save <game.json>; author state|actions|act|alert|advance|run|history|notices|ledger|result <game.json> ...; internal/cli/author.go, internal/cli/author_run.go; session.Load, Session.Save, Session.Snapshot; save.ReadFile, save.WriteFile, save.ReadSnapshot, save.WriteSnapshot, save.SnapshotPath.

## EXPECTATION
- The same action log stepped twice gives identical saves.
- A save labelled with another engine version, whose checkpoints match, is written back with the running version, and its snapshot is used on the next load.
- advance runs its whole duration past a firing alert; advance of a zero duration is refused with invalid_params and the save unchanged.
