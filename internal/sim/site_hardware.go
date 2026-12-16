package sim

// @spec-link [[module_simulation]]
// @spec-link [[specification_hardware_instants_queue]]
// @spec-link [[rule_hardware_instants_order_in_a_tick]]
// @spec-link [[rule_seeded_random_streams]]
// @spec-link [[specification_sim_site_facts]]

import (
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
)

// siteHardware is the game's hardware and its sensors' observables
// (specs/versions/v0.5.1/master-spec.md §7.1). It holds no pointer to the
// game: what it reads of the scenario, the registries, the clock and the
// boxes is handed to it when the game is built (build), the tick is handed
// to each method that needs it. It calls nothing above it: what a change of
// its means for the other subsystems it records as facts (facts.go), which
// the coordinator takes and hands on; then it replans (Replan).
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
	boxes     *boxes.Fleet
	partKinds *registry.Registry[registry.PartKind]
	actions   *registry.Registry[registry.Action]
	// segmentIDs are the scenario's segments' ids, which a part installed
	// in play does not take (newPartID).
	segmentIDs []string

	// facts are what the commands recorded since the coordinator last took
	// them, in order: one slice, reused, so a quiet tick allocates nothing.
	facts []fact
}

// Facts are the facts the commands recorded and the coordinator has not yet
// handed on, in the order they happened.
func (s *siteHardware) Facts() []fact { return s.facts }

// forget drops the facts from n on, handed on, the slice kept for reuse.
func (s *siteHardware) forget(n int) { s.facts = s.facts[:n] }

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
	apply func(s *siteHardware, t, n int64)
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

// Replan follows a hardware change, once its facts are handed on: each box's
// reach flag, whether one of its callers reaches it or it has none, then the
// earliest pending hardware instant from every kind's. It reports whether it
// set the reach flags, the boxes' callers known: each call's reach is then
// to be marked again.
func (s *siteHardware) Replan() (reach bool) {
	s.hwNext = -1
	if s.hw == nil {
		return false
	}
	hw := s.hw
	if hw.callers != nil {
		if hw.reached == nil {
			hw.reached = make([]bool, s.boxes.Count())
		}
		for i := range s.boxes.Count() {
			hw.reached[i] = len(hw.callers[i]) == 0
			for _, c := range hw.callers[i] {
				if s.callReaches(c, i) {
					hw.reached[i] = true
					break
				}
			}
		}
	}
	for _, k := range hardwareKinds {
		if n := k.next(s); n >= 0 && (s.hwNext < 0 || n < s.hwNext) {
			s.hwNext = n
		}
	}
	return hw.callers != nil
}

// due appends the hardware entries due at t, in the completion class after
// the boxes' own, by their kinds' rank.
func (s *siteHardware) due(t int64, q []entry) []entry {
	for _, k := range hardwareKinds {
		q = k.due(s, t, q)
	}
	return q
}

// apply applies a hardware entry at t; the coordinator hands on its facts,
// then has it replan.
func (s *siteHardware) apply(e entry, t int64) {
	for _, k := range hardwareKinds {
		if k.kind == e.kind {
			k.apply(s, t, e.seq)
		}
	}
}

// Place is box i's site, outside for a box with no site (the cloud) and
// for i outside (a segment, a third party): the one read of a box's site
// (MS §13), siteOf read nowhere else.
func (s *siteHardware) Place(i int) int {
	if s.hw == nil || i < 0 {
		return outside
	}
	return s.hw.siteOf[i]
}
