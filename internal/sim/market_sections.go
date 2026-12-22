package sim

// The market's optional state sections (the coordinator's save wiring): each
// names the type whose state it holds and calls its encoder and decoder.
//
// @spec-link [[specification_sim_market_front]]

import (
	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/market"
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
	encode: func(g *Game, e *encoder) { g.market.Save().EncodeActive(e) },
	decode: func(g *Game, d *decoder) { g.market.Save().DecodeActive(d, &g.traffic) },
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
	encode: func(g *Game, e *encoder) { g.market.Save().EncodeMemories(e) },
	decode: func(g *Game, d *decoder) { g.market.Save().DecodeMemories(d) },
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
	encode: func(g *Game, e *encoder) { g.market.Save().EncodeReputation(e) },
	decode: func(g *Game, d *decoder) { g.market.Save().DecodeReputation(d) },
}

// signalsSection is the signals' optional state section, present only in a
// scenario with a delayed_signals segment: for each such segment, in
// scenario order, its tickets and mentions delay lines (their lengths the
// scenario's), their accumulators, its tickets window, its support_tickets
// state, its refund accumulator and its refund requests (length-prefixed);
// then the company's mentions window and its last spike's tick.
// @spec-link [[specification_signal_delay_lines]]
var signalsSection = &optionalSection{
	name:    "signals",
	present: market.HasDelayedSignals,
	encode:  func(g *Game, e *encoder) { g.market.Save().EncodeSignals(e) },
	decode:  func(g *Game, d *decoder) { g.market.Save().DecodeSignals(d, g.tick) },
}

// accountsSection is the contract accounts' optional state section, present
// in a scenario with a contract segment: for each contract segment in
// scenario order, the length of its account list, then each account's
// origin, status, term's start, renewals decided, R sum and count, invoices
// issued, outlook, lost tick and cause. Decoding rebuilds the streams, the
// renewals' ticks and the segments' figures.
// @spec-link [[specification_contract_account_state]]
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
	encode: func(g *Game, e *encoder) { g.market.Save().EncodeAccounts(e) },
	decode: func(g *Game, d *decoder) { g.market.Save().DecodeAccounts(d, g.tick, g.schedule.addedAccount) },
}

// invoicesSection is the open invoices' optional state section, present in
// a scenario with a contract segment and registered after the accounts':
// the list's length, then each invoice's segment, account, amount in
// micro-units, issue and due instants (specification_contract_invoices_state).
// @spec-link [[specification_contract_invoices_state]]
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
			if err := g.market.Save().CheckInvoice(inv, g.tick); err != nil {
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
	encode:  func(g *Game, e *encoder) { g.market.Save().EncodeAnniversary(e) },
	decode:  func(g *Game, d *decoder) { g.market.Save().DecodeAnniversary(d) },
}

// pushesSection is the pushes' optional state section, present only in a
// scenario that can start one: per segment in scenario order its customers
// won from pushes, then the running pushes, length-prefixed, each its
// origin (kind, index, occurrence), segment, start tick, accumulator, E_p
// and XE_p. The coordinator's trees follow the list.
var pushesSection = &optionalSection{
	name:    "marketing_pushes",
	present: market.HasPushes,
	encode:  func(g *Game, e *encoder) { g.market.Save().EncodePushes(e) },
	decode:  func(g *Game, d *decoder) { g.market.Save().DecodePushes(d, g.tick, &g.traffic, g.groups.pushes) },
}

// pushLostSection is the named pushes' counts (specification_push_prospects_lost_count):
// each named push's prospects not won, in event file order; present when
// the scenario has an objective judged over a push, its own or one its
// offers may add.
var pushLostSection = &optionalSection{
	name:    "push_prospects_lost",
	present: func(s *scenario.Scenario) bool { return market.HasPushObjectives(s) },
	encode:  func(g *Game, e *encoder) { g.market.Save().EncodePushLost(e) },
	decode:  func(g *Game, d *decoder) { g.market.Save().DecodePushLost(d) },
}

// offersSection is the offers' optional state section, present only in a
// scenario with an opportunity event: the offer list's length, then each
// offer's event index, occurrence, status, opening tick, answering tick and
// acceptance rank, then the objectives the accepted offers added.
var offersSection = &optionalSection{
	name:    "offers",
	present: market.HasOffers,
	encode: func(g *Game, e *encoder) {
		g.market.Save().EncodeOffers(e)
		g.objectives.encodeAdded(e)
	},
	decode: func(g *Game, d *decoder) {
		g.market.Save().DecodeOffers(d, g.tick)
		if d.Err() == nil {
			g.deriveOffers()
			g.objectives.decodeAdded(d)
		}
	},
}
