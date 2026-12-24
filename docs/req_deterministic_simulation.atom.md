---
id: req_deterministic_simulation
status: STABLE
type: REQUIREMENT
priority: 1
human_name: Deterministic, replayable games
tags: [v0.1, determinism]
parents: []
dependents:
  - [[module_detmath]]
  - [[module_simulation]]
  - [[req_save_and_replay]]
  - [[rule_action_stamped_with_current_tick]]
  - [[rule_daily_state_checkpoints]]
  - [[rule_flow_reduces_to_single_class]]
  - [[rule_monitoring_changes_nothing_for_old_games]]
  - [[rule_more_boxes_changes_nothing_for_old_games]]
  - [[rule_one_action_per_box_or_rule_per_tick]]
  - [[rule_part_failure_drawn_once_at_install]]
  - [[rule_real_utc_calendar]]
  - [[rule_seeded_random_streams]]
  - [[rule_slow_layers_read_minute_integrals]]
  - [[rule_speed_never_changes_the_game]]
  - [[rule_state_encoded_only_when_present]]
  - [[rule_tick_is_one_game_second]]
  - [[rule_tick_processing_order]]
  - [[rule_validator_runs_in_parallel]]
  - [[rule_zero_loss_changes_nothing]]
  - [[specification_determinism_rules_test]]
  - [[specification_sim_codec]]
  - [[specification_state_encoding]]
layer: BUSINESS
version: 0.1
---

# Deterministic, replayable games

## INTENT
A game is fair and can be understood afterwards: given a scenario and the player's action log, the engine produces exactly one game, bit for bit, on the one supported platform, x86-64 Linux.

## THE RULE / LOGIC
- The engine is headless and deterministic. A scenario plus the accepted player actions, each stamped with the tick it applied at, determine the whole game.
- The engine is built and supported for linux/amd64 only, at Go's baseline instruction level GOAMD64=v1, so the compiler never fuses a multiply and an add; one engine version gives the same game on any x86-64 processor: the same daily checkpoints, the same result, the same stream. A save is not promised to replay identically on another processor type.
- The exponential comes from the engine's own copy of the standard library's portable code, never from math.Exp, whose code depends on the processor's extensions.
- Determinism is promised for one engine version, not across versions: a balance change legitimately changes a game.
- Nothing nondeterministic takes part in computing game state: no wall clock, no system random generator, no iteration in unspecified order, no LLM.
- A NaN or an infinity in game state is a bug: the run aborts, naming the tick, the layer and the quantity (fail loud).
- The same rules cover what a client is shown (views, the actions listing, the stream), so a player view comes out the same on every run.

## TECHNICAL INTERFACE
A build constraint refuses any other target or level; a source test refuses math/rand, unsafe and math.Exp in the packages that compute game state or what a client is shown, and goroutines and wall-clock reads in the simulation packages; golden replays and replay with checkpoint verification check the result end to end.

## EXPECTATION
- The same run twice in one process ends on the same state hash.
- The short golden set passes at every push, with identical daily checkpoints, results and streams.
- A build at another GOAMD64 level, or for another architecture, fails.
- A live game whose actions landed on ticks set by real time replays identically, and equals the same action log stepped on the author path.
