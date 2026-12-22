package sim

// The coordinator's table of facts (specs/versions/v0.5.2/master-spec.md
// §6.1): a command of the site hardware changes the equipment and records
// what happened, in order (the vocabulary is package site's); the coordinator
// then hands each fact to its receiver by a fixed table, hands on what the
// receiver returns before it takes the next fact, and has the site replan
// once.
//
// @spec-link [[specification_sim_site_api]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/site"
)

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
// (settledNothing for nothing).
type route struct {
	to   receiver
	hand func(g *Game, f site.Fact) settled
}

// routes is the coordinator's fixed table, by fact kind.
// @spec-link [[specification_sim_fact_routing]]
var routes = [site.FactKinds]route{
	site.FactBoxChanged: {toBoxlife, func(g *Game, f site.Fact) settled {
		return g.boxlife.Settle(f.At, f.Unpowered, f.Swap, g.tick)
	}},
	site.FactPowerBack:      {toBoxlife, func(g *Game, f site.Fact) settled { g.boxlife.PowerBack(f.At, g.tick); return settledNothing }},
	site.FactDataLost:       {toDurability, func(g *Game, f site.Fact) settled { g.front.ArrayLost(f.At); return settledNothing }},
	site.FactReinstallEnded: {toBoxlife, func(g *Game, f site.Fact) settled { g.boxlife.ReinstallEnded(f.At, g.tick); return settledNothing }},
	site.FactNotice:         {toOutbox, handNotice},
	site.FactArrived:        {toCoordinator, applyOnArrival},
	site.FactFailure:        {toCoordinator, func(g *Game, f site.Fact) settled { g.recordFailure(f.At); return settledNothing }},
}

// A return row is what a receiver's return is handed to: the box the fact
// concerned, handed to the returned thing's receiver, which returns nothing.
type returnRoute struct {
	to   receiver
	hand func(g *Game, at int)
}

// returns is the table of what boxlife returns, by its result.
// @spec-link [[specification_sim_fact_routing]]
var returns = [settledKinds]returnRoute{
	settledRestoringChanged: {toDurability, func(g *Game, at int) { g.front.SettleRecovery(at) }},
	settledSwapBooted:       {toSite, func(g *Game, at int) { g.hardware.Work().MarkPlayerBoot(at) }},
}

// routeFact is the fact's row of the table: chosen by the fact alone.
// @spec-link [[specification_sim_fact_routing]]
func routeFact(f site.Fact) route {
	if f.Kind == site.FactNone || f.Kind >= site.FactKinds {
		panic(fmt.Sprintf("sim: no route for a fact of kind %d", f.Kind))
	}
	return routes[f.Kind]
}

// handNotice hands a notice to the outbox.
func handNotice(g *Game, f site.Fact) settled {
	n := &f.Notice
	g.outbox.Notify(g.tick, n.Kind, n.Sev, n.Text, n.Fields...)
	return settledNothing
}

// applyOnArrival applies each action waiting for the player's arrival, in
// acceptance order, through the player's entry for its kind (the entry the
// action resolves to), the player on site.
func applyOnArrival(g *Game, f site.Fact) settled {
	for _, a := range f.Then {
		e, err := g.set.Actions.Lookup(a.Kind)
		if err != nil {
			panic(fmt.Sprintf("sim: an action on arrival: %v", err))
		}
		e.Impl.(registry.HardwareAction).ApplyOn(&entryGame{g: g, player: true, kind: a.Kind}, a.TargetKind, a.Target, a.Params)
	}
	return settledNothing
}

// applyHardware applies a hardware entry due at the tick the game is at,
// then hands on its facts.
func (g *Game) applyHardware(e entry) {
	n := len(g.hardware.Facts())
	g.hardware.Apply(site.Instant{Kind: hardwareInstants[e.kind], Seq: e.seq}, g.tick)
	g.afterSite(n)
}

// hardwareInstants maps the queue's hardware entry kinds to the site's, and
// entryOfInstant back.
var hardwareInstants = [...]site.InstantKind{
	entryPower:    site.InstantPower,
	entryTicket:   site.InstantTicket,
	entryDelivery: site.InstantDelivery,
	entryArrival:  site.InstantArrival,
	entryRebuild:  site.InstantRebuild,
	entryFailure:  site.InstantFailure,
}

var entryOfInstant = [...]entryKind{
	site.InstantPower:    entryPower,
	site.InstantTicket:   entryTicket,
	site.InstantDelivery: entryDelivery,
	site.InstantArrival:  entryArrival,
	site.InstantRebuild:  entryRebuild,
	site.InstantFailure:  entryFailure,
}

// afterSite follows a command of the site hardware: it takes the facts the
// command recorded, from n on, in order, hands each to its receiver and, by
// the hand-on rule, everything the receiver returns before the next; then
// the site replans, its revision moving where it set its reach flags, for
// the next run's marks. n is the facts' count before the command: a fact's
// receiver may run a command of its own, whose facts it hands on first.
//
// A receiver's nested command calls afterSite in the middle of this loop;
// that is safe only because the arrival fact is the last one the site
// records when the player arrives (location.go's Player.apply): the nested
// call hands on and forgets facts from its own n on, none of them this
// loop's still to come.
// @spec-link [[specification_sim_site_facts]]
// @spec-link [[specification_sim_fact_hand_on]]
func (g *Game) afterSite(n int) {
	from := n
	for ; n < len(g.hardware.Facts()); n++ {
		f := g.hardware.Facts()[n]
		if r := routeFact(f).hand(g, f); r != settledNothing {
			returns[r].hand(g, f.At)
		}
	}
	g.hardware.Forget(from)
	g.hardware.Replan()
}
