package sim

// @spec-link [[module_simulation]]
// @spec-link [[specification_event_target_kind]]
// @spec-link [[req_deterministic_simulation]]
// @spec-link [[api_entry_state_access]]
// @spec-link [[specification_accept_run_entry_point]]
// @spec-link [[specification_offer_speed_wait_and_strides]]

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"

	"github.com/kluthen/arch_gm/internal/scenario"
)

// Layer is one of a tick's layers, as the layer hook names it.
type Layer int

// The layers, in the order a tick runs them (MS §6.2, §6.3). LayerAlerts
// is the alert step, reported only on a tick whose alert step evaluates a
// rule; LayerDay is the daily checkpoint, taken once the whole tick has
// run.
const (
	LayerQueue Layer = iota + 1
	LayerFlow
	LayerMinute
	LayerChecks
	LayerAlerts
	LayerDay
)

var layerNames = map[Layer]string{
	LayerQueue: "queue", LayerFlow: "flow", LayerMinute: "minute", LayerChecks: "checks", LayerAlerts: "alerts",
	LayerDay: "day",
}

func (l Layer) String() string {
	if n, ok := layerNames[l]; ok {
		return n
	}
	return fmt.Sprintf("Layer(%d)", int(l))
}

// Options are how a game is built beyond its scenario.
type Options struct {
	// Without lists the indexes, in the scenario's events, of the events
	// left out of the game: a left-out event never fires, and the others
	// keep their ticks. The validator's healthy run leaves out every event,
	// an ablation run one.
	Without []int
	// Accept lists the indexes, in the scenario's events, of the
	// opportunity events whose offers the game accepts as they open, every
	// occurrence of a background one: the validator's accept run
	// (specification_accept_run_entry_point). It is not encoded.
	Accept []int
	// WithoutFailureDraws leaves the parts' drawn failures out: no drawn
	// failure is ever pending, at the start or after a repair; every other
	// draw is unchanged. The validator's healthy run sets it
	// (specification_run_without_drawn_failures). It is not encoded.
	WithoutFailureDraws bool
	// LayerHook, when set, is called at each layer's begin and end, so a
	// caller can time the layers (archgm bench). The simulation itself
	// never reads the clock.
	LayerHook func(layer Layer, begin bool)
}

// Action is a player action, already checked by its caller.
type Action struct {
	Kind   string         // an action's registry name
	Target string         // a box id, an offer id for an action answering an offer, a site or a part id for a hardware action
	Params registry.Block // its checked parameter block
}

// status is the game's status.
type status uint8

// The statuses, numbered as the encoding writes them.
const (
	running status = iota
	ended
)

// box is one box's state and what its scenario fixes.
type box struct {
	id      string
	spec    registry.BoxSpec
	state   registry.BoxState
	gen     int64  // bumped by every state change
	size    string // the size it runs at
	billed  string // the size it is billed at: the new one from a resize's start
	own     bool   // the player's own restart or resize is in progress
	pending int64  // the tick of its pending completion, −1 when none
	backlog float64
	// prof is its component's resource profile (MS v0.5 §11.1).
	prof registry.Profile
	// readings are each sensor's latest readings, sensors in registry
	// order, readings in their observables' order.
	readings []registry.Reading
}

// segment is one customer segment.
type segment struct {
	*customers.Segment
	spec registry.SegmentSpec
	// active is false for a segment declared active: false until it is
	// activated: it has no customers, no call class and no minute.
	active bool
	// activeAtStart is the scenario's active flag.
	activeAtStart bool
	// mix is a journey_mix segment's: its journeys have their own
	// observables.
	mix      bool
	journeys []journey // in file order
	adequacy float64
	// asum is Σ A_s(t) over the minute's ticks, the minute integral of
	// its own activity; activity is the last tick's A_s(t), an output.
	asum     float64
	activity float64
	// badMinutes is the customer-minutes of bad service: per minute whose
	// Apdex was below adequacy, the customers active in it.
	badMinutes float64
	// groups hold an anniversary segment's customers by billing day, paying
	// per plan; nil for a segment billed on the 1st.
	groups *ledger.Groups
	plan   registry.AnniversaryPlan
	// signals is a delayed_signals segment's delay lines and their state,
	// nil under signals none.
	signals *customers.Signals
	// contract holds a contract segment's accounts; nil for any other kind.
	contract *contract
	// wonPush is the customers won from marketing pushes, a part of Won.
	wonPush int64
	// wonOffer is the customers offers brought, a part of Won: an activated
	// segment's initial customers, an account an offer brought once its
	// term has started. Derived from the offers and the accounts, never
	// encoded.
	wonOffer int64
}

