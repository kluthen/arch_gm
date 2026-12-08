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
- archgm replay <save> [--verify] [--events] [--rerecord] [--stream <out.ndjson>] [--cadence <duration>] [--view player|omniscient] [--json], one file of the command line (internal/cli/replay.go), registered in the command table.
- It reads the save with save.ReadFile and replays it in full through the session's one replay (session.Replay), never from a snapshot.
- Without an option it prints the tick reached and, once the game has ended, the result in the view asked (the player view by default). --json prints one document instead of short text: the result document alone, null while the game runs, or with --events the events document.
- --verify compares every checkpoint; a divergence prints the replay's message, naming the first diverging day and, across engine versions, both versions.
- --events lists, in place of the result, each scenario event, in file order, with its id, kind, target, drawn tick and outcome: not yet fired, fired with effect, fired without effect, or left out (Session.Events).
- --rerecord replays without comparing, writes the save back in place, atomically (save.WriteFile), with the checkpoints and the engine version of the running engine, and prints the new result. With --verify it is a usage error. A game that now ends before the save's tick fails the re-record with the session's EndedError, naming the new end.
- --stream <out.ndjson> also writes the headless state stream of the same replay (specification_state_stream), in the view --view names, to that file, and leaves the rest of the output as it is. --cadence sets its frames' cadence of game time, a duration written as a scenario's (integer-and-unit parts, whole seconds: 90s, 1h30m), read by registry.ParseDuration, one minute by default; --cadence without --stream, or under one second, is a usage error. A failure to write the stream file is an I/O error.
- Exit statuses: 0 success; 1 a save refused (too large, invalid, an action the checks refuse, a game that ends before the save's tick) or a divergence; 2 usage or I/O error.

## TECHNICAL INTERFACE
archgm replay <save> [--verify] [--events] [--rerecord] [--stream <out.ndjson>] [--cadence <duration>] [--view player|omniscient] [--json]; internal/cli/replay.go; internal/cli/commands.go; stream.Headless; registry.ParseDuration; exit statuses 0, 1, 2.

## EXPECTATION
- archgm replay --verify on a tampered save exits 1 naming the first diverging day.
- archgm replay --rerecord rewrites the checkpoints and the engine version, prints the new result, and the save then passes --verify.
- archgm replay --events reports a crash on a box that was not up as fired without effect.
- archgm replay --stream writes the headless stream of the save, the same as its golden stream.ndjson at --cadence 1h --view omniscient; --cadence without --stream, or under 1s, exits 2.
