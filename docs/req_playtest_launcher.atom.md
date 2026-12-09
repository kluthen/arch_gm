---
id: req_playtest_launcher
status: STABLE
type: REQUIREMENT
priority: 1
human_name: The playtest launcher
tags: [v0.1, playtest]
layer: BUSINESS
version: 0.1
parents:
  - [[req_playtest]]
dependents:
  - [[rule_playtest_records_its_cost]]
  - [[specification_playtest_launch]]
---

# The playtest launcher

## INTENT
A playtest is started with one command that gives the playtester a server of its own, keeps it blind, and records the outcome from the saves.

## THE RULE / LOGIC
bin/playtest <scenario-id> [--games <n>] [--time-limit <duration>] (3 to 5 games, 5 by default; 3 hours of real time by default) is a program of its own, built beside archgm and not linked into it. A scenario id whose scenario.yaml is missing or does not load is a usage error (exit status 2), before anything is created. It:
1. creates a working directory .playtest/<id>-<k>/ (not versioned) with a sandbox holding only briefing.md, and a server data directory. The launcher writes briefing.md from the scenario's scenario.yaml (its title as a heading, then its briefing text as written), the text a player is shown at the start; the scenario folder holds no briefing file of its own, so the two cannot drift;
2. starts its own server on a free loopback port, player access only: archgm serve --playtest <id> --max-games <n> --data <that directory>;
3. starts a separate agent session with the playtester definition and its own restricted settings, working in the sandbox, with ARCHGM_PLAYER_ONLY=1 and ARCHGM_SERVER set to its server;
4. ends the session if it is still running when the time limit is reached;
5. when the session ends, stops the server with a normal shutdown (which leaves any running game and writes its save), then, as an author, reads every game's save and live log and writes into scenarios/<id>/playtest/: report.md, games/<n>.save.json, summary.json and solution.save.json.

## TECHNICAL INTERFACE
bin/playtest; scenarios/<id>/playtest/.

## EXPECTATION
After a playtest the scenario folder holds the report, every game's save, the summary and the reference solution; the server was in playtest mode throughout. The sandbox's briefing.md is the scenario's title as a heading, then its briefing.