// monthlyValue is what one of the segment's customers counts in the MRR:
// its monthly price, or an annual plan's price / 12, rounded down.
func (s *segment) monthlyValue() money.Amount {
	if s.groups != nil {
		return s.plan.MonthlyValue
	}
	return s.spec.PricePerMonth
}

// EventOutcome is an event's outcome so far.
type EventOutcome uint8

// The event outcomes, numbered as the encoding writes them.
const (
	EventNotFired EventOutcome = iota
	EventFiredWithEffect
	EventFiredWithoutEffect
	EventLeftOut
)

var EventOutcomeNames = map[EventOutcome]string{
	EventNotFired: "not_fired", EventFiredWithEffect: "fired_with_effect",
	EventFiredWithoutEffect: "fired_without_effect", EventLeftOut: "left_out",
}

func (o EventOutcome) String() string {
	if n, ok := EventOutcomeNames[o]; ok {
		return n
	}
	return fmt.Sprintf("EventOutcome(%d)", int(o))
}

// event is one scenario event.
type event struct {
	id     string
	kind   string
	impl   registry.EventKind
	target int // the target's index within its kind's list; -1 for none
	params registry.Block
	tick   int64 // drawn once, at New; a background event's first occurrence, -1 without one
	// outcome is the event's own; a background event's is left out or not
	// fired, its firings being its occurrences'.
	outcome EventOutcome
	// background is true for a background event, whose occurrences' ticks,
	// in time order, are drawn at New and never encoded, and whose
	// occurrences each have an outcome
	// (specification_background_occurrences).
	background bool
	occTicks   []int64
	occOutcome []EventOutcome
	// when is a conditional event's condition and progress; its tick is
	// -1 until it is triggered, then the tick it is due
	// (specification_conditional_event_state).
	when *conditional
	// push is a marketing push's parameters, nil for another kind.
	push *registry.Push
	// offer is an opportunity's terms, nil for another kind; accept says
	// the game accepts its offers as they open (Options.Accept).
	offer  *registry.Offer
	accept bool
}

// ObjectiveStatus is an objective's status (MS §11.6).
type ObjectiveStatus uint8

// The objective statuses, numbered as the encoding writes them.
const (
	ObjectivePending ObjectiveStatus = iota
	ObjectiveMet
	ObjectiveFailed
	ObjectiveUnresolved
)

var ObjectiveStatusNames = map[ObjectiveStatus]string{
	ObjectivePending: "pending", ObjectiveMet: "met", ObjectiveFailed: "failed", ObjectiveUnresolved: "unresolved",
}

func (s ObjectiveStatus) String() string {
	if n, ok := ObjectiveStatusNames[s]; ok {
		return n
	}
	return fmt.Sprintf("ObjectiveStatus(%d)", int(s))
}

// objective is one scenario objective, its mode resolved to ticks
// (specification_objective_mode).
type objective struct {
	kind   string
	impl   registry.Objective
	params registry.Block
	mode   registry.ObjectiveMode
	// due is an on objective's tick: the last tick before its instant, or
	// tick 0. A during objective's period is the ticks from first to last,
	// last being the last tick before its to.
	due         int64
	first, last int64
	cash        bool // held during a period on the cash checks' result
	// counter is a kind counting over its period, and since its count at
	// the period's first tick, taken before that tick ran (0 for a period
	// from the start).
	counter registry.ObjectiveCounter
	since   int64
	// seg and acc are a renewal objective's segment and account, by index.
	seg, acc int
	// push is an objective judged over a push's event, by index; its
	// period, first to last, is the push's.
	push   int
	status ObjectiveStatus
}

// sensor is one sensor on every box.
type sensor struct {
	name string
	impl registry.Sensor
	n    int // its observables
}

// pathStep is one step of a journey's call tree: a box by its scenario
// index, and the step that calls it.
type pathStep struct {
	box   int
	cpu   float64 // seconds per call
	calls float64
	// caller is the index on the path of the step that calls it, −1 for
	// the first; back marks a back edge, its box placed at or before its
	// caller's in the boxes' order (layout_index.go).
	caller int
	back   bool
	// The step's costs beyond CPU (MS v0.5 §11.2): its disk operations and
	// their size, the memory a call holds when the step gives it (ownMem),
	// and the data a call admitted adds, in KB.
	ioOps, ioKB float64
	memMB       float64
	ownMem      bool
	writesKB    float64
}

