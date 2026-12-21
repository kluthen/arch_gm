package sim

// @spec-link [[module_simulation]]
// @spec-link [[specification_event_target_kind]]
// @spec-link [[req_deterministic_simulation]]
// @spec-link [[api_entry_state_access]]
// @spec-link [[specification_accept_run_entry_point]]
// @spec-link [[specification_offer_speed_wait_and_strides]]

import (
	"fmt"
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/sim/monitoring"

	"github.com/kluthen/arch_gm/internal/sim/durability"
	"github.com/kluthen/arch_gm/internal/sim/market"
	"github.com/kluthen/arch_gm/internal/sim/site"
	"github.com/kluthen/arch_gm/internal/sim/traffic"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/books"
	"github.com/kluthen/arch_gm/internal/sim/boxes"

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

// The flow plan's types, as traffic names them: a call tree's step and
// the handles the sources hold.
type (
	pathStep = traffic.PathStep
	handle   = traffic.Handle
)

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

	// The subsystems (subsystems.go): the extracted ones named fields (the
	// boxes: fleet.go; the site hardware: sim/site; the books:
	// books.go; the market: market.go; monitoring: monitoring.go), the
	// others embedded, their fields promoted.
	fleet    boxes.Fleet
	hardware site.Hardware
	durabilityState
	market market.Market
	books  books.Books
	flowPlan
	monitoring monitoring.Monitoring

	// The coordinator's own types (MS §10.4): the events' schedule
	// (schedule.go), the objectives (objectives.go) and the availability,
	// game state (availability.go). Their reads from outside sim are
	// embedded with the packages' views.
	schedule     schedule
	objectives   objectives
	availability availability

	failures []Failure // the final tick's, once the game has ended

	actions     []queuedAction // queued for the tick the game is at
	queue       []entry        // reused by the queue phase
	outbox      noticeOutbox
	checkpoints []Checkpoint

	stateEncoding
	// packageViews are the packages' read-only views (views.go).
	packageViews

	// reads are what the validator reads of a run and the state does not
	// hold (validator_reads.go): never encoded, never restored.
	reads validatorReads

	err error // the error that made the game unusable
}

// stateEncoding is what the state encoding works with.
type stateEncoding struct {
	enc encoder
	// optional are the optional sections of the state encoding the game
	// has, in registration order, fixed by its scenario at New.
	optional []*optionalSection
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
	g.hardware.Known().KeepKnown(&g.boxlife)
	return g, nil
}

// build is New without tick 0's start-time work: the state a restore
// overwrites.
func build(s *scenario.Scenario, set *registry.Set, opt Options) (*Game, error) {
	c, err := newClock(s.Start, s.End)
	if err != nil {
		return nil, err
	}
	g := &Game{sc: s, set: set, hook: opt.LayerHook, clock: c}
	if err := g.buildSensors(); err != nil {
		return nil, err
	}
	if err := g.fleet.Build(s.Catalogue.Sizes, s.Architecture.Boxes, set.Components); err != nil {
		return nil, err
	}
	if err := g.hardware.Build(s, set, g.clock, &g.fleet, opt.WithoutFailureDraws); err != nil {
		return nil, err
	}
	g.boxlife.Build(&g.fleet, &g.hardware, &g.disk)
	bindOwnTypes(g)
	g.packageViews = viewsOf(g)
	g.availability.build()
	g.market.Open(s, set, c, &g.books, &g.outbox, &g.reads)
	if err := g.market.BuildSegments(g.fleet.Index); err != nil {
		return nil, err
	}
	if err := g.buildWorkloads(); err != nil {
		return nil, err
	}
	g.buildOrder()
	g.buildReach()
	g.market.PlanContract()
	g.buildMeterOrder()
	g.disk.Build(&g.fleet, &g.hardware, g.sc, len(g.sc.Policies) > 0 || durability.PolicyActionReachable(g.sc, g.set))
	g.front.Build(durability.Lower{Clock: &g.clock, Tick: &g.tick, Scenario: g.sc, Set: g.set, Disk: &g.disk, Fleet: &g.fleet, Hardware: &g.hardware,
		Books: &g.books, Traffic: &g.traffic, TransferGroup: &g.groups.transfers, Boxlife: &g.boxlife, Outbox: &g.outbox}, durabilitySite{g})
	g.markFrom()
	g.layoutFlow()
	if err := g.objectives.build(); err != nil {
		return nil, err
	}
	g.buildLedger()
	g.market.BuildInvoices()
	if err := g.schedule.build(opt.Without, opt.Accept); err != nil {
		return nil, err
	}
	g.front.BuildLosses()
	g.market.HandEvents(&g.schedule)
	g.buildPushLost()
	g.buildObservables()
	if err := g.schedule.buildConditionals(); err != nil {
		return nil, err
	}
	g.buildOptional()
	g.started()
	return g, nil
}

