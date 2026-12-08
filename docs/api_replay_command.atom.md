---
id: api_replay_command
status: REVIEW
tags: [v0.1, architecture, cli, replay]
type: API
layer: ARCHITECTURE
parents:
  - [[req_headless_tools]]
  - [[rule_replay_events_and_rerecord]]
  - [[rule_replay_verifies_checkpoints]]
dependents: []
version: 0.1
priority: 2
human_name: archgm replay: its arguments and output
---

# archgm replay: its arguments and output

## INTENT
An author replays any save from the command line, to check it, to see what its events did, or to carry it across a model change.

## THE RULE / LOGIC
- archgm replay <save> [--verify] [--events] [--rerecord] [--view player|omniscient] [--json], one file of the command line (internal/cli/replay.go), registered in the command table. --stream and --cadence join it with the state stream.
- It reads the save with save.ReadFile and replays it in full through the session's one replay (session.Replay), never from a snapshot.
- Without an option it prints the tick reached and, once the game has ended, the result in the view asked (the player view by default). --json prints one document instead of short text: the result document alone, null while the game runs, or with --events the events document.
- --verify compares every checkpoint; a divergence prints the replay's message, naming the first diverging day and, across engine versions, both versions.
- --events lists, in place of the result, each scenario event, in file order, with its id, kind, target, drawn tick and outcome: not yet fired, fired with effect, fired without effect, or left out (Session.Events).
- --rerecord replays without comparing, writes the save back in place, atomically (save.WriteFile), with the checkpoints and the engine version of the running engine, and prints the new result. With --verify it is a usage error.
- Exit statuses: 0 success; 1 a save refused (too large, invalid, an action the checks refuse) or a divergence; 2 usage or I/O error.

## TECHNICAL INTERFACE
archgm replay <save> [--verify] [--events] [--rerecord] [--view player|omniscient] [--json]; internal/cli/replay.go; internal/cli/commands.go; exit statuses 0, 1, 2.

## EXPECTATION
- archgm replay --verify on a tampered save exits 1 naming the first diverging day.
- archgm replay --rerecord rewrites the checkpoints and the engine version, prints the new result, and the save then passes --verify.
- archgm replay --events reports a crash on a box that was not up as fired without effect.
