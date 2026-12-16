// Package site is the game's site hardware (MS v0.5.2 §9): its parts and their
// failures, power, reach, the shop and its orders, the player's location, the
// repair tickets, the player's work on an array, and what the player knows of
// it. It calls nothing above it: what a change means for the other subsystems
// it records as facts, which the coordinator in sim takes and hands on.
package site

// @spec-link [[module_simulation]]
// @spec-link [[specification_hardware_instants_queue]]
// @spec-link [[rule_hardware_instants_order_in_a_tick]]
// @spec-link [[rule_seeded_random_streams]]
// @spec-link [[specification_sim_site_facts]]

import (
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/clock"
)

// Hardware is the game's hardware and its sensors' observables
// (specs/versions/v0.5.1/master-spec.md §7.1). It holds no pointer to the
// game: what it reads of the scenario, the registries, the clock and the
// boxes is handed to it when the game is built (build), the tick is handed
// to each method that needs it. It calls nothing above it: what a change of
// its means for the other subsystems it records as facts (facts.go), which
// the coordinator takes and hands on; then it replans (Replan).
type Hardware struct {
	// hw is the game's hardware (hardware.go), nil without a hardware
	// block; hwNext is its earliest pending instant, −1 for none: the one
	// comparison a quiet tick makes. Derived, never encoded.
	hw     *hardwareState
	hwNext int64
	// rev is the reach's revision: it moves at each replan that sets the
	// boxes' reach flags, after every command, so a reader of the reach
	// (the flow's marks) knows when to ask again. Derived, never encoded.
	rev uint64
	// hwObservables are the hardware sensors' observables, sensors in
	// registry order (known.go).
	hwObservables []HwObservable

	// Handed when the game is built, read only: the scenario's hardware
	// block (nil without one) and its boxes, the seed of its random
	// streams, the clock, the boxes, and the part kinds' and the actions'
	// registries.
	block     *scenario.Hardware
	boxSpecs  []scenario.Box
	seed      uint64
	clock     clock.Clock
	boxes     *boxes.Fleet
	partKinds *registry.Registry[registry.PartKind]
	actions   *registry.Registry[registry.Action]
	// segmentIDs are the scenario's segments' ids, which a part installed
	// in play does not take (newPartID).
	segmentIDs []string

	// facts are what the commands recorded since the coordinator last took
	// them, in order: one slice, reused, so a quiet tick allocates nothing.
	facts []Fact
	// dueBuf is Due's list, reused.
	dueBuf []Instant
}

// InstantKind is a kind of hardware instant: the coordinator's queue ranks
// it in the completion class, after the boxes' own completions, in the order
// of these constants (MS v0.4 §8.2).
type InstantKind uint8

// The kinds of hardware instant, in rank order.
const (
	InstantPower    InstantKind = iota + 1 // power returning, a battery running out, outages ending
	InstantTicket                          // ticket resolutions
	InstantDelivery                        // deliveries
	InstantArrival                         // arrivals, a repair applied on arrival
	InstantRebuild                         // rebuild and reinstall ends
	InstantFailure                         // failures
)

// Instant is one hardware instant due at a tick: its kind and its order
// among the kind's (Seq), in the scenario's listing order.
type Instant struct {
	Kind InstantKind
	Seq  int64
}

// hardwareKind is a kind of hardware instant with what it does.
type hardwareKind struct {
	kind InstantKind
	// due appends the kind's entries due at t, each with its order among
	// the kind's (its seq) in the scenario's listing order.
	due func(s *Hardware, t int64, q []Instant) []Instant
	// apply applies the kind's entry of order n due at t: an entry no
	// longer due is dropped unapplied.
	apply func(s *Hardware, t, n int64)
	// next is the kind's earliest pending instant, −1 for none.
	next func(s *Hardware) int64
}

// hardwareKinds is the kinds table, in rank order: each change adds its
// kind's row at its rank.
var hardwareKinds = []hardwareKind{
	{kind: InstantPower, due: duePower, apply: applyPower, next: nextPower},
	{kind: InstantTicket, due: dueTickets, apply: applyTicket, next: nextTickets},
	{kind: InstantDelivery, due: dueDeliveries, apply: applyDeliveries, next: nextDelivery},
	{kind: InstantArrival, due: dueArrival, apply: applyArrival, next: nextArrival},
	{kind: InstantRebuild, due: dueWork, apply: applyWork, next: nextWork},
	{kind: InstantFailure, due: dueFailures, apply: applyFailure, next: nextFailure},
}

// Replan follows a hardware change, once its facts are handed on: each box's
// reach flag, whether one of its callers reaches it or it has none, then the
// earliest pending hardware instant from every kind's. Where it sets the
// reach flags, the boxes' callers known, the reach's revision moves: each
// call's reach is then to be marked again.
func (s *Hardware) Replan() {
	s.hwNext = -1
	if s.hw == nil {
		return
	}
	hw := s.hw
	if hw.callers != nil {
		s.rev++
		if hw.reached == nil {
			hw.reached = make([]bool, s.boxes.Count())
		}
		for i := range s.boxes.Count() {
			hw.reached[i] = len(hw.callers[i]) == 0
			for _, c := range hw.callers[i] {
				if s.CallReaches(c, i) {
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
}

// Due lists the hardware instants due at t, by their kinds' rank. The slice
// is reused by the next call: the caller copies what it keeps.
func (s *Hardware) Due(t int64) []Instant {
	q := s.dueBuf[:0]
	for _, k := range hardwareKinds {
		q = k.due(s, t, q)
	}
	s.dueBuf = q
	return q
}

// Apply applies a hardware instant at t; the coordinator hands on its
// facts, then has it replan.
func (s *Hardware) Apply(e Instant, t int64) {
	for _, k := range hardwareKinds {
		if k.kind == e.Kind {
			k.apply(s, t, e.Seq)
		}
	}
}

// Place is box i's site, outside for a box with no site (the cloud) and
// for i outside (a segment, a third party): the one read of a box's site
// (MS §13), siteOf read nowhere else.
func (s *Hardware) Place(i int) int {
	if s.hw == nil || i < 0 {
		return Outside
	}
	return s.hw.siteOf[i]
}