// Failure is one failure of the game's final tick: bankruptcy, or an
// objective's failure, named by its index in the scenario's objectives.
type Failure struct {
	Bankrupt  bool
	Objective int // when not Bankrupt
}

// String is the failure as a result's reason writes it: bankrupt, or
// objective_failed:<index>.
func (f Failure) String() string {
	if f.Bankrupt {
		return "bankrupt"
	}
	return fmt.Sprintf("objective_failed:%d", f.Objective)
}

// Checkpoint is a daily checkpoint: the tick the game is at once a UTC
// day's last tick has run, and the state hash then.
type Checkpoint struct {
	Tick int64
	Hash string
}

// Game is one game. It is not safe for concurrent use.
type Game struct {
	sc    *scenario.Scenario
	set   *registry.Set
	hook  func(Layer, bool)
	clock clock

	tick   int64 // the tick the game is at, and the one being processed
	status status
	// lostMarked tells that some class of the flow's input carries a lost
	// share, which marking resets once nothing is lost.
	lostMarked bool

	boxes   []box
	boxByID map[string]int // lookup only, never iterated
	sizes   map[string]*scenario.Size
	// disk is the boxes' disks: their I/O queues' backlogs, the data they
	// hold and cloud object storage's month (disk.go).
	disk diskState
	// dur is the backups: policies, copies and the transfer sequence
	// number (durability.go).
	dur     durabilityState
	sensors []sensor
	// hwObservables are the hardware sensors' observables, sensors in
	// registry order (known.go).
	hwObservables []hwObservable

	segments []segment
	// reputation is the company's reputation (MS v0.3 §7.4), kept in every
	// game; only bass segments read it.
	reputation *customers.Reputation
	// social is the company's mentions and its last spike, nil without a
	// delayed_signals segment.
	social *customers.Social
	// pushes are the running marketing pushes, in start order
	// (specification_marketing_push_state); pushNotices says the scenario
	// can start one, so customers_won gives its source.
	pushes      []push
	pushNotices bool
	// pushLost are the prospects not won of the pushes the objectives name
	// (specification_push_prospects_lost_count), in event order.
	pushLost []pushLost
	// offers are the offers that have opened, in opening order
	// (specification_offer_state); offerOpened says one opened in the tick
	// being processed, which is not state.
	offers      []offer
	offerOpened bool
	// avail is the scenario layer of availability, game state
	// (specification_availability_state).
	avail availability
	// hw is the game's hardware (hardware.go), nil without a hardware
	// block; hwNext is its earliest pending instant, −1 for none: the one
	// comparison a quiet tick makes. Derived, never encoded.
	hw     *hardwareState
	hwNext int64

	// The flow's input, laid out from the active segments' journeys
	// (layoutFlow), and its outputs, one per journey of in. meterOrder is
	// the boxes' order for their minute sums: the server before the
	// database; order is the boxes' order the flow indexes them in, callers
	// before callees (layout_index.go); inBox is each box's index in
	// in.Boxes, −1 when no journey reaches it; boxAt is where its own
	// fields are in outs; backs are the input's back-edge classes.
	in         flow.Input
	outs       []flow.Output
	meterOrder []int
	order      []int
	inBox      []int
	boxAt      []boxRef
	backs      []backRef
	// gates says a journey of the scenario requires another (gates.go).
	gates bool
	// workloads are the scenario's workloads, in file order, and
	// thirdParties its third parties (workloads.go).
	workloads    []workload
	thirdParties []thirdParty
	// segByID is each segment's index by id, for the workload drivers;
	// nil without a workload.
	segByID map[string]int
	// boxMinute is each box's sums over the minute's ticks it was up, by
	// scenario index: state.
	boxMinute []flow.BoxMinute

	// The observables (specification_observable_names), and what the
	// last tick and the last minute left for the omniscient ones: outputs,
	// not state.
	observables []observable
	obsByName   map[string]int // lookup only, never iterated
	flowRan     bool           // a tick has run since the game was built
	minuteRan   bool           // a minute has ended since the game was built

	ledger      *ledger.Ledger
	nextBilling int64
	expenses    []ledger.ExpenseLine // the first_of_month lines, in file order
	payroll     []ledger.ExpenseLine // the last_working_day lines, in file order
	// addedExpenses are the lines offers added, in acceptance order: the
	// view lists them after the scenario's. Derived from the offers, never
	// encoded.
	addedExpenses []scenario.Expense
	// dayCash says the scenario has day-level cash, so the game has a daily
	// batch, due at nextBatch (specification_daily_batch_queue_entry).
	dayCash   bool
	nextBatch int64
	// cash is what the cash checks found in the tick being processed.
	cash tickCash
	// renewals are the renewals decided in the tick being processed, which
	// the renewal objectives are judged on.
	renewals []decidedRenewal
	// nextContract is the tick the contract step is next due at, −1 for
	// none: derived from the accounts (planContract), never encoded.
	nextContract int64
	// invoices are the contract invoices issued and not yet paid, the
	// receivables (specification_contract_invoices_state).
	invoices ledger.Open

	events     []event
	objectives []objective
	failures   []Failure // the final tick's, once the game has ended

	actions     []queuedAction // queued for the tick the game is at
	queue       []entry        // reused by the queue phase
	outbox      []Notice
	checkpoints []Checkpoint

	rules       []alertRule // in the order they were set
	alertOutbox []AlertChange
	enc         encoder
	// optional are the optional sections of the state encoding the game
	// has, in registration order, fixed by its scenario at New.
	optional []*optionalSection

	// reads are what the validator reads of a run and the state does not
	// hold (validator_reads.go): never encoded, never restored.
	reads validatorReads

	err error // the error that made the game unusable
}

