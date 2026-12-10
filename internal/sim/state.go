package sim

// @spec-link [[module_simulation]]
// @spec-link [[req_deterministic_simulation]]
// @spec-link [[api_entry_state_access]]

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/rng"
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
	// LayerHook, when set, is called at each layer's begin and end, so a
	// caller can time the layers (archgm bench). The simulation itself
	// never reads the clock.
	LayerHook func(layer Layer, begin bool)
}

// Action is a player action, already checked by its caller.
type Action struct {
	Kind   string         // an action's registry name
	Target string         // a box id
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
	// readings are each sensor's latest readings, sensors in registry
	// order, readings in their observables' order.
	readings []registry.Reading
}

// segment is one customer segment.
type segment struct {
	*customers.Segment
	spec     registry.SegmentSpec
	journey  registry.Journey
	adequacy float64
	// badMinutes is the customer-minutes of bad service: per minute whose
	// Apdex was below adequacy, the customers active in it.
	badMinutes float64
	// groups hold an anniversary segment's customers by billing day, paying
	// per plan; nil for a segment billed on the 1st.
	groups *ledger.Groups
	plan   registry.AnniversaryPlan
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
	id      string
	kind    string
	impl    registry.EventKind
	target  int
	params  registry.Block
	tick    int64 // drawn once, at New
	outcome EventOutcome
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

// objective is one scenario objective.
type objective struct {
	kind   string
	impl   registry.Objective
	params registry.Block
	due    int64 // the tick it is judged on by date, when dated
	dated  bool
	status ObjectiveStatus
}

// sensor is one sensor on every box.
type sensor struct {
	name string
	impl registry.Sensor
	n    int // its observables
}

// pathStep is one step of the journey's path.
type pathStep struct {
	box   int
	cpu   float64 // seconds per call
	calls float64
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

	boxes   []box
	boxByID map[string]int // lookup only, never iterated
	sizes   map[string]scenario.Size
	sensors []sensor

	segments []segment
	path     []pathStep
	stepOf   []int // per box, its step on the path, −1 when none

	in     flow.Input
	outs   []flow.Output // one per journey of in; the single journey's is out
	out    flow.Output
	minute flow.Minute

	// The observables (specification_observable_names), and what the
	// last tick and the last minute left for the omniscient ones: outputs,
	// not state.
	observables []observable
	obsByName   map[string]int // lookup only, never iterated
	flowRan     bool           // a tick has run since the game was built
	lastMinute  lastMinute

	ledger      *ledger.Ledger
	nextBilling int64
	expenses    []ledger.ExpenseLine // the first_of_month lines, in file order
	payroll     []ledger.ExpenseLine // the last_working_day lines, in file order
	// dayCash says the scenario has day-level cash, so the game has a daily
	// batch, due at nextBatch (specification_daily_batch_queue_entry).
	dayCash   bool
	nextBatch int64
	// cash is what the cash checks found in the tick being processed.
	cash tickCash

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

	err error // the error that made the game unusable
}

// queuedAction is a player action: a box action resolved against the
// registries, or an alert action with its checked condition.
type queuedAction struct {
	Action
	impl registry.Action
	box  int

	alert       bool
	alertAction AlertAction
	cond        Condition // an alert_set's
}

// New builds the state at tick 0 from a checked scenario and the registry
// set it was checked against: the boxes in scenario order, each up at its
// size; the segments with their trait models; the ledger; each event's
// tick, drawn once through its timing; the objectives; and the
// game_started notice. A scenario the v0.1 engine cannot play (outside the
// topology rule, beyond 366 days) is an error.
func New(s *scenario.Scenario, set *registry.Set, opt Options) (*Game, error) {
	c, err := newClock(s.Start, s.End)
	if err != nil {
		return nil, err
	}
	g := &Game{sc: s, set: set, hook: opt.LayerHook, clock: c, boxByID: map[string]int{}, sizes: map[string]scenario.Size{}}
	for _, z := range s.Catalogue.Sizes {
		g.sizes[z.ID] = z
	}
	if err := g.buildSensors(); err != nil {
		return nil, err
	}
	if err := g.buildBoxes(); err != nil {
		return nil, err
	}
	if err := g.buildSegments(); err != nil {
		return nil, err
	}
	if err := g.buildPath(); err != nil {
		return nil, err
	}
	if err := g.buildObjectives(); err != nil {
		return nil, err
	}
	g.buildLedger()
	if err := g.buildEvents(opt.Without); err != nil {
		return nil, err
	}
	g.buildObservables()
	g.buildOptional()
	g.started()
	return g, nil
}

func (g *Game) buildSensors() error {
	for _, e := range g.set.Sensors.Entries() {
		if e.Impl == nil {
			return fmt.Errorf("sim: sensor %q has no implementation", e.Name)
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
			id: b.ID, spec: comp.Impl.Box(b.Params), state: registry.BoxUp,
			size: b.Size, billed: b.Size, pending: -1,
			readings: make([]registry.Reading, g.readingsPerBox()),
		})
	}
	return nil
}

