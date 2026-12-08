---
id: module_simulation
status: DRAFT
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
- sim.New(s *scenario.Scenario, set *registry.Set, opt Options) (*Game, error) builds the state at tick 0 from a checked scenario: the boxes in scenario order, each up at its size, built through their components' entries; each segment with its kind's spec and its trait models built through the registry (api_registry_entry_interfaces); the ledger (module_ledger), configured once with the start, the starting cash, the overdraft, the box ids in scenario order, each size's monthly price once by size id, and the cash floors of the objectives in file order; each event's tick, drawn once through its timing's entry; and the game_started notice at tick 0.
- Options: Without, a list of event indexes left out of the game (the validator's healthy run leaves out every event, an ablation run one); LayerHook, func(layer Layer, begin bool), nil by default. A left-out event never fires; the others keep their ticks, since each draws from its own stream.
- Game.Queue(a Action) queues a player action, already checked by its caller, for the tick the game is at; it is applied in that tick's queue phase. An Action holds Kind, Target (a box id) and Params (its checked parameter block).
- Game.Step(n int64) (Stop, error) runs up to n ticks and stops early, after the tick, when the game ends. Stop holds Reason and the ticks run; the reasons are done (n ticks run) and ended, and a later one (an alert firing) is added beside them. An error is a NaN or an infinity, a *detmath.NonFiniteError naming the tick, the layer and the quantity; the game is then unusable.
- The queue: every entry has a tick, a class and a sequence, and is applied in that order. The classes, in order: 1, the month's billing and its cash checks; 2, internal completions (a restart or resize finished, an auto-recovery, an out-of-memory restart finished); 3, scenario events; 4, player actions. The sequence: 0 for the billing; for a completion, its box's index then its generation; for an event, its index in the file; for an action, its order of queueing within the tick. The order thus depends only on the state, never on when an entry was inserted. A completion whose generation is not its box's current one is dropped unapplied. The queue is derived state: it is rebuilt from the boxes' pending completions, the events not yet fired and the next billing tick.
- Each tick, after the queue: the flow (flow.Run, each box's backlog carried from the previous tick's output, an out-of-memory signal turned into the simulation's own restart from the next tick, the path's step order kept stable, and the ledger's meter advanced for every box whatever its state, at its billed size); at a minute's end, the minute layer (each segment's minute step on the flow's minute integrals, each box's sensor readings kept as its latest, the minute notices); at a UTC day's end, the day layer; the game checks (objectives judged, a tick's failures taken from the ledger's cash check result and the objectives' judgments, bankruptcy first, then the objectives in file order); the end-of-game evaluation on the last tick. When set, the layer hook is called at each layer's begin and end, so a caller can time the layers; the simulation itself never reads the clock.
- Notices go to an outbox in emission order (entity_notice); TakeNotices() returns those emitted since the last call and empties it.
- Events() lists each scenario event, in file order, with its drawn tick and whether it has fired, with or without effect, or not yet; a left-out event is listed as left out.
- Checkpoints() lists the daily checkpoints recorded so far, and Hash() gives the current state hash (specification_state_encoding).
- Once the game has ended, Result() gives the end-of-game result, its player and omniscient parts.
- What the views, the alert rules and the validator read of the state (observables, statuses, counts) is read through Game's accessors; the observable name space is the alert rules' and views' own decision.

## TECHNICAL INTERFACE
internal/sim: clock.go, state.go, queue.go, tick.go, boxes.go (implements registry.Game), encode.go, result.go, notices.go. sim imports scenario, registry, flow, customers, ledger, rng, detmath, money and the standard library; never content, save, session or anything above them.

## EXPECTATION
- The same scenario and queued actions, stepped twice, end on the same state hash.
- Entries due on one tick apply in class order, then by sequence, whatever order they were queued in.
- With an event left out, that event never fires and every other event fires at the same tick.
- Step runs exactly n ticks unless the game ends, and says which.