// queuedAction is a player action: a box action resolved against the
// registries, or an alert action with its checked condition.
type queuedAction struct {
	Action
	impl  registry.Action
	route queuedRoute
	// target is, by route: a box's index (routeBox); the index of the
	// offer an answer targets (routeOffer); a hardware action's target's
	// index within targetKind's list (routeHardware). A policy action's
	// target is the policy's id, in Action.Target, and an alert's is
	// unused.
	target     int
	targetKind registry.TargetKind // routeHardware only

	alertAction AlertAction // routeAlert only
	cond        Condition   // an alert_set's
}

// queuedRoute is what a queued action acts on: the registry's four routes,
// and the alert, the simulation's own.
type queuedRoute uint8

const (
	routeBox queuedRoute = iota
	routeOffer
	routePolicy
	routeHardware
	routeAlert
)

// New builds the state at tick 0 from a checked scenario and the registry
// set it was checked against: the boxes in scenario order, each up at its
// size; the segments with their trait models; the ledger; each event's
// tick, drawn once through its timing; the objectives; and the
// game_started notice; then tick 0's start-time work (opening), so that
// its notices are journaled with game_started, before any player joins. A
// scenario the v0.1 engine cannot play (outside the topology rule, beyond
// 366 days) is an error.
func New(s *scenario.Scenario, set *registry.Set, opt Options) (*Game, error) {
	g, err := build(s, set, opt)
	if err != nil {
		return nil, err
	}
	g.opening()
	g.keepKnown()
	return g, nil
}

// build is New without tick 0's start-time work: the state a restore
// overwrites.
func build(s *scenario.Scenario, set *registry.Set, opt Options) (*Game, error) {
	c, err := newClock(s.Start, s.End)
	if err != nil {
		return nil, err
	}
	g := &Game{sc: s, set: set, hook: opt.LayerHook, clock: c, boxByID: map[string]int{}, sizes: map[string]*scenario.Size{}}
	for i := range s.Catalogue.Sizes {
		g.sizes[s.Catalogue.Sizes[i].ID] = &s.Catalogue.Sizes[i]
	}
	if err := g.buildSensors(); err != nil {
		return nil, err
	}
	if err := g.buildBoxes(); err != nil {
		return nil, err
	}
	if err := g.buildHardware(opt.WithoutFailureDraws); err != nil {
		return nil, err
	}
	g.buildAvailability()
	if err := g.buildSegments(); err != nil {
		return nil, err
	}
	if err := g.buildWorkloads(); err != nil {
		return nil, err
	}
	g.buildOrder()
	g.buildReach()
	g.buildReputation()
	g.planContract()
	g.buildMeterOrder()
	g.buildDisk()
	g.buildDurability()
	g.layoutFlow()
	if err := g.buildObjectives(); err != nil {
		return nil, err
	}
	g.buildLedger()
	g.buildInvoices()
	if err := g.buildEvents(opt.Without, opt.Accept); err != nil {
		return nil, err
	}
	g.buildPushLost()
	g.buildObservables()
	if err := g.buildConditionals(); err != nil {
		return nil, err
	}
	g.buildOptional()
	g.pushNotices = hasPushes(s)
	g.started()
	return g, nil
}

