package sim

// The market's optional state sections (the coordinator's save wiring): each
// names the type whose state it holds and calls its encoder and decoder.
//
// @spec-link [[specification_sim_market_front]]
// @spec-link [[specification_contract_account_state]]
// @spec-link [[specification_contract_invoices_state]]
// @spec-link [[specification_signal_delay_lines]]

import (
	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// activeSection is the segments' active flags, one per segment in scenario
// order, present only in a scenario declaring a segment active: false.
var activeSection = &optionalSection{
	name: "segments_active",
	present: func(s *scenario.Scenario) bool {
		for _, g := range s.Customers.Segments {
			if !g.Active {
				return true
			}
		}
		return false
	},
	encode: func(g *Game, e *encoder) { g.market.Segs.save().encodeActive(e) },
	decode: func(g *Game, d *decoder) { g.market.Segs.save().decodeActive(d, &g.traffic) },
}

// memoriesSection is every segment's peak_end memories, in scenario order:
// its worst episode, its grievances and whether an incident is in progress
// (zero under asymmetric_stock). Present only in a scenario with a peak_end
// segment. The remembered satisfaction is not encoded: restoring gives it
// back from the state.
var memoriesSection = &optionalSection{
	name: "segments_memories",
	present: func(s *scenario.Scenario) bool {
		for _, g := range s.Customers.Segments {
			for _, t := range g.Traits {
				if t.Trait == registry.TraitSatisfaction && t.Model == customers.ModelPeakEnd {
					return true
				}
			}
		}
		return false
	},
	encode: func(g *Game, e *encoder) { g.market.Segs.save().encodeMemories(e) },
	decode: func(g *Game, d *decoder) { g.market.Segs.save().decodeMemories(d) },
}

// reputationSection is the company's reputation. Only a social spike moves
// it off its initial value, and only a segment whose signals model is not
// none raises spikes: present only in a scenario with such a segment.
// Without one the reputation stays at its initial value, which the
// scenario gives back.
var reputationSection = &optionalSection{
	name: "reputation",
	present: func(s *scenario.Scenario) bool {
		for _, g := range s.Customers.Segments {
			for _, t := range g.Traits {
				if t.Trait == registry.TraitSignals && t.Model != scenario.ModelNoSignals {
					return true
				}
			}
		}
		return false
	},
	encode: func(g *Game, e *encoder) { g.market.Segs.save().encodeReputation(e) },
	decode: func(g *Game, d *decoder) { g.market.Segs.save().decodeReputation(d) },
}

// signalsSection is the signals' optional state section, present only in a
// scenario with a delayed_signals segment: for each such segment, in
// scenario order, its tickets and mentions delay lines (their lengths the
// scenario's), their accumulators, its tickets window, its support_tickets
// state, its refund accumulator and its refund requests (length-prefixed);
// then the company's mentions window and its last spike's tick.
var signalsSection = &optionalSection{
	name:    "signals",
	present: hasDelayedSignals,
	encode:  func(g *Game, e *encoder) { g.market.Sig.encode(e) },
	decode:  func(g *Game, d *decoder) { g.market.Sig.decode(d, g.tick) },
}

// accountsSection is the contract accounts' optional state section, present
// in a scenario with a contract segment: for each contract segment in
// scenario order, the length of its account list, then each account's
// origin, status, term's start, renewals decided, R sum and count, invoices
// issued, outlook, lost tick and cause. Decoding rebuilds the streams, the
// renewals' ticks and the segments' figures.
var accountsSection = &optionalSection{
	name: "contract_accounts",
	present: func(s *scenario.Scenario) bool {
		for _, g := range s.Customers.Segments {
			if g.Kind == customers.KindContract {
				return true
			}
		}
		return false
	},
	encode: func(g *Game, e *encoder) { g.market.Acc.save().encode(e) },
	decode: func(g *Game, d *decoder) { g.market.Acc.save().decode(d, g.tick, g.addedAccount) },
}

// invoicesSection is the open invoices' optional state section, present in
// a scenario with a contract segment and registered after the accounts':
// the list's length, then each invoice's segment, account, amount in
// micro-units, issue and due instants (specification_contract_invoices_state).
var invoicesSection = &optionalSection{
	name:    "contract_invoices",
	present: accountsSection.present,
	encode: func(g *Game, e *encoder) {
		list := g.books.Invoices().List()
		e.Int(int64(len(list)))
		for _, inv := range list {
			e.Int(int64(inv.Segment))
			e.Int(int64(inv.Account))
			e.Int(int64(inv.Amount))
			e.Int(inv.Issued)
			e.Int(inv.Due)
		}
	},
	decode: func(g *Game, d *decoder) {
		list := make([]ledger.Invoice, d.Count(40))
		for i := range list {
			inv := ledger.Invoice{Segment: int(d.Int()), Account: int(d.Int()), Amount: money.Amount(d.Int()), Issued: d.Int(), Due: d.Int()}
			if d.Err() != nil {
				return
			}
			if err := g.market.Acc.save().checkInvoice(inv, g.tick); err != nil {
				d.Fail("open invoice %d: %v", i, err)
				return
			}
			list[i] = inv
		}
		if !ledger.Sorted(list) {
			d.Fail("the open invoices are not in issue order, then segment, then account")
			return
		}
		g.books.Invoices().Set(list)
	},
}

// anniversarySection is the anniversary segments' optional state section:
// per such segment, in scenario order, its pending sign-ups and then its
// billing-day groups, a fixed array, present only in a scenario with an
// anniversary segment.
var anniversarySection = &optionalSection{
	name:    "anniversary",
	present: (*scenario.Scenario).Anniversary,
	encode:  func(g *Game, e *encoder) { g.market.Segs.save().encodeAnniversary(e) },
	decode:  func(g *Game, d *decoder) { g.market.Segs.save().decodeAnniversary(d) },
}

// pushesSection is the pushes' optional state section, present only in a
// scenario that can start one: per segment in scenario order its customers
// won from pushes, then the running pushes, length-prefixed, each its
// origin (kind, index, occurrence), segment, start tick, accumulator, E_p
// and XE_p. The coordinator's trees follow the list.
var pushesSection = &optionalSection{
	name:    "marketing_pushes",
	present: hasPushes,
	encode:  func(g *Game, e *encoder) { g.market.Psh.encode(e) },
	decode: func(g *Game, d *decoder) {
		g.market.Psh.each(g.removePushTrees)
		g.market.Psh.decode(d, g.tick)
		if d.Err() != nil {
			return
		}
		// The copies' values exist before the gates and back_edges
		// sections read them.
		g.market.Psh.each(g.addPushTrees)
	},
}

// pushLostSection is the named pushes' counts (specification_push_prospects_lost_count):
// each named push's prospects not won, in event file order; present when
// the scenario has an objective judged over a push, its own or one its
// offers may add.
var pushLostSection = &optionalSection{
	name:    "push_prospects_lost",
	present: func(s *scenario.Scenario) bool { return len(pushNamed(s)) > 0 },
	encode:  func(g *Game, e *encoder) { g.market.Psh.encodeLost(e) },
	decode:  func(g *Game, d *decoder) { g.market.Psh.decodeLost(d) },
}

// offersSection is the offers' optional state section, present only in a
// scenario with an opportunity event: the offer list's length, then each
// offer's event index, occurrence, status, opening tick, answering tick and
// acceptance rank, then the objectives the accepted offers added.
var offersSection = &optionalSection{
	name:    "offers",
	present: hasOffers,
	encode: func(g *Game, e *encoder) {
		g.market.Ofr.encode(e)
		g.encodeAddedObjectives(e)
	},
	decode: func(g *Game, d *decoder) {
		g.market.Ofr.decode(d, g.tick)
		if d.Err() == nil {
			g.deriveOffers()
			g.decodeAddedObjectives(d)
		}
	},
}
