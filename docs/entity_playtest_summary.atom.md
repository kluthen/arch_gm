---
id: entity_playtest_summary
status: STABLE
layer: ARCHITECTURE
version: 0.1
human_name: The playtest summary document
parents:
  - [[rule_dodged_event_flagged]]
  - [[rule_playtest_records_its_cost]]
  - [[rule_playtest_summary_from_saves]]
  - [[rule_playtest_verdict]]
  - [[rule_reference_solution_choice]]
type: ENTITY
priority: 2
tags: [v0.1, architecture, playtest]
dependents: []
---

# The playtest summary document

## INTENT
A playtest's outcome is one document computed from the games' saves and live logs, which anyone can read and check against them; beside the outcome it records what the session cost.

## THE RULE / LOGIC
- scenarios/<id>/playtest/summary.json, written by bin/playtest (tools/playtest/summary.go). Its outcome (verdict, first_game, reference_solution, games) is a pure function of the games' saves and live logs, the number of games allowed and whether the launcher ended the session at the time limit; it reads no report and nothing the agent wrote. Beside the outcome and taking no part in it, cost_usd records the session's cost (rule_playtest_records_its_cost), read by the launcher from the closing record Claude Code ends the session's output with.
- The document: {api: 1, scenario, games_allowed, time_limit (a duration as a scenario writes one), cut_by_limit, cost_usd, verdict, first_game, reference_solution, games}.
- cost_usd: the total_cost_usd of the last line of session/output.log that is a JSON object of type result, as a JSON number exactly as Claude Code wrote it; null when no such line exists or it holds no total_cost_usd (a session cut by the time limit, a crash), the launcher then printing why.
- games: one entry per game the server created, in creation order, numbered n from 1 (the n of games/<n>.save.json): {n, id, outcome, reason, result, played, left_mid_game, cut_by_limit, events, real_time, speeds}. outcome is won or lost for an ended game (its result's), null otherwise, with reason likewise; result is the end-of-game result in the player view, null for a game not ended. played is false for a game created and never joined (a save at tick 0 and no live log line): it counts as created, not as played. An unfinished game was cut by the limit when the launcher ended the session at the time limit, and was left mid-game otherwise (the session ended, or the player left and never came back, before the game did).
- events: every scenario event that fired, from the save through the session's one replay (Events(), as archgm replay --verify --events gives them; never a second replay): {kind, id, tick, time, effect (true or false), dodged}. dodged is true for an event that fired without effect in a game after the first, false otherwise.
- real_time is the real seconds the game was running, summed over its live log's running spans: a span runs from a line that leaves the game running (a join, a speed change) to the next line (a leave, a speed change, or the game's end, event end); a span still open at the last line, the server gone without its leave, counts nothing. speeds gives, per target speed (1, 10, 100, 1000, 10000, max), the real seconds of the spans at it.
- verdict: viable when a game was won; not_viable when the games allowed were all played to their end and lost; inconclusive otherwise (no win, and the limit cut the playtest, or the session ended before the games ran out). first_game is game 1's {outcome, reason}, reported apart as the blind game.
- reference_solution: {n, flagged}: the first won game with no dodged event, flagged false; else the first won game, flagged true; null with no win. Its save is copied to solution.save.json.

## TECHNICAL INTERFACE
scenarios/<id>/playtest/summary.json; tools/playtest/summary.go (Summarize, from the saves, the live logs as live.LogLine, the games allowed, the cut and the session's cost), tools/playtest/launch.go (sessionCost, reading the session's closing record), tools/playtest/summary_test.go on hand-written saves and live logs in tools/playtest/testdata/.

## EXPECTATION
On hand-written saves and live logs: a win in any game gives viable, with game 1 reported apart; every allowed game played out and lost gives not_viable; no win with a game cut by the limit gives inconclusive, cut_by_limit true; no win with the session ended before the limit and games left gives inconclusive, cut_by_limit false; an ended game's last span counts up to its end line; an event without effect in game 2 or later is dodged and the same in game 1 is not; with a dodging win in game 2 and a clean win in game 4 the reference solution is game 4, unflagged; a game left mid-game and a game created and never joined are recorded as such.
With a stub session printing a closing record, cost_usd is its total_cost_usd exactly; with a record without the figure, or none, cost_usd is null and the launcher says so; the outcome is the same with or without a cost.