func (g *Game) buildSensors() error {
	for _, e := range g.set.Sensors.Entries() {
		if e.Impl == nil {
			return fmt.Errorf("sim: sensor %q has no implementation", e.Name)
		}
		if hs, ok := e.Impl.(registry.HardwareSensor); ok {
			// A hardware sensor grants nothing on a box: its observables
			// are its targets' (buildObservables).
			for _, o := range hs.HardwareObservables() {
				g.hwObservables = append(g.hwObservables, hwObservable{sensor: hs, grant: e.Name, name: o.Name, on: o.On})
			}
			continue
		}
		g.sensors = append(g.sensors, sensor{name: e.Name, impl: e.Impl, n: len(e.Impl.Observables())})
	}
	return nil
}

func (g *Game) readingsPerBox() int {
	n := 0
	for _, s := range g.sensors {
		n += s.n
	}
	return n
}

func (g *Game) buildBoxes() error {
	for i, b := range g.sc.Architecture.Boxes {
		comp, err := g.set.Components.Lookup(b.Kind)
		if err != nil {
			return fmt.Errorf("sim: box %s: %w", b.ID, err)
		}
		if _, ok := g.sizes[b.Size]; !ok {
			return fmt.Errorf("sim: box %s: unknown size %q", b.ID, b.Size)
		}
		g.boxByID[b.ID] = i
		g.boxes = append(g.boxes, box{
			id: b.ID, spec: comp.Impl.Box(b.Params), prof: comp.Impl.Profile(), state: registry.BoxUp,
			size: b.Size, billed: b.Size, pending: -1,
			readings: make([]registry.Reading, g.readingsPerBox()),
		})
	}
	return nil
}

// buildSegments builds the segments in scenario order, each with its trait
// models and its journeys. A segment declared active: false starts with
// no customers: it has them once activated.
func (g *Game) buildSegments() error {
	if n := len(g.sc.Customers.Segments); n < 1 || n > scenario.MaxSegments {
		return fmt.Errorf("sim: %d segments: this engine plays 1 to %d", n, scenario.MaxSegments)
	}
	for _, sg := range g.sc.Customers.Segments {
		kind, err := g.set.SegmentKinds.Lookup(sg.Kind)
		if err != nil {
			return fmt.Errorf("sim: segment %s: %w", sg.ID, err)
		}
		seg := segment{spec: kind.Impl.Segment(sg.Params), active: sg.Active}
		var m customers.Models
		var journeys []registry.Journey
		var anniversary bool
		var renewal customers.Renewal
		accounts, isContract := kind.Impl.(registry.AccountKind)
		if isContract {
			// Accounts leave only at renewal and join only through offers.
			m.Churn, m.Acquisition = customers.NoChurn{}, customers.NoAcquisition{}
		}
		for _, tr := range sg.Traits {
			e, err := g.set.TraitModel(sg.Kind, tr.Trait, tr.Model)
			if err != nil {
				return fmt.Errorf("sim: segment %s: %w", sg.ID, err)
			}
			switch impl := e.Impl.(type) {
			case registry.ActivityModel:
				m.Activity = impl.Activity(tr.Params)
			case registry.JourneyModel:
				journeys = impl.Journeys(tr.Params)
				seg.mix = tr.Model == modelJourneyMix
			case registry.SatisfactionModel:
				m.Satisfaction, seg.adequacy = impl.Satisfaction(tr.Params)
			case registry.ChurnModel:
				m.Churn = impl.Churn(tr.Params)
			case registry.AcquisitionModel:
				m.Acquisition = impl.Acquisition(tr.Params)
			case registry.AnniversaryModel:
				seg.plan, anniversary = impl.Anniversary(tr.Params, seg.spec.PricePerMonth), true
			case registry.BillingModel:
				// the monthly calendar is the ledger's
			case registry.DelayedSignalsModel:
				seg.signals = customers.NewSignals(impl.DelayedSignals(tr.Params))
				if g.social == nil {
					g.social = customers.NewSocial()
				}
			case registry.RenewalModel:
				renewal = impl.Renewal(tr.Params)
			case registry.SignalsModel:
				// none raises nothing
			default:
				return fmt.Errorf("sim: segment %s: trait model %q implements no trait interface", sg.ID, tr.Model)
			}
		}
		if m.Activity == nil || m.Satisfaction == nil || m.Churn == nil || m.Acquisition == nil || journeys == nil ||
			isContract != (renewal != nil) {
			return fmt.Errorf("sim: segment %s: a trait without a model", sg.ID)
		}
		if err := g.buildJourneys(&seg, sg.ID, journeys); err != nil {
			return err
		}
		initial := seg.spec.InitialCustomers
		if !seg.active {
			initial = 0
		}
		seg.Segment = customers.New(sg.ID, initial, seg.spec.UTCOffset, m)
		seg.activeAtStart = seg.active
		if anniversary {
			seg.groups = ledger.NewGroups(seg.plan.Yearly, g.sc.Start, initial)
		}
		if isContract {
			g.buildContract(&seg, sg.ID, accounts, sg.Params, renewal)
			seg.figures()
			seg.contract.startCustomers, seg.contract.startMRR = seg.Customers, seg.contract.mrr
		}
		g.segments = append(g.segments, seg)
	}
	return nil
}

