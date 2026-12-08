---
id: specification_playtest_launch
status: DRAFT
human_name: The playtest launch: layout
parents:
  - [[req_playtest_launcher]]
  - [[rule_playtest_mode_server]]
  - [[rule_playtester_plays_blind]]
type: SPECIFICATION
priority: 2
tags: [v0.1, architecture, playtest]
dependents: []
layer: ARCHITECTURE
version: 0.1
---

# The playtest launch: layout

## INTENT
A playtest starts with one command that gives the playtester a server of its own and a working directory holding only the briefing, hands it its definition, skills and restricted settings without placing any of them where it plays, and ends it on time.

## THE RULE / LOGIC
- bin/playtest <scenario-id> [--games <n>] [--time-limit <duration>] is the Go command tools/playtest, built by make build beside bin/archgm and not linked into it; it runs from the repository root, uses the bin/archgm built beside it, and is the only Claude-Code-specific code. --games is 3 to 5 (5 by default), --time-limit a duration as a scenario writes one (3h by default); anything else, or a scenario id with no scenarios/<id>/scenario.yaml and briefing.md, is a usage error, exit status 2, before anything is created.
- The layout: .playtest/<id>-<k>/ (git-ignored), k one more than the highest k already there for that id, from 1. It holds sandbox/, the session's working directory, holding only briefing.md, copied from the scenario folder; server/, the server's data directory; session/, outside the sandbox, holding what the launcher hands the session (the agent file and the skills plugin) and the session's output log.
- The server: archgm serve --playtest <id> --max-games <n> --data .playtest/<id>-<k>/server --scenarios scenarios --addr 127.0.0.1:<port>, on a free loopback port the launcher picks; the launcher waits until GET /v1/games answers before starting the session, and fails (exit status 1) if it does not within 10 s.
- The session: one non-interactive Claude Code process (claude -p, with a fixed opening prompt telling it to play the scenario its briefing describes), working directory sandbox/, its environment the launcher's with ARCHGM_PLAYER_ONLY=1, ARCHGM_SERVER set to `http://127.0.0.1:<port>` and bin/ first on PATH. It gets the playtester definition (the playtester agent's file under .claude/agents) as a session agent (--agents with a file in session/, and --agent playtester), its two skills (playtest, player-cli) from .claude/skills/ as a plugin the launcher assembles in session/ (--plugin-dir), and its permissions from .claude/playtester.settings.json (--settings), with no other setting source loaded (--setting-sources), so neither the user's settings nor the repository's add a permission. Nothing of this is copied into the sandbox. The exact flags are checked against claude --help when the chunk is built; what is decided is that the definition, skills and settings reach the session only through its command line and session/.
- The test seam: the session's command (program, arguments, environment, working directory) is built by one function, and the program it runs is replaceable from the tests only (an option of the launch, never a flag or variable of bin/playtest); the smoke run runs a stub there.
- The time limit: if the session is still running at the limit, the launcher interrupts it, kills it after a 10 s grace, and records the playtest cut by the limit; a session that ends first is not cut.
- The end: the launcher stops the server with an interrupt (its normal shutdown: every running game left and saved, shutdown in its live log) and waits for it; then, as an author, reads every save and live log in server/games/, numbers the games n from 1 in creation order, and replaces scenarios/<id>/playtest/ with report.md (the report.md the session left in the sandbox, none if it wrote none, which the launcher prints), games/<n>.save.json, summary.json (entity_playtest_summary) and, when a game was won, solution.save.json. It exits 0 once these are written, whatever the verdict, and prints the verdict.

## TECHNICAL INTERFACE
bin/playtest <scenario-id> [--games 3..5] [--time-limit <duration>]; tools/playtest: main.go (the flags), launch.go (the layout, the server, the session's command and the seam, the time limit, the files written), launch_test.go (the smoke run with a stub); Makefile (make build builds bin/playtest); .playtest/<id>-<k>/{sandbox,server,session}/; claude -p with --agents, --agent, --plugin-dir, --settings, --setting-sources; ARCHGM_PLAYER_ONLY, ARCHGM_SERVER; scenarios/<id>/playtest/.

## EXPECTATION
The smoke run, with a stub for the session on a fixture scenario of a few game days and a short time limit, writing into a temporary scenarios folder: when the stub starts, its working directory is the sandbox and holds only briefing.md, and it sees ARCHGM_PLAYER_ONLY=1 and an ARCHGM_SERVER on a free loopback port; through archgm game it creates and joins a game and outlives the limit; the launcher ends it, the server shuts down normally (shutdown in the game's live log), and summary.json (inconclusive, the game cut by the limit) and games/1.save.json are written, the save replaying with --verify.
