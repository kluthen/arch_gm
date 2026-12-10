---
id: req_live_play
status: STABLE
human_name: Live play in a local server
tags: [v0.1, live-play]
parents: []
dependents:
  - [[module_live_driver]]
  - [[req_alert_rules]]
  - [[req_blocking_wait]]
  - [[rule_join_lease]]
  - [[rule_lease_is_not_game_state]]
  - [[rule_leave_is_the_only_stop]]
  - [[rule_live_log_beside_save]]
  - [[rule_new_game_waits_for_its_player]]
  - [[rule_no_inactivity_timeout]]
  - [[rule_offer_drops_speed_to_x1]]
  - [[rule_one_player_per_game]]
  - [[rule_requests_applied_between_batches]]
  - [[rule_run_until_bound]]
  - [[rule_server_reloads_unfinished_games]]
  - [[rule_server_writes_saves]]
  - [[rule_slow_machine_never_catches_up]]
  - [[rule_speed_ladder]]
  - [[rule_unjoined_game_takes_no_action]]
layer: BUSINESS
version: 0.3
priority: 1
type: REQUIREMENT
---

# Live play in a local server

## INTENT
The game runs live, at the speed the player sets, and nothing waits for the player, human or agent: running fast means trusting the system or having alerts in place to wake you, and missing an event is the player's failure, not the scenario's.

## THE RULE / LOGIC
- Games run in a local server that holds them in memory; every request on a game is serialised through the one owner of its session.
- A game is created, then joined by its one player, which starts its clock; the player sets the speed, acts, answers offers, sets alert rules, waits, and leaves. Leaving is the only way to stop the clock.
- Speed is a ladder from x1 to x10,000, plus run until; a firing alert drops it to x1 and may hold it there; an offer opening drops it to x1 once, without holding it.
- The server writes each game's save and reloads unfinished games when it starts.
- A game's status is stopped (nobody has joined, or the player left), running, or ended.

## TECHNICAL INTERFACE
The player commands (archgm game ...) and the HTTP API's game routes; the live state stream.

## EXPECTATION
With the live driver's clock injected, tests cover joining, leaving and resuming (a server restart included), the speed ladder, the drop to x1 for an alert and for an offer, every reason the blocking wait returns for, and the saves written by the server.