// modelJourneyMix is the journey model whose journeys have their own
// observables (MS v0.3 §6.2).
const modelJourneyMix = "journey_mix"

func (g *Game) buildObjectives() error {
	for i, o := range g.sc.Objectives {
		ob, err := g.newObjective(o)
		if err != nil {
			return fmt.Errorf("sim: objective %d: %w", i, err)
		}
		g.objectives = append(g.objectives, ob)
	}
	return nil
}

// newObjective is a scenario objective, or one an offer adds, as the game
// judges it.
func (g *Game) newObjective(o scenario.Objective) (objective, error) {
	e, err := g.set.Objectives.Lookup(o.Kind)
	if err != nil {
		return objective{}, err
	}
	ob := objective{kind: o.Kind, impl: e.Impl, params: o.Params, mode: o.Mode.Mode}
	ob.counter, _ = e.Impl.(registry.ObjectiveCounter)
	switch o.Mode.Mode {
	case registry.ModeOn:
		ob.due = max(g.clock.ticksTo(o.Mode.On)-1, 0)
	case registry.ModeDuring:
		// A period from the start to the start, judged on tick 0.
		ob.first = g.clock.ticksTo(o.Mode.From)
		ob.last = max(g.clock.ticksTo(o.Mode.To)-1, ob.first)
		_, ob.cash = e.Impl.CashFloor(o.Params)
	case registry.ModeWholeGame:
	case registry.ModeRenewal:
		var ok bool
		if ob.seg, ob.acc, ok = g.accountIndex(o.Params[paramSegment].Text, o.Params[paramAccount].Text); !ok {
			return objective{}, fmt.Errorf("no account %q in segment %q", o.Params[paramAccount].Text, o.Params[paramSegment].Text)
		}
	case registry.ModePush:
		var ok bool
		if ob.push, ok = g.eventIndex(o.Params[paramPush].Text); !ok {
			return objective{}, fmt.Errorf("no event %q", o.Params[paramPush].Text)
		}
		if g.events != nil {
			// An offer's objective: the events have their ticks.
			g.pushPeriod(&ob)
		}
	default:
		return objective{}, fmt.Errorf("mode %v", o.Mode.Mode)
	}
	return ob, nil
}

func (g *Game) buildLedger() {
	ids := make([]string, len(g.boxes))
	var owned []bool // a box on a site is owned hardware, never metered
	for i, b := range g.boxes {
		ids[i] = b.id
		if g.sc.Architecture.Boxes[i].Site != "" {
			if owned == nil {
				owned = make([]bool, len(g.boxes))
			}
			owned[i] = true
		}
	}
	prices := make(map[string]money.Amount, len(g.sizes))
	for _, z := range g.sc.Catalogue.Sizes {
		prices[z.ID] = z.PricePerMonth
	}
	var floors []ledger.CashObjective
	for i, o := range g.objectives {
		if amount, ok := o.impl.CashFloor(o.params); ok && o.cash {
			floors = append(floors, ledger.CashObjective{Index: i, Amount: amount})
		}
	}
	g.ledger = ledger.New(ledger.Config{
		Start: g.sc.Start, StartingCash: g.sc.Economy.StartingCash, Overdraft: g.sc.Economy.Overdraft,
		Boxes: ids, Owned: owned, SizePrices: prices, CashObjectives: floors,
	})
	g.nextBilling = g.ledger.NextBilling(0)
	for _, e := range g.sc.Economy.RecurringExpenses {
		line := ledger.ExpenseLine{ID: e.ID, Label: e.Label, Amount: e.Amount}
		if e.Due == scenario.DueLastWorkingDay {
			g.payroll = append(g.payroll, line)
		} else {
			g.expenses = append(g.expenses, line)
		}
	}
	g.dayCash = g.sc.DayLevelCash()
	g.nextBatch = -1
	if g.dayCash {
		g.nextBatch = g.ledger.NextDay(0)
	}
}

