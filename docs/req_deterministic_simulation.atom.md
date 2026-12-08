---
id: req_deterministic_simulation
status: DRAFT
type: REQUIREMENT
priority: 1
human_name: Deterministic, replayable games
tags: [v0.1, determinism]
parents: []
dependents:
  - [[req_save_and_replay]]
  - [[rule_action_stamped_with_current_tick]]
  - [[rule_daily_state_checkpoints]]
  - [[rule_one_action_per_box_or_rule_per_tick]]
  - [[rule_real_utc_calendar]]
  - [[rule_seeded_random_streams]]
  - [[rule_slow_layers_read_minute_integrals]]
  - [[rule_speed_never_changes_the_game]]
  - [[rule_tick_is_one_game_second]]
  - [[rule_tick_processing_order]]
layer: BUSINESS
version: 0.1
---

# Deterministic, replayable games

## INTENT
A game is fair and can be understood afterwards: given a scenario and the player's action log, the engine produces exactly one game, bit for bit, on amd64 and on arm64.

## THE RULE / LOGIC
- The engine is headless and deterministic. A scenario plus the accepted player actions, each stamped with the tick it applied at, determine the whole game.
- One engine version gives the same game on amd64 and arm64: the same daily checkpoints, the same result, the same stream.
- Determinism is promised for one engine version, not across versions: a balance change legitimately changes a game.
- Nothing nondeterministic takes part in computing game state: no wall clock, no system random generator, no iteration in unspecified order, no LLM.
- A NaN or an infinity in game state is a bug: the run aborts, naming the tick, the layer and the quantity (fail loud).
- The same rules cover what a client is shown (views, the actions listing, the stream), so a player view is identical on both architectures too.

## TECHNICAL INTERFACE
Checked by golden replays on both architectures, by replay with checkpoint verification, and by a static analyzer over every package that computes game state or what a client is shown; CI fails on any analyzer finding.

## EXPECTATION
- The same run twice in one process ends on the same state hash.
- The short golden set passes on amd64 and arm64 at every push, with identical daily checkpoints, results and streams.
- A live game whose actions landed on ticks set by real time replays identically, and equals the same action log stepped on the author path.