func (g *Game) buildSegments() error {
	if len(g.sc.Customers.Segments) != 1 {
		return fmt.Errorf("sim: %d segments: the v0.1 engine plays exactly one", len(g.sc.Customers.Segments))
	}
	for _, sg := range g.sc.Customers.Segments {
		kind, err := g.set.SegmentKinds.Lookup(sg.Kind)
		if err != nil {
			return fmt.Errorf("sim: segment %s: %w", sg.ID, err)
		}
		seg := segment{spec: kind.Impl.Segment(sg.Params)}
		var m customers.Models
		var haveJourney, anniversary bool
		for _, tr := range sg.Traits {
			e, err := g.set.TraitModel(sg.Kind, tr.Trait, tr.Model)
			if err != nil {
				return fmt.Errorf("sim: segment %s: %w", sg.ID, err)
			}
			switch impl := e.Impl.(type) {
			case registry.ActivityModel:
				m.Activity = impl.Activity(tr.Params)
			case registry.JourneyModel:
				seg.journey, haveJourney = impl.Journeys(tr.Params)[0], true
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
			case registry.SignalsModel:
				// none raises nothing
			default:
				return fmt.Errorf("sim: segment %s: trait model %q implements no trait interface", sg.ID, tr.Model)
			}
		}
		if m.Activity == nil || m.Satisfaction == nil || m.Churn == nil || m.Acquisition == nil || !haveJourney {
			return fmt.Errorf("sim: segment %s: a trait without a model", sg.ID)
		}
		seg.Segment = customers.New(sg.ID, seg.spec.InitialCustomers, seg.spec.UTCOffset, m)
		if anniversary {
			seg.groups = ledger.NewGroups(seg.plan.Yearly, g.sc.Start, seg.spec.InitialCustomers)
		}
		g.segments = append(g.segments, seg)
	}
	return nil
}

// buildPath builds the flow's path from the segment's journey; its step
// order is fixed for the whole game, so the minute integrals' per-step
// sums always belong to the same box.
func (g *Game) buildPath() error {
	j := g.segments[0].journey
	g.stepOf = make([]int, len(g.boxes))
	for i := range g.stepOf {
		g.stepOf[i] = -1
	}
	for i, st := range j.Steps {
		b, ok := g.boxByID[st.Box]
		if !ok {
			return fmt.Errorf("sim: journey step %d: unknown box %q", i+1, st.Box)
		}
		if g.stepOf[b] >= 0 {
			return fmt.Errorf("sim: journey step %d: box %s is already on the path", i+1, st.Box)
		}
		g.stepOf[b] = i
		calls := float64(st.Calls)
		if i == 0 {
			calls = 1
		}
		g.path = append(g.path, pathStep{box: b, cpu: st.CPUms / 1000, calls: calls})
	}
	if len(g.path) == 0 {
		return errors.New("sim: the journey has no step")
	}
	g.in.Boxes = make([]flow.Box, len(g.path))
	g.in.Journeys = []flow.Journey{{
		ApdexT:  j.ApdexT.Seconds(),
		Timeout: j.Timeout.Seconds(),
		Path:    make([]flow.Class, len(g.path)),
	}}
	g.out.Boxes = make([]flow.BoxOutput, len(g.path))
	g.outs = []flow.Output{{Boxes: g.out.Boxes}}
	g.minute.Boxes = make([]flow.BoxMinute, len(g.path))
	return nil
}

func (g *Game) buildObjectives() error {
	for i, o := range g.sc.Objectives {
		e, err := g.set.Objectives.Lookup(o.Kind)
		if err != nil {
			return fmt.Errorf("sim: objective %d: %w", i, err)
		}
		due, dated := e.Impl.Due(g.sc.Start, g.sc.End, o.Params)
		g.objectives = append(g.objectives, objective{kind: o.Kind, impl: e.Impl, params: o.Params, due: due, dated: dated})
	}
	return nil
}

func (g *Game) buildLedger() {
	ids := make([]string, len(g.boxes))
	for i, b := range g.boxes {
		ids[i] = b.id
	}
	prices := make(map[string]money.Amount, len(g.sizes))
	for _, z := range g.sc.Catalogue.Sizes {
		prices[z.ID] = z.PricePerMonth
	}
	var floors []ledger.CashObjective
	for i, o := range g.objectives {
		if amount, ok := o.impl.CashFloor(o.params); ok {
			floors = append(floors, ledger.CashObjective{Index: i, Amount: amount})
		}
	}
	g.ledger = ledger.New(ledger.Config{
		Start: g.sc.Start, StartingCash: g.sc.Economy.StartingCash, Overdraft: g.sc.Economy.Overdraft,
		Boxes: ids, SizePrices: prices, CashObjectives: floors,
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

// buildEvents draws each event's tick from its own stream, left-out events
// included, so leaving one out shifts no other.
func (g *Game) buildEvents(without []int) error {
	for _, ev := range g.sc.Events {
		kind, err := g.set.EventKinds.Lookup(ev.Kind)
		if err != nil {
			return fmt.Errorf("sim: event %s: %w", ev.ID, err)
		}
		timing, err := g.set.EventTimings.Lookup(ev.Timing.Kind)
		if err != nil {
			return fmt.Errorf("sim: event %s: %w", ev.ID, err)
		}
		target, ok := g.boxByID[ev.Target]
		if !ok {
			return fmt.Errorf("sim: event %s: unknown target box %q", ev.ID, ev.Target)
		}
		stream := rng.New(uint64(g.sc.Seed), "event:"+ev.ID)
		tick := timing.Impl.Tick(g.sc.Start, ev.Timing.At, ev.Timing.Window.From, ev.Timing.Window.To, stream)
		g.events = append(g.events, event{id: ev.ID, kind: ev.Kind, impl: kind.Impl, target: target, params: ev.Params, tick: tick})
	}
	for _, i := range without {
		if i < 0 || i >= len(g.events) {
			return fmt.Errorf("sim: Without: no event at index %d", i)
		}
		g.events[i].outcome = EventLeftOut
	}
	return nil
}

// sizeOf is a size of the catalogue; an unknown id is a bug.
func (g *Game) sizeOf(id string) scenario.Size {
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