// buildEvents sets each event's ticks through its timing, each drawing
// from its own stream, left-out events included, so leaving one out shifts
// no other, and resolves its target by its kind
// (specification_event_target_kind).
func (g *Game) buildEvents(without, accept []int) error {
	for _, ev := range g.sc.Events {
		kind, err := g.set.EventKinds.Lookup(ev.Kind)
		if err != nil {
			return fmt.Errorf("sim: event %s: %w", ev.ID, err)
		}
		timing, err := g.set.EventTimings.Lookup(ev.Timing.Kind)
		if err != nil {
			return fmt.Errorf("sim: event %s: %w", ev.ID, err)
		}
		target, err := g.eventTarget(kind.Impl.Target(), ev)
		if err != nil {
			return err
		}
		e := event{id: ev.ID, kind: ev.Kind, impl: kind.Impl, target: target, params: ev.Params, tick: -1}
		if pk, ok := kind.Impl.(registry.PushKind); ok {
			p := pk.Push(ev.Params)
			e.push = &p
		}
		if ok, isOffer := kind.Impl.(registry.OfferKind); isOffer {
			o := ok.Offer(ev.Params)
			e.offer = &o
		}
		ticks := timing.Impl.Ticks(scenario.TimingInputOf(g.sc, ev))
		switch ev.Timing.Kind {
		case scenario.TimingWhen:
			e.when = newConditional(ev)
		case scenario.TimingBackground:
			e.background, e.occTicks = true, ticks
			e.occOutcome = make([]EventOutcome, len(ticks))
			if len(ticks) > 0 {
				e.tick = ticks[0]
			}
		default:
			if len(ticks) != 1 {
				return fmt.Errorf("sim: event %s: its %s timing gives %d ticks, not one", ev.ID, ev.Timing.Kind, len(ticks))
			}
			e.tick = ticks[0]
		}
		g.events = append(g.events, e)
	}
	g.dur.broken = g.brokenEvents()
	for _, i := range without {
		if i < 0 || i >= len(g.events) {
			return fmt.Errorf("sim: Without: no event at index %d", i)
		}
		e := &g.events[i]
		e.outcome = EventLeftOut
		for n := range e.occOutcome {
			e.occOutcome[n] = EventLeftOut
		}
	}
	for _, i := range accept {
		if i < 0 || i >= len(g.events) || g.events[i].offer == nil {
			return fmt.Errorf("sim: Accept: no opportunity event at index %d", i)
		}
		g.events[i].accept = true
	}
	return nil
}

// eventTarget is the index of an event's target within its kind's list: a
// box's among the boxes, a segment's among the segments, a part's in the
// part list, a site's among the sites, -1 for a kind acting on nothing.
func (g *Game) eventTarget(k registry.TargetKind, ev scenario.Event) (int, error) {
	switch k {
	case registry.TargetBox:
		if i, ok := g.boxByID[ev.Target]; ok {
			return i, nil
		}
	case registry.TargetSegment:
		for i := range g.segments {
			if g.segments[i].ID == ev.Target {
				return i, nil
			}
		}
	case registry.TargetPart:
		if g.hw != nil {
			if i, ok := g.hw.partByID[ev.Target]; ok {
				return i, nil
			}
		}
	case registry.TargetSite:
		if k, ok := g.siteIndex(ev.Target); ok {
			return k, nil
		}
	case registry.TargetData, registry.TargetBackup:
		if i, ok := g.lossTarget(k, ev.Target); ok {
			return i, nil
		}
	case registry.TargetNone:
		return -1, nil
	}
	return 0, fmt.Errorf("sim: event %s: unknown target %s %q", ev.ID, k, ev.Target)
}

