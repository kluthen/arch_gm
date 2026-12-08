---
id: module_live_driver
status: DRAFT
layer: ARCHITECTURE
version: 0.1
human_name: live: the live driver
tags: [v0.1, architecture, live]
dependents: []
type: MODULE
priority: 2
parents:
  - [[req_blocking_wait]]
  - [[req_live_play]]
  - [[rule_firing_alert_drops_speed_to_x1]]
  - [[rule_requests_applied_between_batches]]
  - [[rule_server_writes_saves]]
  - [[rule_slow_machine_never_catches_up]]
---

# live: the live driver

## INTENT
Games run live at the speed their player sets without ever waiting for anyone, every request on a game sees and changes it between two ticks, and the wall clock never reaches the game.

## THE RULE / LOGIC
- internal/live holds the server's games in memory. It sits above session and below the transports (specification_package_dependencies): it never imports stream or httpapi. It is the only package that reads the wall clock, through an injected clock (the real one in the server, a fake one in tests), and it never computes a game quantity: the game moves only through Session.Step.
- One goroutine per game owns its session (api_session, which is not safe for concurrent use). Every request on a game, reads included (state, history, journals, result), actions and alert actions, join, leave, speed, wait, a stream subscription, is serialised through that goroutine and served between two batches, so it sees the state between two ticks and an accepted action is stamped with the tick the game is then at.
- A game is created stopped, with id <scenario-id>-<n>; join (refused already_joined when it has its player) makes it running at x1; leave makes it stopped and forgets the speed; a game not running refuses actions, alert actions and speed changes with not_joined; nothing stops a running game but leave, and no inactivity stops it.
- The batch loop of a running game: the ticks the target speed owes since the last batch are run in one batch, stopped after 10 ms of real time; ticks owed and not run are dropped from what is owed, never caught up; a batch with no tick owed calls no Step (Step refuses 0). A batch stops early after the tick an alert fires (the speed drops to x1 before any further tick), when the game ends, or at a run-until bound (then x1, and until_reached for wait). After the batch it serves the requests that arrived, then sleeps to hold the speed. The achieved speed is the ticks run per real second over the last second.
- Speed: 1, 10, 100, 1000, 10000, or max with an until bound (an instant, or month-end by default); anything else is refused invalid_speed; while an alert is firing and unacknowledged any speed but x1 is refused speed_held, listing those alerts; a game not running or ended refuses it (not_joined, game_ended). Speed is not game state.
- wait(timeout, since): kept per game; since defaults to the tick the game was at when the previous wait on it returned, before any wait the tick of the last join; it returns at once or at the first of alert, ended, until_reached, stopped, timeout (default 60 s, at most 300 s), never holding the clock.
- The driver lets its game's observers (the stream's subscribers) see the game on its goroutine after every tick it runs and at every change of status or speed (join, leave, the player's change, the drop to x1, a run-until bound); an observer never blocks the game.
- Saves: written through save's atomic write, to the server data directory (specification_server_data_directory), after every accepted action or alert action, on leave, at every daily checkpoint with the snapshot from Session.Snapshot() beside it, when the game ends, and on Shutdown(), which the server calls on an interrupt or terminate signal: every running game is left, its save written and the leave logged with the reason shutdown. At start, every unfinished save there is loaded with session.Load, LoadOptions.Snapshot read by save.ReadSnapshot beside it (a read error is no snapshot, never a failure), each game stopped until its player joins.
- A held game keeps its session's minute histories, about 4 MB.

## TECHNICAL INTERFACE
internal/live: driver.go (the games held, create, load at start, Shutdown), game.go (a game's goroutine and its requests), pacing.go (the batch loop and the injected clock), wait.go (the blocking wait), store.go (saves and snapshots), livelog.go (the live log). Used by internal/httpapi and internal/stream.

## EXPECTATION
- With the clock injected: joining starts at x1, no speed 0 is accepted, leaving stops the clock and the game resumes exactly, after a leave and after a restart.
- A firing alert stops the batch at its tick and holds x1 until it is acknowledged or its rule deleted; speed_held lists the alerts.
- A batch never passes 10 ms of real time, and a slow machine runs slower without catching up.
- wait returns for each reason, the timeout included, and at once for an alert that fired and resolved since the previous wait.
- A live game's save replays identically.
