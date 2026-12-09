---
id: module_live_driver
status: REVIEW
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
- live.Open(Options{Set, Scenarios, Data, Clock, Logf}) starts a driver (the registry set every scenario and save is read against; the scenarios root; the server data directory, empty to keep nothing on disk; the clock, the real one when nil; where what cannot be handed back to a caller is reported). Driver.Create(id) reads <Scenarios>/<id>/scenario.yaml, refused ErrNoScenario for an id that is not a scenario id or names none; CreateScenario(sc) takes a scenario already read and checked; CreateSave(doc) loads an author's save with a verified replay, as a new game with its own id and files; Game(id) and Games() give the games held, in creation order; Delete(id) removes a game in any status: a running game stops at the end of its batch, it leaves the listing, its save, snapshot and live log are removed, nothing written first, any later request on it is refused ErrNoGame (as is Delete of an id the driver does not hold), and its id is not given again while the driver runs; Shutdown() ends them, any later request refused ErrShutdown.
- A game is created stopped, with id <scenario-id>-<n>, and its save written at once; join (refused already_joined when it has its player) makes it running at x1; leave makes it stopped and forgets the speed; a game not running refuses actions, alert actions and speed changes with not_joined; nothing stops a running game but leave, and no inactivity stops it.
- The batch loop of a running game: the ticks the target speed owes since the last batch are run in one batch, stopped after 10 ms of real time; ticks owed and not run are dropped from what is owed, never caught up; a batch with no tick owed calls no Step (Step refuses 0). A batch stops early after the tick an alert fires (the speed drops to x1 before any further tick), when the game ends, or at a run-until bound (then x1, and until_reached for wait). After the batch it serves the requests that arrived, then sleeps to hold the speed. The achieved speed is the ticks run per real second over the last second.
- Speed: 1, 10, 100, 1000, 10000, or max with an until bound (an instant, or month-end by default); anything else is refused invalid_speed; while an alert is firing and unacknowledged any speed but x1 is refused speed_held, its message naming the alerts that hold it; an accepted acknowledgement or deletion of a rule releases the speed in the tick it is accepted for, before the tick that applies it runs; a game not running or ended refuses it (not_joined, game_ended). Speed is not game state.
- wait(timeout, since): kept per game; since defaults to the tick the game was at when the previous wait on it returned, before any wait the tick of the last join; it returns at once or at the first of alert, ended, until_reached, stopped, timeout (default 60 s, at most 300 s), never holding the clock.
- The observer (live.Observer, observer.go), which the live stream implements in stream (specification_state_stream): Attach once with the game as it stands (status, target speed, achieved speed, the driver's real time); Tick after every tick the game runs; Change after every change of status or speed (join, leave, shutdown, the player's change, the drop to x1, a run-until bound, the end), with the new status, target speed, reason and real time; Batch after every batch, with the real time it started and ended at on the driver's clock, the ticks it ran, the target and achieved speeds; Done, after which the driver removes it. When a game's goroutine quits without an end (the driver's shutdown, the game's deletion), it closes every observer that implements live.Closer (the live stream, whose subscriber is then closed) and calls nothing further: on shutdown a stream closes after the speed message of the shutdown leave, on deletion with no further message. All are called on the game's goroutine, may read the session only while called, never block and never call the game's methods. A game with no observer calls none and runs its batches in strides; with one, it steps one tick at a time.
- The game's requests (Game, game.go): ID, Info, Read(f) (f run on the session between two batches), Join, Leave, SetSpeed(Speed) with ParseSpeed(speed, until), Act, AlertSet, AlertDelete, AlertAck, Observe(o), Unobserve(o) and Wait(ctx, timeout, since) (wait.go); each is safe for concurrent use, served on the game's goroutine and waited for, and none may be called from an observer. Refusals are session errors with the codes not_joined, already_joined, invalid_speed and speed_held beside the session's own.
- Saves: written through save's atomic write, to the server data directory (specification_server_data_directory), after every accepted action or alert action, on leave, at every daily checkpoint with the snapshot from Session.Snapshot() beside it, when the game ends, and on Shutdown(), which the server calls on an interrupt or terminate signal: every running game is left, its save written and the leave logged with the reason shutdown. At start, every unfinished save there is loaded with session.Load, LoadOptions.Snapshot read by save.ReadSnapshot beside it (a read error is no snapshot, never a failure), each game stopped until its player joins; a save that cannot be read or loaded is logged and skipped, its file left as it is, and the ids its file names stay taken.
- A held game keeps its session's minute histories, about 4 MB.

## TECHNICAL INTERFACE
internal/live: driver.go (Open, Options, Driver: Create, CreateScenario, CreateSave, Game, Games, Delete, Shutdown; ErrNoScenario, ErrShutdown, ErrNoGame), game.go (Game and its requests: ID, Info, Read, Join, Leave, SetSpeed, Act, AlertSet, AlertDelete, AlertAck, Observe, Unobserve; Closer), observer.go (Observer, State, Change, Batch, Status, Reason), pacing.go (the batch loop, Clock, RealClock, Speed, ParseSpeed, the error codes), wait.go (Game.Wait, WaitResult), store.go (saves and snapshots, GamesDir, SavePath, LogPath), livelog.go (the live log, LogLine). Used by internal/httpapi; the live stream, stream.NewLive, is its observer.

## EXPECTATION
- With the clock injected: joining starts at x1, no speed 0 is accepted, leaving stops the clock and the game resumes exactly, after a leave and after a restart.
- A firing alert stops the batch at its tick and holds x1 until it is acknowledged or its rule deleted; speed_held lists the alerts.
- A batch never passes 10 ms of real time, and a slow machine runs slower without catching up.
- wait returns for each reason, the timeout included, and at once for an alert that fired and resolved since the previous wait.
- A live game's save replays identically.
- Delete of a running game closes its observers without an end, removes it from the listing and removes its save, snapshot and live log; any later request on it is refused ErrNoGame, and the next game created gets a new id.