// backgroundSection is the background events' optional state section: for
// each background event, in file order, one outcome byte per drawn
// occurrence, in time order, without a length, the count being fixed at
// load (specification_background_occurrences).
var backgroundSection = &optionalSection{
	name: "background_occurrences",
	present: func(s *scenario.Scenario) bool {
		return slices.ContainsFunc(s.Events, func(e scenario.Event) bool { return e.Timing.Kind == scenario.TimingBackground })
	},
	encode: func(g *Game, e *encoder) {
		for i := range g.events {
			for _, o := range g.events[i].occOutcome {
				e.byte(uint8(o))
			}
		}
	},
	decode: func(g *Game, d *decoder) {
		for i := range g.events {
			ev := &g.events[i]
			for n := range ev.occOutcome {
				ev.occOutcome[n] = EventOutcome(d.enum(uint8(EventLeftOut)+1, "background occurrence outcome"))
				if d.err == nil && (ev.occOutcome[n] == EventLeftOut) != (ev.outcome == EventLeftOut) {
					d.fail("event %s: occurrence %d is %s, and the event %s", ev.id, n+1, ev.occOutcome[n], ev.outcome)
				}
			}
		}
	},
}

// sizeOf is a size of the catalogue, read in place (a copy of it costs
// more than the read); an unknown id is a bug.
func (g *Game) sizeOf(id string) *scenario.Size {
	z, ok := g.sizes[id]
	if !ok {
		panic(fmt.Sprintf("sim: unknown size %q", id))
	}
	return z
}

// Tick is the tick the game is at: ticks 0 … Tick−1 have been processed.
// While a tick runs, it is the tick being processed.
func (g *Game) Tick() int64 { return g.tick }

// Now is the game's current time, start + Tick seconds.
func (g *Game) Now() time.Time { return g.clock.instant(g.tick) }

// EndTick is the tick of the scenario's end: the last tick processed is
// EndTick − 1.
func (g *Game) EndTick() int64 { return g.clock.endTick }

// Ended reports whether the game has ended.
func (g *Game) Ended() bool { return g.status == ended }

// CashChecked reports whether the last tick run ran its cash checks: its
// batch booked entries, or an entry was booked outside a batch in it. The
// cash objectives are judged after such a tick (MS v0.3 §9.1). It is
// false before a tick has run in this process: what the cash checks found
// is not game state.
func (g *Game) CashChecked() bool { return g.cash.checked }

// NextCashBatch is the tick the next cash batch is due at: the daily batch
// with day-level cash, else the month's billing.
func (g *Game) NextCashBatch() int64 {
	if g.dayCash {
		return g.nextBatch
	}
	return g.nextBilling
}

// NextCashCheck is the tick the cash checks next run at, as far as the
// state and the queued answers tell: the earlier of the next cash batch and
// the tick the queued answers apply at, when one of them accepts an offer
// with a cash effect, whose payment runs them then (spec D245).
func (g *Game) NextCashCheck() int64 {
	next := g.NextCashBatch()
	for _, a := range g.actions {
		if a.route == routeOffer && a.impl.(registry.OfferAction).Accepts() && g.hasCashEffect(a.target) {
			return min(next, g.tick)
		}
	}
	return next
}

// hasCashEffect reports whether offer k has a cash effect.
func (g *Game) hasCashEffect(k int) bool {
	return slices.ContainsFunc(g.terms(&g.offers[k]).Effects, func(ev registry.EffectValue) bool { return ev.Kind == effectCash })
}

// Checkpoints lists the daily checkpoints recorded so far, in order.
func (g *Game) Checkpoints() []Checkpoint {
	return append([]Checkpoint(nil), g.checkpoints...)
}

// LedgerEntries is a copy of the ledger journal's entries booked at or
// after tick since, in booking order: the session's ledger journal, which
// is game state and so is read here rather than kept beside the game.
//
// @spec-link [[api_game_reads]]
func (g *Game) LedgerEntries(since int64) []ledger.Entry {
	entries := g.ledger.Journal().Entries(0)
	// the first entry booked at or after since: the journal is in tick order
	i, _ := slices.BinarySearchFunc(entries, since, func(e ledger.Entry, t int64) int { return cmp.Compare(e.Tick, t) })
	return slices.Clip(entries[i:])
}
