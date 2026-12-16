package sim

// The site hardware's facts and the coordinator's table (specs/versions/
// v0.5.2/master-spec.md §6.1): a command of the site hardware changes the
// equipment and records what happened, in order; the coordinator then hands
// each fact to its receiver by a fixed table, hands on what the receiver
// returns before it takes the next fact, and has the site replan once.
//
// @spec-link [[specification_sim_site_facts]]
// @spec-link [[specification_sim_fact_routing]]
// @spec-link [[specification_sim_fact_hand_on]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/registry"
)

// factKind is the kind of a fact: what a command of the site hardware did
// that something above it must hear of, or what a receiver returns.
type factKind uint8

const (
	// factNone is no fact: what a receiver returns when it has nothing to
	// hand on.
	factNone factKind = iota
	// factBoxChanged is a box's equipment changed, with whether the box was
	// down for want of a power supply and whether the player's own swap made
	// the change.
	factBoxChanged
	// factPowerBack is power back for a box, its site's cut ended.
	factPowerBack
	// factDataLost is an array's data lost, the array of the fact's box.
	factDataLost
	// factReinstallEnded is a reinstall of a box's array ended.
	factReinstallEnded
	// factNotice is a notice, for the outbox.
	factNotice
	// factArrived is the player arrived on a site, with the actions waiting
	// for it, each applied through the player's entry for its kind.
	factArrived
	// factFailure is a part's failure, to record for the validator.
	factFailure
	// factRestoringChanged is a restoring box's equipment changed: boxlife
	// returns it for durability to judge.
	factRestoringChanged
	// factSwapBooted is the player's swap booted the box: boxlife returns it
	// for the site hardware to mark the boot as the player's.
	factSwapBooted
	factKinds
)

// fact is one fact: its kind and the index it concerns, a box's (a part's
// for a failure), with what its kind carries.
type fact struct {
	kind factKind
	at   int
	// unpowered and swap qualify a box's change: the box was down for want
	// of a power supply; the player's own swap made the change.
	unpowered, swap bool
	// notice is a notice's kind, severity, text and fields.
	notice noticeFact
	// then are the actions waiting for the player's arrival, in acceptance
	// order.
	then []thenAction
}

// noticeFact is a notice as a fact carries it to the outbox.
type noticeFact struct {
	kind   NoticeKind
	sev    Severity
	text   string
	fields []Field
}

// noticeFactOf is the fact of a notice.
func noticeFactOf(kind NoticeKind, sev Severity, text string, fields ...Field) fact {
	return fact{kind: factNotice, notice: noticeFact{kind: kind, sev: sev, text: text, fields: fields}}
}

// receiver is who a fact is handed to: the table's second column.
type receiver uint8

const (
	toBoxlife receiver = iota + 1
	toDurability
	toSite
	toOutbox
	toCoordinator
)

// route is a row of the table: the fact's receiver, and the hand-over, which
// gives the fact to the receiver and returns what the receiver returns
// (factNone for nothing).
type route struct {
	to   receiver
	hand func(g *Game, f fact) fact
}

// routes is the coordinator's fixed table, by fact kind.
var routes = [factKinds]route{
	factBoxChanged:       {toBoxlife, func(g *Game, f fact) fact { return g.boxlife.settle(f.at, f.unpowered, f.swap, g.tick) }},
	factPowerBack:        {toBoxlife, func(g *Game, f fact) fact { g.boxlife.powerBack(f.at, g.tick); return fact{} }},
	factDataLost:         {toDurability, func(g *Game, f fact) fact { g.arrayLostData(f.at); return fact{} }},
	factReinstallEnded:   {toBoxlife, func(g *Game, f fact) fact { g.boxlife.reinstallEnded(f.at, g.tick); return fact{} }},
	factNotice:           {toOutbox, handNotice},
	factArrived:          {toCoordinator, applyOnArrival},
	factFailure:          {toCoordinator, func(g *Game, f fact) fact { g.recordFailure(f.at); return fact{} }},
	factRestoringChanged: {toDurability, func(g *Game, f fact) fact { g.settleRestoring(f.at); return fact{} }},
	factSwapBooted:       {toSite, func(g *Game, f fact) fact { g.hardware.markPlayerBoot(f.at); return fact{} }},
}

// routeFact is the fact's row of the table: chosen by the fact alone.
func routeFact(f fact) route {
	if f.kind == factNone || f.kind >= factKinds {
		panic(fmt.Sprintf("sim: no route for a fact of kind %d", f.kind))
	}
	return routes[f.kind]
}

// handNotice hands a notice to the outbox.
func handNotice(g *Game, f fact) fact {
	n := &f.notice
	g.notify(n.kind, n.sev, n.text, n.fields...)
	return fact{}
}

// applyOnArrival applies each action waiting for the player's arrival, in
// acceptance order, through the player's entry for its kind (the entry the
// action resolves to), the player on site.
func applyOnArrival(g *Game, f fact) fact {
	for _, a := range f.then {
		e, err := g.set.Actions.Lookup(a.kind)
		if err != nil {
			panic(fmt.Sprintf("sim: an action on arrival: %v", err))
		}
		e.Impl.(registry.HardwareAction).ApplyOn(&entryGame{g: g, player: true, kind: a.kind}, a.targetKind, a.target, a.params)
	}
	return fact{}
}

// applyHardware applies a hardware entry due at the tick the game is at,
// then hands on its facts.
func (g *Game) applyHardware(e entry) {
	n := len(g.hardware.Facts())
	g.hardware.apply(e, g.tick)
	g.afterSite(n)
}

// afterSite follows a command of the site hardware: it takes the facts the
// command recorded, from n on, in order, hands each to its receiver and, by
// the hand-on rule, everything the receiver returns before the next; then
// the site replans, and where it set its reach flags each call's reach is
// marked again. n is the facts' count before the command: a fact's receiver
// may run a command of its own, whose facts it hands on first.
func (g *Game) afterSite(n int) {
	from := n
	for ; n < len(g.hardware.Facts()); n++ {
		for f := g.hardware.Facts()[n]; f.kind != factNone; {
			f = routeFact(f).hand(g, f)
		}
	}
	g.hardware.forget(from)
	if g.hardware.Replan() {
		g.markReach()
	}
}
