// @spec-link [[module_simulation]]
package sim

import (
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/books"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/market"
	"github.com/kluthen/arch_gm/internal/sim/site"
)

// monitoring is the observables and their lookup, the alert rules and
// their outbox. It holds no pointer to the game: it reads the other
// subsystems through the pointers handed to it when the game is built
// (open), and what is still on the coordinator through obsPorts, handed
// by the caller of each read.
type monitoring struct {
	// The observables (specification_observable_names), and what the
	// last tick and the last minute left for the omniscient ones: outputs,
	// not state.
	observables []observable
	obsByName   map[string]int // lookup only, never iterated
	flowRan     bool           // a tick has run since the game was built
	minuteRan   bool           // a minute has ended since the game was built

	rules       []alertRule // in the order they were set
	alertOutbox []AlertChange

	// Its ports, handed once and never encoded: the scenario, read only,
	// and the subsystems the observables read.
	sc       *scenario.Scenario
	fleet    *boxes.Fleet
	hardware *site.Hardware
	market   *market.Market
	books    *books.Books
	flow     *flowPlan
}

// obsPorts are what an observable reads that is not yet extracted: the
// customers of every segment, the disks' gauge and the workloads'
// observables.
type obsPorts interface {
	Customers() int64
	diskObservable(i int) bool
	diskValue(i int) Value
	addWorkloadObservables(add func(name string, unit Unit, grant string, kind obsKind, idx, at int))
	workloadValue(o *observable) Value
}

// Open hands monitoring its ports.
func (m *monitoring) open(sc *scenario.Scenario, f *boxes.Fleet, h *site.Hardware, mk *market.Market, b *books.Books, fp *flowPlan) {
	m.sc, m.fleet, m.hardware, m.market, m.books, m.flow = sc, f, h, mk, b, fp
}

// InPlayerView reports whether observable i is in the player view now: it
// has a grant, and is not a business observable of a segment not active.
func (g *Game) InPlayerView(i int) bool { return g.monitoring.inPlayerView(i) }

// Observables lists the game's observables in their fixed order: a
// player observable has a grant, an omniscient-only one none.
func (g *Game) Observables() []ObservableInfo { return g.monitoring.observableInfos() }

// Lookup is the index in Observables of the observable named name.
func (g *Game) Lookup(name string) (int, bool) { return g.monitoring.lookup(name) }

// Value is observable i's value now, between two ticks, as the player view
// holds it: a box's sensor readings no data for a minute that ended while
// the player could not reach the box, a hardware sensor's no data while
// the player cannot reach its site.
func (g *Game) Value(i int) Value { return g.monitoring.playerValue(i, g.tick, g) }

// OmniscientValue is observable i's value now, between two ticks, as the
// omniscient view holds it: the readings whatever the player's reach.
func (g *Game) OmniscientValue(i int) Value { return g.monitoring.value(i, g.tick, g) }

// value is observable i's value once ticks 0 … at−1 have run.
func (g *Game) value(i int, at int64) Value { return g.monitoring.value(i, at, g) }

// Alerts lists the alert rules in the order they were set, each with its
// condition and its alert's state.
func (g *Game) Alerts() []AlertStatus { return g.monitoring.alertStatuses() }

// TakeAlertChanges returns the alert changes since the last call, in the
// order they happened, and empties the outbox.
func (g *Game) TakeAlertChanges() []AlertChange { return g.monitoring.takeAlertChanges() }
