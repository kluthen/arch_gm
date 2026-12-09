---
id: module_simulation
status: STABLE
parents:
  - [[req_box_states]]
  - [[req_deterministic_simulation]]
  - [[req_winning_and_losing]]
  - [[rule_tick_processing_order]]
dependents: []
type: MODULE
layer: ARCHITECTURE
version: 0.1
priority: 2
human_name: sim: the game
tags: [v0.1, architecture, simulation]
---

# sim: the game

## INTENT
One Go object runs a game tick by tick from a checked scenario, the registry set and the actions queued for each tick, and hands its caller what the ticks produced, without reading the wall clock and without deciding when to stop beyond the game's own end.

## THE RULE / LOGIC
- sim.New(s *scenario.Scenario, set *registry.Set, opt Options) (*Game, error) builds the state at tick 0 from a checked scenario: the boxes in scenario order, each up at its size, built through their components' entries; the segment with its kind's spec and its trait models built through the registry (api_registry_entry_interfaces); the ledger (module_ledger), configured once with the start, the starting cash, the overdraft, the box ids in scenario order, each size's monthly price once by size id, and the cash floors of the objectives in file order; each event's tick, drawn once through its timing's entry; and the game_started notice at tick 0. It refuses, as an error, a start or end not on a whole minute, a span beyond 366 days, and any number of segments but one: this engine plays exactly one.
- Options: Without, a list of event indexes left out of the game (the validator's healthy run leaves out every event, an ablation run one); LayerHook, func(layer Layer, begin bool), nil by default. A left-out event never fires; the others keep their ticks, since each draws from its own stream. The hook's six layers, in the order a tick runs them: queue, flow, minute (only on a tick that ends a minute), checks (the game checks and the end-of-game evaluation), alerts (the alert step, only on a tick whose alert step evaluates at least one rule), day (only on a tick that ends a UTC day: the checkpoint, after everything else, the alert step included).
- Game.Queue(a Action) queues a player action, already checked by its caller, for the tick the game is at; it is applied in that tick's queue phase, after the actions queued before it. An Action holds Kind, Target (a box id) and Params (its checked parameter block). Game.QueueAlert(a AlertAction) queues an alert action the same way, in the same sequence of player actions (module_alert_engine).
- Game.Step(n int64, stopOnAlert bool) (Stop, error) runs up to n ticks and stops early, after the tick, when the game ends or, with stopOnAlert, when an alert fired in it. Stop holds Reason and Ticks, the ticks run; the reasons are done (n ticks run, StopDone), ended (StopEnded) and alert (StopAlert, also when the firing tick is the n-th). An error is a NaN or an infinity in game state, a *detmath.NonFiniteError naming the tick, the layer and the quantity, or an invalid flow input, which is a bug; the game is then unusable and every later call returns the same error.
- The queue: every entry has a tick, a class and a sequence, and is applied in that order. The classes, in order: 1, billing: the month's billing, or, when the scenario has day-level cash, the daily batch at every 00:00 UTC after the start, the 1st's billing inside it, and its cash checks; 2, internal completions (a restart or resize finished, an auto-recovery, an out-of-memory restart finished); 3, scenario events; 4, player actions. The sequence: 0 for the billing; for a completion, its box's index then its generation; for an event, its index in the file; for an action, its order of queueing within the tick. The order thus depends only on the state, never on when an entry was inserted. A completion whose generation is not its box's current one is dropped unapplied. The queue is derived state: it is rebuilt from the boxes' pending completions, the events not yet fired and the next billing tick, or, with day-level cash, the next daily batch tick.
- Each tick, after the queue: the flow (flow.Run, each box's backlog carried from the previous tick's output, an out-of-memory signal turned into the simulation's own restart from the next tick, the path's step order kept stable, and the ledger's meter advanced for every box whatever its state, at its billed size); at a minute's end, the minute layer (each segment's minute step on the flow's minute integrals and its notices, the customer-minutes of bad service, each box's sensor readings kept as its latest); the game checks; the alert step, while the game still runs (module_alert_engine); then, at a UTC day's end, the checkpoint (specification_state_encoding), once the whole tick has run. When set, the layer hook is called at each layer's begin and end, so a caller can time the layers; the simulation itself never reads the clock.
- The game checks: an objective still pending is judged only on a tick where its judgment can change: a tick whose cash checks ran, its dated tick, and the last tick (the end-of-game evaluation). The tick's failures are bankruptcy, from the ledger's cash check result, then the failed objectives in file order, a cash objective's failure taken from that same result, never recomputed; survive fails alongside bankruptcy. A failure ends the game, lost, its reason the first failure, and the objectives still pending become unresolved. On the last tick a game not lost is won, reason end.
- The customer-minutes of bad service: each minute with traffic whose Apdex is below the segment's adequacy adds the segment's customers times the minute's active share.
- Notices go to an outbox in emission order (entity_notice); TakeNotices() returns those emitted since the last call and empties it.
- Events() lists each scenario event, in file order, with its id, kind, target, drawn tick and outcome: not yet fired, fired with effect, fired without effect, or left out.
- Checkpoints() lists the daily checkpoints recorded so far; Hash() gives the current state hash and Encode() the encoding it hashes (specification_state_encoding).
- EncodeOutputs() gives what the views read of the last tick and the last minute that the state encoding leaves out: whether a tick has run, the last tick's flow output, and the last minute's Apdex and error rate. sim.Restore(s *scenario.Scenario, set *registry.Set, state, outputs []byte) (*Game, error) builds the game of a checked scenario as New does, with no event left out, then sets its state from an Encode encoding and its outputs from an EncodeOutputs encoding, refusing any encoding that does not decode exactly or does not encode back to the same bytes; the restored game's notices outbox is empty and its Checkpoints() lists only those recorded after it.
- Result() gives the end-of-game result, its player and omniscient parts, once the game has ended, and reports false while it runs.
- What the views, the alert rules and the validator read of the state is read through Game's accessors: Tick, Now, EndTick and Ended; Boxes (the box ids, a box's index being its place there), BoxState, BoxSize, OwnActionInProgress and Readings per box, with SensorObservables naming the order of a box's readings; Customers, all segments; Balance; Objectives, each objective's status; LedgerEntries, the ledger journal's entries from a tick on; and the read surface of api_game_reads: the observables (Observables, Lookup, Value, named by specification_observable_names), Segments, OwnAction, BoxStatus and Alerts.

## TECHNICAL INTERFACE
internal/sim: clock.go, state.go, queue.go, tick.go, boxes.go (implements registry.Game for the entries), encode.go, decode.go, result.go, notices.go, observables.go, conditions.go, alerts.go. Exported: New, Restore, Options, Layer and its six values, Action, Game and its methods above, Stop and StopReason (StopDone, StopEnded, StopAlert), EventStatus and EventOutcome, ObjectiveResult and ObjectiveStatus, Failure, Checkpoint, Result. sim imports scenario, registry, flow, customers, ledger, rng, detmath, money and the standard library; never content, save, session or anything above them.

## EXPECTATION
- The same scenario and queued actions, stepped twice, end on the same state hash.
- Entries due on one tick apply in class order, then by sequence, whatever order they were queued in.
- With an event left out, that event never fires and every other event fires at the same tick.
- Step runs exactly n ticks unless the game ends or, with stopOnAlert, an alert fires, and says which.
