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
- The observables (specification_observable_names): Game.Observables() []ObservableInfo, the game's observables in their fixed order, each with Name, Unit (UnitPercent, UnitCount, UnitMoney, UnitNumber) and Grant (the game, a sensor's name, or empty for an omniscient-only observable); Game.Lookup(name string) (int, bool), an observable's index in that list; Game.Value(i int) Value, its value now as the player reads it, and Game.OmniscientValue(i int) Value, the real one; Game.Reading(i int) (Value, Answer), the player's value with how it arrives (specification_sim_figure_access); Game.InPlayerView(i int) bool, whether it is in the player view now (it has a grant and is not a business observable of a segment not active). A Value holds Data (false for no data), Int (a percent, a count, or money in micro-units) and Float (a number). A caller resolves a name once and reads its value as often as it steps, with no name lookup per read.
- The structured reads, beside the accessors the game already has (Tick, Now, EndTick, Ended, Boxes, BoxState, BoxSize, OwnActionInProgress, Readings, SensorObservables, Customers, Balance, Objectives, Events, Result, Checkpoints):
  - Segments() []SegmentStatus: per segment in scenario order, its ID, Customers, PricePerMonth, Active (false while a segment declared active: false waits to be activated), MRR, Anniversary, Yearly and AnnualPrice (an anniversary-billed segment's period and price), Won, WonPush, WonOffer, LostUnhappy, LostOther, Accounts (a contract segment's, every one that has been in the game, in list order) and the hidden figures for the omniscient view, Remembered, Worst, Grievances and NotWon; Reputation() float64, the company's reputation, for the omniscient view.
  - Offers() []OfferInfo: every offer that has opened, in opening order, with its id, terms, instants, status and each effect in words (EffectInfo: kind, fields, text); OfferOpenedSince(since int64) bool, whether one opened at or after tick since.
  - AvailableActions() []string and AvailableSizes(i int) []string: the game's availability, the scenario's widened by accepted offers (specification_availability_state).
  - ExpenseLines() []scenario.Expense: the scenario's recurring expense lines, then those offers added in acceptance order; ObjectiveTerms() []ObjectiveTerms: each objective's kind, parameters and modes, the scenario's then those offers added.
  - OwnAction(i int) (OwnAction, bool): the player's own restart or resize in progress on box i, and false when there is none: Kind (restart while the box is restarting, resize while it is resizing), Size (the new size, for a resize) and UpAt (the tick of its completion). It never shows a change that is not the player's own: a crash, a recovery or an out-of-memory restart.
  - BoxStatus(i int) BoxStatus: box i's whole state, for the omniscient view: State, Size, BilledSize, Own and Pending (the completion's tick, −1 when none).
  - Alerts() []AlertStatus, the alert rules and their alerts' states (module_alert_engine); SpeedHolds() []string, the rules whose alerts hold the speed (specification_sim_speed_holds_read).
  - LedgerEntries(since int64) []ledger.Entry: a copy of the ledger journal's entries booked at or after tick since, in booking order; the journal is game state, so the session's ledger journal is read here.
  - AccountOutcomes() []AccountOutcome: each contract account, segments in scenario order and accounts in list order, with its segment, ID, Label, Outcome (lost, renewed, pending or in_term) and a lost account's Cause (unhappy or other).
  - Receivables() []Receivable: the open contract invoices in the open list's order, each with its Segment, Account, Label, Amount, Issued and Due.
  - Upcoming() []ledger.Upcoming: the cash movements of the next 30 days, computed from the state (specification_contract_invoices_state).
  - CashChecked() bool: whether the last tick run ran the cash checks (its batch booked anything, or an entry was booked outside a batch in it); false before a tick has run in this process, since what the checks found is not game state.
  - NextCashBatch() int64: the tick the next cash batch is due at, the daily batch with day-level cash, else the month's billing; NextCashCheck() int64: the tick the cash checks next run at, the next cash batch or the game's tick when a queued answer accepts an offer with a cash effect (specification_offer_speed_wait_and_strides).
  - The validator's reads, which no state holds: RenewalDraws() []RenewalDraw (each renewal decided so far: segment, account, tick, drawn value, probability, renewed), PushWon(i int) int64 (the customers marketing push event i has won), SegmentMinuteApdex(i int) (float64, bool) and SegmentTickResponse(i int) (weighted, arrivals float64) (a segment's last minute's Apdex and last tick's arrival-weighted response); and CustomerStateHash() [32]byte, the SHA-256 of the customers' whole state, every segment's figures then the customer sections the game has as the state encoding writes them (rule_felt_on_whole_customer_state). A customer-state section added to the state later must join the list it hashes (customerSections), or the validator's comparison stops seeing it. The draws and push counts are not encoded: a restored game starts them empty, and the validator never restores a run.
- Every read returns a value or a copy and changes neither the game nor its outputs.
- sim gains no read for the journals' indexes or the alerts listing's fields: they are derived above sim from LedgerEntries (an entry's place in the journal), Alerts, the alert changes the session journals, and Value.

## TECHNICAL INTERFACE
Declared by the types the game embeds and promoted to it. internal/sim/monitoring/view.go: Observables, Lookup, Alerts, SpeedHolds. internal/sim/books/view.go: LedgerEntries, CashChecked, NextCashBatch. internal/sim/boxes/view.go: the box reads, BoxStatus among them. internal/sim/site/view.go: OwnAction. internal/sim/market/market_views.go: OfferOpenedSince, Reputation, AccountOutcomes, Receivables. internal/sim/player_reads.go: InPlayerView, Reading, Value, OmniscientValue, Segments, Offers, Upcoming, ExpenseLines, NextCashCheck. internal/sim/result_reads.go: RenewalDraws, PushWon, CustomerStateHash, SegmentMinuteApdex, SegmentTickResponse. internal/sim/objectives.go: ObjectiveTerms. internal/sim/availability.go: AvailableActions, AvailableSizes. internal/sim/observables.go and internal/sim/monitoring_aliases.go: the names sim keeps for the reads' types. Read by internal/view, internal/avail, internal/validate, internal/session and the alert engine.

## EXPECTATION
- Lookup finds every name Observables lists, and nothing else.
- OwnAction is false for a box down after a crash, recovering automatically, or restarting after running out of memory, and true with its kind, size and completion tick while the player's own restart or resize runs.
- Reading every observable and every accessor leaves the state hash unchanged.
