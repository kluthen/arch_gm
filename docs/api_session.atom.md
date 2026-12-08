---
id: api_session
status: REVIEW
layer: ARCHITECTURE
human_name: session: the game's operations and submission checks
parents:
  - [[req_session_operations]]
  - [[rule_action_stamped_with_current_tick]]
  - [[rule_alert_actions_are_player_actions]]
  - [[rule_api_errors_have_stable_codes]]
  - [[rule_denials_visible_but_blocked]]
  - [[rule_one_action_per_box_or_rule_per_tick]]
  - [[rule_step_is_the_only_way_time_moves]]
  - [[rule_unavailable_actions_absent]]
dependents: []
type: API
version: 0.1
priority: 2
tags: [v0.1, architecture, session, api]
---

# session: the game's operations and submission checks

## INTENT
Every client plays a game through one deterministic object, the session, which holds the game and what the views need beside it, checks every submission when it is made so that an accepted action always applies, and moves the clock only through step.

## THE RULE / LOGIC
- internal/session holds one game: a Session wraps the simulation (sim.Game), the scenario and the registry set it was checked against, and what the session keeps beside the game. It is not safe for concurrent use: its caller (the live driver, an author command, a test) serialises the calls. It never reads the wall clock.
- Building a game. New(set *registry.Set, sc *scenario.Scenario) (*Session, error) takes a scenario already read and checked by scenario.Load or LoadFile (validator stages 1 to 3, whose findings the caller reports) and gives the game at tick 0: sim.New with no left-out event, the save begun by save.New with the scenario's id, scenario.Hash and scenario.Canonical, and the game_started notice journaled. Load(set *registry.Set, doc *save.Document, opt LoadOptions) (*Session, error) loads the save's embedded scenario (read as JSON with scenario.Load), refuses it when it does not hash to the save's sha256, and replays the save to its tick through the one replay, always verifying (specification_session_replay). LoadOptions.Snapshot, when given, is the snapshot read beside the save: Load restores the session from it when it is valid and replays only the rest of the save, and otherwise ignores it and replays in full (specification_snapshot_validity); Session.FromSnapshot() reports which. Session.Snapshot() captures the session at its last checkpoint for the snapshot file.
- What the session keeps beside the simulation: the action log (the accepted player actions, as the save's actions, in acceptance order); the checkpoints (the save's, then each one the simulation records); the notices journal (every sim.Notice taken with TakeNotices, in order); the alert log (every sim.AlertChange taken with TakeAlertChanges, in order); the minute histories; and the actions accepted for the tick the game is at (the boxes with an action, the rules with an alert action, the alert_set count). The ledger is not copied: its journal is game state, read from the simulation.
- The histories: one series per observable of view.Observables(g, view.Player), in that order, each the last 14 days of samples (20,160), one per minute: after every tick that ends a minute (the game's tick then a multiple of 60, the start lying on a whole minute), the observable's sim.Value at that tick, so a business figure's value is its value at the minute's end.
- Reads, none of which changes the game: Tick() and Ended(); State(v view.View) view.Document; History(v view.View, observable string, from, to time.Time) (Series, error), the samples whose minute starts in [from, to), each dated at its minute's start and holding the value at the minute's end, an observable that has no series refused with unknown_observable; Actions(v view.View) avail.Listing, which is avail.List(g, sc, set) while the game runs and, once it has ended, the empty listing (actions [], more_locked false) built by the session, avail.List left as it is; Alerts(v view.View), the rules and their alerts' states from Game.Alerts(); Notices(since int64), Ledger(since int64) and AlertLog(since int64), the journal's entries whose tick is at or after since, the ledger's read from the simulation; Result(v view.View), the end-of-game result as the state document in view v carries it (in the omniscient view with its omniscient part), and false while the game runs; Save() *save.Document, the save at the tick the game is at: the embedded scenario, the action log, the tick, in_progress or ended, the checkpoints, and the engine the save names (a loaded save's own, the running engine's for a new or re-recorded game); Events() []sim.EventStatus, each scenario event with its drawn tick and outcome so far.
- Submissions: Act(kind, target string, params map[string]json.RawMessage) (int64, error); AlertSet(rule, condition string), AlertDelete(rule string) and AlertAck(rule string), each (int64, error). An accepted submission returns the tick the game is at, n ("accepted, stamped tick n"), is appended to the action log stamped n, and is queued in the simulation (Game.Queue, Game.QueueAlert) to apply in tick n's queue phase. A refused one returns an *Error and changes nothing: not queued, not logged.
- A box action's checks, in this order: the game has ended, game_ended; the action is not in the current listing (Listing.Find(kind, target)), action_unavailable; its parameters do not fit the listed action's (a parameter missing, one not listed, a size that is not one of the listed size enum's ids, a value that its registry type refuses), invalid_params, with the parameter's path; another action on the same box was accepted for this tick, already_pending. Parameters are read as the save's raw JSON values, so the replay submits a save's actions unchanged.
- An alert action's checks, in this order: the game has ended, game_ended; the rule id is not an identifier, invalid_params; for alert_set, the condition Game.CheckCondition refuses, invalid_condition or unknown_observable as it says; another alert action on the same rule was accepted for this tick, already_pending; alert_set on a rule the game holds, rule_exists; alert_delete or alert_ack on a rule it does not hold, no_such_rule; alert_ack on an alert that is not firing (resolved, or already acknowledged), not_firing; alert_set when the rules the game holds plus the alert_set actions accepted for this tick already number 32, too_many_rules. An alert action is queued only once every check has passed, so the simulation never meets one that does not fit the state.
- Step(ticks int64, stopOnAlert bool) (sim.Stop, error) is the only operation that moves the clock; ticks below 1 are refused with invalid_params (path ticks), and on an ended game it runs nothing and stops with ended. It runs the simulation's Step in strides that end at every minute's end, so each history sample is taken at its tick; after each stride it journals the notices and alert changes taken from the game and appends the checkpoints recorded since; once the tick has moved, the actions accepted for the previous tick are forgotten. It stops when the simulation does, with its reason (done, ended or alert) and the ticks run.
- Errors: Error{Code, Message, Path, Result} implements error; its document is {"api": 1, "code", "message", "path" when it applies, "result" for game_ended only: the game's result in the player view, as Result(view.Player) gives it, since the submissions take no view}. The codes are constants of the session package, with the names of rule_api_errors_have_stable_codes; the session raises game_ended, action_unavailable, invalid_params, already_pending, invalid_condition, unknown_observable, rule_exists, too_many_rules, no_such_rule and not_firing.
- What the simulation gains for the session: Game.LedgerEntries(since int64) []ledger.Entry, a copy of the ledger journal's entries booked at or after tick since (api_game_reads' reads).
- Imports: session imports sim, scenario, registry, view, avail, save, ledger, money and version, and nothing above it (specification_package_dependencies).

## TECHNICAL INTERFACE
internal/session/session.go: Session, New, Load, LoadOptions (Snapshot), Tick, Ended, State, Actions, Alerts, Result, Save, Step, Error and the error codes. internal/session/snapshot.go: Session.Snapshot, Session.FromSnapshot. internal/session/replay.go: Session.Events. internal/session/act.go: Act, AlertSet, AlertDelete, AlertAck and their checks. internal/session/journals.go: Notices, Ledger, AlertLog. internal/session/history.go: History and Series. internal/sim: Game.LedgerEntries. The replay is specification_session_replay.

## EXPECTATION
- History serves each of the first scenario's nine player observables, cash and customers included, one sample per minute, the last 14 days of them.
- On an ended game, Actions gives the empty listing with more_locked false, and Act and each alert action are refused with game_ended, carrying the result.
- A second action on the same box, or a second alert action on the same rule, in one tick is refused with already_pending and is not in the save; every accepted action applies at its stamped tick.
- An alert_set beyond 32 rules, counting those set in the tick, is refused with too_many_rules and never reaches the simulation.
- Each operation of the session operations is reachable from Go.
