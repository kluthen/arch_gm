// Package site is the game's site hardware (MS v0.5.2 §9): its parts and their
// failures, power, reach, the shop and its orders, the player's location, the
// repair tickets, the player's work on an array, and what the player knows of
// it. It calls nothing above it: what a change means for the other subsystems
// it records as facts, which the coordinator in sim takes and hands on.
package site

// @spec-link [[module_simulation]]
// @spec-link [[rule_seeded_random_streams]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/codec"
)

// Hardware is the site front (MS v0.5.2 §9): it owns the inner types (the
// shop, the parts, the power, the reach, the work, the orders, the tickets,
// the player's place and the known state), holds the facts their commands
// recorded and the table of instants, and replans once a change's facts are
// handed on. It holds no pointer to the game: what the types read of the
// scenario, the registries, the clock and the boxes is handed to them when
// the game is built (Build). It calls nothing above it.
// @spec-link [[specification_sim_site_front]]
type Hardware struct {
	// on tells that the scenario has a hardware block.
	on bool
	// next is the earliest pending instant, −1 for none: the one comparison
	// a quiet tick makes. Derived, never encoded.
	next int64
	// log holds the facts the commands recorded since the coordinator last
	// took them, in order: one slice, reused.
	log *factLog
	// dueBuf is Due's list, reused.
	dueBuf []Instant

	shop      *Shop
	parts     *Parts
	arrays    *Arrays
	inventory *Inventory
	power     *Power
	reach     *Reach
	work      *Work
	orders    *Orders
	tickets   *Tickets
	player    *Player
	known     *Known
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

// hardwareKind is a kind of hardware instant with what it does; each calls
// the inner type that owns the kind.
type hardwareKind struct {
	kind InstantKind
	// due appends the kind's entries due at t, each with its order among
	// the kind's (its seq) in the scenario's listing order.
	due func(h *Hardware, t int64, q []Instant) []Instant
	// apply applies the kind's entry of order n due at t: an entry no
	// longer due is dropped unapplied.
	apply func(h *Hardware, t, n int64)
	// next is the kind's earliest pending instant, −1 for none.
	next func(h *Hardware) int64
}

// hardwareKinds is the kinds table, in rank order: each change adds its
// kind's row at its rank.
// @spec-link [[specification_hardware_instants_queue]]
// @spec-link [[rule_hardware_instants_order_in_a_tick]]
// @spec-link [[specification_sim_site_front]]
var hardwareKinds = []hardwareKind{
	{kind: InstantPower,
		due:   func(h *Hardware, t int64, q []Instant) []Instant { return h.power.due(t, q) },
		apply: func(h *Hardware, t, n int64) { h.power.apply(t, n) },
		next:  func(h *Hardware) int64 { return h.power.nextInstant() }},
	{kind: InstantTicket,
		due:   func(h *Hardware, t int64, q []Instant) []Instant { return h.tickets.due(t, q) },
		apply: func(h *Hardware, t, n int64) { h.tickets.apply(t, n) },
		next:  func(h *Hardware) int64 { return h.tickets.nextInstant() }},
	{kind: InstantDelivery,
		due:   func(h *Hardware, t int64, q []Instant) []Instant { return h.orders.due(t, q) },
		apply: func(h *Hardware, t, _ int64) { h.orders.apply(t) },
		next:  func(h *Hardware) int64 { return h.orders.nextInstant() }},
	{kind: InstantArrival,
		due:   func(h *Hardware, t int64, q []Instant) []Instant { return h.player.due(t, q) },
		apply: func(h *Hardware, t, _ int64) { h.player.apply(t) },
		next:  func(h *Hardware) int64 { return h.player.nextInstant() }},
	{kind: InstantRebuild,
		due:   func(h *Hardware, t int64, q []Instant) []Instant { return h.work.due(t, q) },
		apply: func(h *Hardware, t, n int64) { h.work.apply(t, n) },
		next:  func(h *Hardware) int64 { return h.work.nextInstant() }},
	{kind: InstantFailure,
		due:   func(h *Hardware, t int64, q []Instant) []Instant { return h.parts.due(t, q) },
		apply: func(h *Hardware, t, n int64) { h.applyFailure(t, n) },
		next:  func(h *Hardware) int64 { return h.parts.nextInstant() }},
}

// init makes the inner types and hands each the siblings it reads through,
// a concrete pointer handed here (spec D628); none points back at a type
// that points at it.
// @spec-link [[specification_sim_site_front]]
func (h *Hardware) init() {
	h.log = &factLog{}
	h.shop = newShop()
	h.parts = newParts(h.shop, h.log)
	h.arrays = newArrays(h.parts, h.shop)
	h.inventory = newInventory(h.parts, h.shop)
	h.power = newPower(h.parts, h.arrays, h.inventory, h.log)
	h.player = newPlayer(h.parts, h.power, h.log)
	h.reach = newReach(h.inventory, h.power, h.player)
	h.work = newWork(h.parts, h.arrays, h.log)
	h.tickets = newTickets(h.parts, h.arrays, h.inventory, h.power, h.shop, h.log)
	h.orders = newOrders(h.shop, h.parts, h.arrays, h.inventory, h.power, h.player, h.tickets, h.log)
	h.known = newKnown(h.parts, h.power, h.reach, h.player, h.orders, h.tickets, h.work)
}

// Shop, Parts, Arrays, Inventory, Power, Reach, Work, Orders, Tickets, Player
// and Known give the inner types: their reads and their commands.
func (h *Hardware) Shop() *Shop           { return h.shop }
func (h *Hardware) Parts() *Parts         { return h.parts }
func (h *Hardware) Arrays() *Arrays       { return h.arrays }
func (h *Hardware) Inventory() *Inventory { return h.inventory }
func (h *Hardware) Power() *Power         { return h.power }
func (h *Hardware) Reach() *Reach         { return h.reach }
func (h *Hardware) Work() *Work           { return h.work }
func (h *Hardware) Orders() *Orders       { return h.orders }
func (h *Hardware) Tickets() *Tickets     { return h.tickets }
func (h *Hardware) Player() *Player       { return h.player }
func (h *Hardware) Known() *Known         { return h.known }

// HasHardware tells whether the game has a hardware block; Next is the
// earliest pending hardware instant, −1 for none.
func (h *Hardware) HasHardware() bool { return h.on }
func (h *Hardware) Next() int64       { return h.next }

// Build builds the hardware from the scenario's block, with what it is
// handed and kept (the scenario's boxes, its seed, the clock, the boxes and
// two of the registries): the part list, the arrays and each part's first
// draw (generation 0), at tick 0.
func (h *Hardware) Build(sc *scenario.Scenario, set *registry.Set, c clock.Clock, bx *boxes.Fleet, noDraws bool) error {
	h.init()
	h.next = -1
	h.on = sc.Hardware != nil
	h.known.hand(sc, bx)
	h.known.addObservables(set)
	h.shop.hand(sc, set)
	h.parts.hand(sc, c, bx, noDraws)
	h.power.hand(sc, bx)
	h.player.hand(sc, set, bx)
	h.reach.hand(bx)
	h.work.hand(sc, c, bx)
	h.tickets.hand(sc, c)
	h.orders.hand(sc, bx)
	if !h.on {
		return nil
	}
	if err := h.shop.build(); err != nil {
		return err
	}
	if err := h.power.build(set.SiteKinds); err != nil {
		return err
	}
	if err := h.parts.build(); err != nil {
		return err
	}
	if err := h.arrays.build(sc.Architecture.Boxes, set.ArrayLevels); err != nil {
		return err
	}
	h.work.build()
	for _, kind := range []string{SupplierLandlord, SupplierISP, SupplierVendor} {
		if _, err := set.SupplierKinds.Lookup(kind); err != nil {
			return fmt.Errorf("sim: %w", err)
		}
	}
	h.tickets.deriveSuppliers()
	h.orders.buildSpares()
	h.known.build()
	h.parts.drawAll()
	h.Replan()
	return nil
}

// Replan follows a hardware change, once its facts are handed on: each box's
// reach flag, whether one of its callers reaches it or it has none, then the
// earliest pending hardware instant from every kind's. Where it sets the
// reach flags, the boxes' callers known, the reach's revision moves: each
// call's reach is then to be marked again.
// @spec-link [[specification_hardware_instants_queue]]
// @spec-link [[specification_sim_site_facts]]
func (h *Hardware) Replan() {
	h.next = -1
	if !h.on {
		return
	}
	h.reach.replan()
	for _, k := range hardwareKinds {
		if n := k.next(h); n >= 0 && (h.next < 0 || n < h.next) {
			h.next = n
		}
	}
}

// Due lists the hardware instants due at t, by their kinds' rank. The slice
// is reused by the next call: the caller copies what it keeps.
// @spec-link [[specification_hardware_instants_queue]]
func (h *Hardware) Due(t int64) []Instant {
	q := h.dueBuf[:0]
	for _, k := range hardwareKinds {
		q = k.due(h, t, q)
	}
	h.dueBuf = q
	return q
}

// Apply applies a hardware instant at t; the coordinator hands on its
// facts, then has it replan.
func (h *Hardware) Apply(e Instant, t int64) {
	for _, k := range hardwareKinds {
		if k.kind == e.Kind {
			k.apply(h, t, e.Seq)
		}
	}
}

// OpenReach keeps each box's callers and puts the player on the scenario's
// site; the boxes' reach flags follow as it replans.
func (h *Hardware) OpenReach(callers [][]int) {
	h.reach.open(callers)
	h.player.start()
}

// FailPart fails part i at the tick the game is at, its pending failure
// dropped; a part already failed is left as it is. Its facts: its box's
// equipment changed, then, for an array it loses, the array's data lost and
// the rebuild running on it halted, said failed; for a disk the rebuild copies
// onto, its array not lost, the rebuild halted, said failed; a UPS failing
// with its site on battery turns the site off.
// @spec-link [[specification_sim_site_facts]]
func (h *Hardware) FailPart(i int) bool {
	if !h.parts.fail(i) {
		return false
	}
	if place, at := h.parts.placeOf(i); place == registry.PlaceSite && h.parts.Kind(i) == KindUPS && h.power.OnBattery(at) {
		h.power.PowerOff(at)
	}
	switch box := h.parts.At(i); {
	case h.arrays.partFailed(i):
		h.log.record(Fact{Kind: FactDataLost, At: box})
		h.work.haltRebuild(box, CauseMemberFailed)
	case h.arrays.awaitsSync(i):
		h.work.haltRebuild(box, CauseReplacementFailed)
	}
	return true
}

// ConsoleAnswers tells whether site box i's console answers the player: on
// its site by hand; from afar when reached (r says whether the player reaches
// it) and powered, a working power supply on a powered site, whatever its
// array.
func (h *Hardware) ConsoleAnswers(i int, r Reacher) bool {
	if h.player.At() == h.power.Place(i) {
		return true
	}
	return r.PlayerReaches(i) && h.power.SitePowered(i) && h.parts.Powered(i)
}

// Answers tells whether site box i answers the player's restart: a box on
// no site does; a site box on its site by hand; from afar when its console
// answers and its array is not lost.
func (h *Hardware) Answers(i int, r Reacher) bool {
	if !h.parts.SiteBox(i) || h.player.At() == h.power.Place(i) {
		return true
	}
	return h.ConsoleAnswers(i, r) && !h.arrays.ArrayLost(i)
}

// RebuildArray applies the player's rebuild_array on site box i at tick t,
// whose work is not in progress: from afar it needs the console, checked
// before the work is started, and says registry.ReasonUnreachable when it
// does not answer; otherwise the work's reason, "" when the work started.
func (h *Hardware) RebuildArray(i int, t int64, r Reacher) (reason string) {
	if !h.ConsoleAnswers(i, r) {
		return registry.ReasonUnreachable
	}
	return h.work.RebuildArray(i, t)
}

// applyFailure applies part n's failure due at t.
func (h *Hardware) applyFailure(t, n int64) {
	if h.parts.Pending(int(n)) == t && h.FailPart(int(n)) {
		h.log.record(Fact{Kind: FactFailure, At: int(n)})
	}
}

// Encode writes the hardware section: per part of the scenario, in
// list order, its model's index, its generation, its install instant,
// whether it failed and its pending failure tick; the parts installed
// during play, length-prefixed, each with its id, place and where, then
// the same, then its fee; then per site box, in scenario order, whether
// its array is lost and per disk whether it is in sync; then the sites'
// power state; then the shop's models; then the player's location and trip;
// then the shelves, the orders in transit and the lines subscribed; then
// per site box its rebuild count and its work in progress; then the tickets;
// then hardware_rev, last. Each inner type writes its own part.
// @spec-link [[specification_hardware_state_section]]
func (h *Hardware) Encode(e *codec.Encoder) {
	h.parts.encode(e)
	h.arrays.encode(e)
	h.power.encode(e)
	h.shop.encode(e)
	h.player.encode(e)
	h.orders.encode(e)
	h.work.encode(e)
	h.tickets.encode(e)
	h.known.encode(e)
}

// Decode reads the hardware section at tick now, refusing a value out of
// its range. It reports false when decoding stopped before the installed
// parts' end, the rest of the section left unread.
// @spec-link [[specification_hardware_state_section]]
func (h *Hardware) Decode(d *codec.Decoder, now int64) bool {
	if !h.parts.decode(d, now) {
		return false
	}
	h.arrays.decode(d)
	h.power.decode(d, now)
	h.shop.decode(d)
	h.player.decode(d, now)
	h.orders.decode(d, now)
	h.work.decode(d, now)
	h.tickets.decode(d, now)
	h.known.decode(d)
	return true
}
