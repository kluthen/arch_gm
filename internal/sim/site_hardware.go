package sim

// @spec-link [[module_simulation]]
// @spec-link [[specification_hardware_instants_queue]]
// @spec-link [[rule_hardware_instants_order_in_a_tick]]
// @spec-link [[rule_seeded_random_streams]]

import (
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// siteHardware is the game's hardware and its sensors' observables
// (specs/versions/v0.5.1/master-spec.md §7.1). It holds no pointer to the
// game: what it reads of the scenario, the registries, the clock and the
// boxes is handed to it when the game is built (build), the tick is handed
// to each method that needs it, and what a change of its reaches in the
// other subsystems goes through the ports its caller hands it (hwPorts).
type siteHardware struct {
	// hw is the game's hardware (hardware.go), nil without a hardware
	// block; hwNext is its earliest pending instant, −1 for none: the one
	// comparison a quiet tick makes. Derived, never encoded.
	hw     *hardwareState
	hwNext int64
	// hwObservables are the hardware sensors' observables, sensors in
	// registry order (known.go).
	hwObservables []hwObservable

	// Handed when the game is built, read only: the scenario's hardware
	// block (nil without one) and its boxes, the seed of its random
	// streams, the clock, the boxes, and the part kinds' and the actions'
	// registries.
	block     *scenario.Hardware
	boxSpecs  []scenario.Box
	seed      uint64
	clock     clock
	boxes     *fleet
	partKinds *registry.Registry[registry.PartKind]
	actions   *registry.Registry[registry.Action]
}

// hwPorts are what a change of the hardware reaches beyond it, the
// coordinator's (the game's) to carry out across the subsystems in today's
// order: handed to each method that needs them, never held.
type hwPorts interface {
	// The boxes: a site box brought in line with its hardware, a box's
	// change of state, whether a box can run, and the player's own action
	// on it.
	settleBox(i int, wasUnpowered bool)
	changeBox(i int, c registry.BoxChange, from int64, player bool)
	runs(i int) bool
	OwnAction(i int) (OwnAction, bool)
	// A box's encryption (boxlife's), an array's data lost (durability's).
	encrypted(i int) bool
	arrayLostData(i int)
	// The flow plan: each call's reach marked again.
	markReach()
	// The player's reach of a box, its console's answer, and an action of
	// theirs failed.
	PlayerReaches(i int) bool
	consoleAnswers(i int) bool
	actionFailed(kind string, i int, reason string)
	// The outbox, the validator's reads, a new part's id, and the game an
	// entry applies through.
	notify(kind NoticeKind, sev Severity, text string, fields ...Field)
	recordFailure(i int)
	newPartID() string
	entryFor(player bool, kind string) registry.Game
}

// entryFor is the game an entry applies through: the player's, the action
// of that kind being applied, or no one's.
func (g *Game) entryFor(player bool, kind string) registry.Game {
	return &entryGame{g: g, player: player, kind: kind}
}

// hardwareKind is a kind of hardware instant: a queue entry kind of the
// completion class, ranked after the boxes' own completions in the order
// they apply in within a tick (MS v0.4 §8.2, queue.go's entryKinds).
type hardwareKind struct {
	kind entryKind
	// due appends the kind's entries due at t, each with its order among
	// the kind's (its seq) in the scenario's listing order.
	due func(s *siteHardware, t int64, q []entry) []entry
	// apply applies the kind's entry of order n due at t: an entry no
	// longer due is dropped unapplied.
	apply func(s *siteHardware, co hwPorts, t, n int64)
	// next is the kind's earliest pending instant, −1 for none.
	next func(s *siteHardware) int64
}

// hardwareKinds is the kinds table, in rank order: each change adds its
// kind's row at its rank.
var hardwareKinds = []hardwareKind{
	{kind: entryPower, due: duePower, apply: applyPower, next: nextPower},
	{kind: entryTicket, due: dueTickets, apply: applyTicket, next: nextTickets},
	{kind: entryDelivery, due: dueDeliveries, apply: applyDeliveries, next: nextDelivery},
	{kind: entryArrival, due: dueArrival, apply: applyArrival, next: nextArrival},
	{kind: entryRebuild, due: dueWork, apply: applyWork, next: nextWork},
	{kind: entryFailure, due: dueFailures, apply: applyFailure, next: nextFailure},
}

// plan follows a hardware change: the boxes' reach flags, then the
// earliest pending hardware instant from every kind's.
func (s *siteHardware) plan(co hwPorts) {
	s.hwNext = -1
	if s.hw == nil {
		return
	}
	s.updateReach(co)
	for _, k := range hardwareKinds {
		if n := k.next(s); n >= 0 && (s.hwNext < 0 || n < s.hwNext) {
			s.hwNext = n
		}
	}
}

// due appends the hardware entries due at t, in the completion class after
// the boxes' own, by their kinds' rank.
func (s *siteHardware) due(t int64, q []entry) []entry {
	for _, k := range hardwareKinds {
		q = k.due(s, t, q)
	}
	return q
}

// apply applies a hardware entry at t, then sets the earliest pending
// instant again.
func (s *siteHardware) apply(e entry, t int64, co hwPorts) {
	for _, k := range hardwareKinds {
		if k.kind == e.kind {
			k.apply(s, co, t, e.seq)
		}
	}
	s.plan(co)
}

// place is box i's site, outside for a box with no site (the cloud) and
// for i outside (a segment, a third party): the one read of a box's site
// (MS §13), siteOf read nowhere else.
func (s *siteHardware) place(i int) int {
	if s.hw == nil || i < 0 {
		return outside
	}
	return s.hw.siteOf[i]
}
