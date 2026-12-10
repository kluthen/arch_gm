---
id: api_author_commands
status: STABLE
version: 0.4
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
- author new <scenario.yaml> --save <game.json> [--hardware <dir>] reads and checks the scenario, its models resolved against the hardware catalogue in --hardware (default hardware, specification_hardware_directory), (its findings reported, exit status 1 when invalid), builds the game with session.New, writes its save, and removes any snapshot left beside it by an earlier game.
- Every other author command reads the save (save.ReadFile, bounded), loads it with session.Load, LoadOptions.Snapshot read beside it by save.ReadSnapshot (a read error is no snapshot, never a failure; the load verifies either way), does one thing, then writes the save back atomically (save.WriteFile) from Session.Save(), which records the running engine's version, so that a save from another engine whose checkpoints match is written back with this engine's and its snapshot is used on the next load. When the command passed a daily checkpoint, the snapshot of the last one it passed is written beside the save, atomically, captured while the session is at that checkpoint.
- Time moves only through advance <duration>, which runs that much game time whatever fires (a zero duration refused invalid_params, as Step refuses 0), and run --until [--view player|omniscient], its conditions judged in that view, the player view by default (specification_author_stop_conditions). Neither drops a speed: there is none. A command-line duration (advance's, run's for=) is written as a scenario's duration is: integer-and-unit parts in whole seconds (90s, 1h30m, 3d), read by registry.ParseDuration. A refused condition steps no tick and leaves the save unchanged.
- act and alert submit through the session's checks, each refusal its session error; a game_ended refusal shows the game's result in the player view. A --param k=v value is read as JSON when it parses as JSON, else as a string (size=large the string "large", replicas=2 the number 2, 'label="2"' the string "2"); nothing is coerced afterwards, a value of the wrong type being refused invalid_params.
- state and result take --view player|omniscient; history, notices and ledger take their ranges as the session's reads do.
- Output: every command prints short text by default. With --json it prints, for each operation, the document its HTTP route returns, the same Go type (api_http_server): the list commands (notices, ledger, alert list) give {api, tick, notices|ledger|alerts: [...]}, never a bare array, tick being where the game stands, so a read again with --since set to it repeats no entry; a journal entry (a notice, a ledger entry) is the state stream message's content with its tick and time; history gives {api, observable, unit, samples}; act and the alert actions give {api, tick}, the stamped tick; advance and run, which have no route, give the step's report {api, reason, ticks, tick, time, status, notices}. Every document carries "api": 1, and its times are UTC instants only. In text, a time prints in UTC and in the segments' local time, once per distinct UTC offset among the segments (the state document's utc_offset).
- Exit statuses: 0 success; 1 refused or invalid (a session error, an invalid scenario or save, a refused condition); 2 usage or I/O error.

## TECHNICAL INTERFACE
archgm author new <scenario.yaml> --save <game.json> [--hardware <dir>]; author state|actions|act|alert|advance|run|history|notices|ledger|result <game.json> ...; internal/cli/author.go, internal/cli/author_run.go; the documents' types from internal/httpapi (documents.go); session.Load, Session.Save, Session.Snapshot; save.ReadFile, save.WriteFile, save.ReadSnapshot, save.WriteSnapshot, save.SnapshotPath.

## EXPECTATION
- The same action log stepped twice gives identical saves.
- A save labelled with another engine version, whose checkpoints match, is written back with the running version, and its snapshot is used on the next load.
- advance runs its whole duration past a firing alert; advance of a zero duration is refused with invalid_params and the save unchanged.
- state prints each segment's utc_offset, and a text time prints in UTC and in the segments' local time.
- --param replicas=2 sends the number 2 and --param size=large the string "large".
- author new over a save that had a snapshot beside it leaves no snapshot behind.
- notices, ledger and alert list with --json give {api, tick, <name>: [...]}, and notices or ledger read again with --since set to the returned tick repeat no entry.