// bindOwnTypes hands the coordinator's own types what they read and write,
// at build.
func bindOwnTypes(g *Game) {
	g.schedule = schedule{sc: g.sc, set: g.set, fleet: &g.fleet, hardware: &g.hardware, disk: &g.disk, front: &g.front,
		market: market.ViewOf(&g.market), monitoring: &g.monitoring}
	g.objectives = objectives{sc: g.sc, set: g.set, clock: g.clock, now: &g.tick, book: &g.schedule,
		market: market.ViewOf(&g.market), money: &g.books, durable: &g.front}
	g.availability = availability{sc: g.sc, set: g.set, fleet: &g.fleet}
}

func (g *Game) buildSensors() error {
	for _, e := range g.set.Sensors.Entries() {
		if e.Impl == nil {
			return fmt.Errorf("sim: sensor %q has no implementation", e.Name)
		}
		if _, ok := e.Impl.(registry.HardwareSensor); ok {
			// A hardware sensor grants nothing on a box: its observables
			// are the site hardware's (Build).
			continue
		}
		g.fleet.AddSensor(e.Name, e.Impl)
	}
	return nil
}

// buildPushLost lays out the counts of the pushes the objectives name, all
// at zero, and each push objective's period, once the events have their
// ticks.
func (g *Game) buildPushLost() {
	g.market.BuildLost()
	g.objectives.setPushPeriods()
}

func (g *Game) buildLedger() {
	ids := make([]string, g.fleet.Count())
	var owned []bool // a box on a site is owned hardware, never metered
	for i := range ids {
		ids[i] = g.fleet.ID(i)
		if g.sc.Architecture.Boxes[i].Site != "" {
			if owned == nil {
				owned = make([]bool, g.fleet.Count())
			}
			owned[i] = true
		}
	}
	prices := make(map[string]money.Amount, len(g.sc.Catalogue.Sizes))
	for _, z := range g.sc.Catalogue.Sizes {
		prices[z.ID] = z.PricePerMonth
	}
	g.books.Open(g.sc, ledger.Config{
		Start: g.sc.Start, StartingCash: g.sc.Economy.StartingCash, Overdraft: g.sc.Economy.Overdraft,
		Boxes: ids, Owned: owned, SizePrices: prices, CashObjectives: g.objectives.cashFloors(),
	})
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
	encode: func(g *Game, e *encoder) { g.schedule.encodeOccurrences(e) },
	decode: func(g *Game, d *decoder) { g.schedule.decodeOccurrences(d) },
}

// Tick is the tick the game is at: ticks 0 … Tick−1 have been processed.
// While a tick runs, it is the tick being processed.
func (g *Game) Tick() int64 { return g.tick }

// Now is the game's current time, start + Tick seconds.
func (g *Game) Now() time.Time { return g.clock.Instant(g.tick) }

// EndTick is the tick of the scenario's end: the last tick processed is
// EndTick − 1.
func (g *Game) EndTick() int64 { return g.clock.EndTick() }

// Ended reports whether the game has ended.
func (g *Game) Ended() bool { return g.status == ended }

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
	return slices.ContainsFunc(g.marketView.Offers().Terms(k).Effects, func(ev registry.EffectValue) bool { return ev.Kind == effectCash })
}

// Checkpoints lists the daily checkpoints recorded so far, in order.
func (g *Game) Checkpoints() []Checkpoint {
	return append([]Checkpoint(nil), g.checkpoints...)
}
