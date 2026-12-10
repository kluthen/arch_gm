---
id: api_registry_entry_interfaces
status: STABLE
layer: ARCHITECTURE
version: 0.1
priority: 2
tags: [v0.1, architecture, catalogue, registries]
parents:
  - [[req_simplest_catalogue]]
  - [[rule_registry_entry_contract]]
  - [[rule_segment_traits_are_models]]
type: API
human_name: The registries' interfaces: how the simulation calls the entries
dependents: []
---

# The registries' interfaces: how the simulation calls the entries

## INTENT
The simulation plays any entry through its registry's Go interface, so a new entry is a new implementation of an existing interface, never a change to the simulation.

## THE RULE / LOGIC
Each registry's element type in internal/registry carries the methods the simulation calls. Every method takes the entry's parameter block as the scenario loader checked it, every default filled in (p below); a method never fails on a checked block, and a missing or mistyped value is a bug that panics.
- Component: Box(p) BoxSpec, with BootTime (time.Duration), BaseMemMB, MemPerInflightMB and MaxQueue (int64). server and database differ only by their defaults.
- SegmentKind: Traits() []TraitRule, the rule for each of the traits activity, journey, satisfaction, churn, acquisition, billing, renewal and signals; Segment(p) SegmentSpec, with InitialCustomers (int64), PricePerMonth (money.Amount) and UTCOffset (int, minutes east of UTC).
- TraitModel: Trait() string, unchanged, and the one interface of its trait, which the completeness check requires of every model registered for that trait:
  - ActivityModel: Activity(p) customers.Activity;
  - SatisfactionModel: Satisfaction(p) (customers.Satisfaction, float64), the second value the adequacy, which the result's minutes of bad service and the validator read; asymmetric_stock and peak_end;
  - ChurnModel: Churn(p) customers.Churn; linear_hazard and remembered_hazard;
  - AcquisitionModel: Acquisition(p) customers.Acquisition; steady_rate and bass;
  - JourneyModel: Journeys(p) []Journey, the segment's journeys in file order, each with ID (unique in its segment), Label (free text, a parameter of type text), Weight (float64, how much the journey matters), RequestsPerCustomerPerSecond (float64), ApdexT and Timeout (time.Duration) and Steps, each a JourneyStep with Box (the box id), CPUms (float64) and Calls (int64): the journeys are data the flow reads. A model of one journey (request_response) gives one, of weight 1, without an id or a label; journey_mix gives 1 to 6;
  - BillingModel: Billing(), no behaviour: the monthly calendar is the ledger's;
  - RenewalModel: Renewal(), the renewal trait's marker;
  - SignalsModel: Signals(), the signals trait's marker; none raises nothing;
  - AnniversaryModel: a BillingModel with Anniversary(p Block, pricePerMonth money.Amount) AnniversaryPlan, the plan the ledger bills: AnniversaryPlan{Yearly bool; Price money.Amount, what a customer pays each period; MonthlyValue money.Amount, what a customer counts in the MRR, the monthly price or a year's price / 12 rounded down}.
  The customers interfaces are customers' own (module_customer_segment); the registry names them and defines no other.
- Action: Available(ownActionInProgress bool) bool, the precondition, which by its signature reads nothing but whether the player's own restart or resize is in progress on the target; Apply(g Game, box int, p), the effect, called in the queue phase of the tick the action is stamped with. restart is available when no player action is in progress on the box, and changes the box to restarting for its boot time. resize has the same precondition, and changes the box to resizing at the size p.size for its boot time. Whether p.size is allowed for the box and differs from its current size is checked when the action is submitted, not by Apply.
- EventKind: Target() TargetKind, what an event of the kind acts on, one of TargetBox, TargetSegment and TargetNone; Expects() []string, the expect values the kind accepts; Fire(g Game, target int, p) (effect bool), called at the event's tick (each occurrence's, for a background event), target the index of the event's target within its kind's list (a box's among the boxes, a segment's among the segments, -1 for TargetNone). crash targets a box and accepts felt and unnoticed: on a box that is not up it changes nothing and returns false; otherwise it changes the box to down, with a return to up after recover_after when recovery is auto and none when it is manual, and returns true.
- EventTiming: Ticks(in TimingInput) []int64, the event's ticks in time order, fixed once at load. TimingInput holds Seed (the scenario's), ID (the event's id), Start and End (the game's span), At, From and To (the timing's instants) and Params (the timing's checked parameter block); in.NewStream(key) is the stream keyed key under the seed. at gives one tick, the seconds from start to at, and never draws. window gives one tick, drawn from the stream event:<event-id> with Between over the seconds from start to from and to, both ends included. background gives the occurrences it draws from the stream background:<event-id> (specification_background_occurrences). when gives none: a conditional event's tick is set during the game (specification_conditional_event_state).
- Objective: Due(start, end time.Time, p) (int64, bool), the tick on which it is judged by date (the last tick before its instant) and whether it is dated: customer_count is dated at on, or at end when on is absent, and an on at the start, which has no tick before it, is due on tick 0; survive and keep_cash_above are not dated. CashFloor(p) (money.Amount, bool), the threshold the ledger's cash checks test, for an objective judged on cash: keep_cash_above gives its amount, the others none. Judge(c ObjectiveCheck, p) Judgment, one of Pending, Met, Failed, where ObjectiveCheck holds Tick, Customers (all segments, after the tick), Bankrupt (the tick's cash checks found bankruptcy), CashFailed (the tick's cash check result lists this objective), Due (this is its dated tick) and End (the end-of-game evaluation). survive: Failed when Bankrupt, Met at End, else Pending. customer_count: at Due, Met when Customers is at least at_least, else Failed; otherwise Pending. keep_cash_above: Failed when CashFailed, Met at End, else Pending. The simulation calls Judge only on a tick where the judgment can change (the objective's dated tick, a tick with a cash batch, the end tick); the cash failures come from the ledger's cash check result (module_ledger), and nothing compares the balance again.
- Sensor: Observables() []string, the names it grants on its box (host_metrics_basic: cpu, mem); Sample(m BoxMinute) []Reading, one reading per observable in that order, from the box's minute sums: BoxMinute holds Up (the ticks of the minute the box was up), BusySum and MemShareSum; a Reading holds Value (int64) and Data (bool). host_metrics_basic gives no data for both when Up is 0; otherwise cpu is BusySum ÷ Up and mem is MemShareSum ÷ Up, each as an integer percent rounded half up, mem capped at 100.
- EventTiming, NoticeKind and LedgerEntryKind entries are found by name; NoticeKind and LedgerEntryKind carry no method (module_content).
- What an entry may read or change of the game through Game is api_entry_state_access.

## TECHNICAL INTERFACE
internal/registry/engine.go: the methods above on the registries' element types (Component, SegmentKind, TraitModel and its per-trait interfaces, Action, EventKind, EventTiming, Objective, Sensor) and their value types (BoxSpec, SegmentSpec, Journey, JourneyStep, TargetKind, TimingInput, ObjectiveCheck, Judgment, BoxMinute, Reading). internal/registry/registry.go: CheckComplete also requires each trait model to implement its trait's interface. registry imports customers, money and rng for these signatures; none of them imports registry.

## EXPECTATION
- A trait model registered for a trait without that trait's interface fails the completeness check.
- An action's precondition answers the same for a box that is up, down, or restarting after running out of memory, when no player action is in progress on it.
- A windowed timing gives the same tick for the same seed and event id, always within the window, both ends included.
- A background timing gives the same occurrences for the same seed and event id; a when timing gives none.
- crash declares a box target and accepts exactly felt and unnoticed.
- keep_cash_above fails on exactly the ticks whose ledger cash check result lists it.
