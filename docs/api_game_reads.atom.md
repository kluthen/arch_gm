---
id: api_game_reads
status: STABLE
version: 0.1
parents:
  - [[req_validator]]
  - [[req_visibility_and_availability]]
  - [[rule_observables_granted_by_sensors]]
  - [[rule_preconditions_depend_on_visible_state]]
dependents: []
type: API
priority: 2
human_name: sim: what views, alert rules and the validator read of a game
tags: [v0.1, architecture, simulation, visibility]
layer: ARCHITECTURE
---

# sim: what views, alert rules and the validator read of a game

## INTENT
The views, the alert rules and the validator read a game through one surface of sim, so none of them reaches into the simulation's internals and none reads more than it needs.

## THE RULE / LOGIC
- The observables (specification_observable_names): Game.Observables() []ObservableInfo, the game's observables in their fixed order, each with Name, Unit (UnitPercent, UnitCount, UnitMoney, UnitNumber) and Grant (the game, a sensor's name, or empty for an omniscient-only observable); Game.Lookup(name string) (int, bool), an observable's index in that list; Game.Value(i int) Value, its value now; Game.InPlayerView(i int) bool, whether it is in the player view now (it has a grant and is not a business observable of a segment not active). A Value holds Data (false for no data), Int (a percent, a count, or money in micro-units) and Float (a number). A caller resolves a name once and reads its value as often as it steps, with no name lookup per read.
- The structured reads, beside the accessors the game already has (Tick, Now, EndTick, Ended, Boxes, BoxState, BoxSize, OwnActionInProgress, Readings, SensorObservables, Customers, Balance, Objectives, Events, Result, Checkpoints):
  - Segments() []SegmentStatus: per segment in scenario order, its ID, Customers, PricePerMonth and Active (false while a segment declared active: false waits to be activated).
  - OwnAction(i int) (OwnAction, bool): the player's own restart or resize in progress on box i, and false when there is none: Kind (restart while the box is restarting, resize while it is resizing), Size (the new size, for a resize) and UpAt (the tick of its completion). It never shows a change that is not the player's own: a crash, a recovery or an out-of-memory restart.
  - BoxStatus(i int) BoxStatus: box i's whole state, for the omniscient view: State, Size, BilledSize, Own and Pending (the completion's tick, −1 when none).
  - Alerts() []AlertStatus, the alert rules and their alerts' states (module_alert_engine).
  - LedgerEntries(since int64) []ledger.Entry: a copy of the ledger journal's entries booked at or after tick since, in booking order; the journal is game state, so the session's ledger journal is read here.
  - AccountOutcomes() []AccountOutcome: each contract account, segments in scenario order and accounts in list order, with its segment, ID, Label, Outcome (lost, renewed, pending or in_term) and a lost account's Cause (unhappy or other).
  - Receivables() []Receivable: the open contract invoices in the open list's order, each with its Segment, Account, Label, Amount, Issued and Due.
  - Upcoming() []ledger.Upcoming: the cash movements of the next 30 days, computed from the state (specification_contract_invoices_state).
  - CashChecked() bool: whether the last tick run ran the cash checks (its batch booked anything, or an entry was booked outside a batch in it); false before a tick has run in this process, since what the checks found is not game state.
  - NextCashBatch() int64: the tick the next cash batch is due at, the daily batch with day-level cash, else the month's billing.
- Every read returns a value or a copy and changes neither the game nor its outputs.
- sim gains no read for the journals' indexes or the alerts listing's fields: they are derived above sim from LedgerEntries (an entry's place in the journal), Alerts, the alert changes the session journals, and Value.

## TECHNICAL INTERFACE
internal/sim/observables.go: ObservableInfo, Unit and its four values, Value, Game.Observables, Game.Lookup, Game.Value, Game.InPlayerView, SegmentStatus and Game.Segments, OwnAction and Game.OwnAction, BoxStatus and Game.BoxStatus. internal/sim/state.go: Game.LedgerEntries, Game.CashChecked, Game.NextCashBatch. Read by internal/view, internal/avail, internal/validate, internal/session and the alert engine.

## EXPECTATION
- Lookup finds every name Observables lists, and nothing else.
- OwnAction is false for a box down after a crash, recovering automatically, or restarting after running out of memory, and true with its kind, size and completion tick while the player's own restart or resize runs.
- Reading every observable and every accessor leaves the state hash unchanged.
