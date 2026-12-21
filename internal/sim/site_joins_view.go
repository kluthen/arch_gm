package sim

import (
	"fmt"
	"maps"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/site"
)

// The site hardware's views and the player's location, as the game reads them.
//
// @spec-link [[specification_sim_site_api]]
// @spec-link [[module_simulation]]

// ServiceFees are the service fees the company pays now, in booking
// order: each line in use but those on shared sites, then each support
// contract. Nil without hardware.
func (g *Game) ServiceFees() []ledger.ServiceFee { return g.serviceFees() }

// sizeMark is the size's shop mark, empty when the scenario gives none. A
// size's mark is the scenario's, never state.
func (g *Game) sizeMark(id string) string {
	for _, z := range g.sc.Catalogue.Sizes {
		if z.ID == id {
			return z.Shop
		}
	}
	return ""
}

// startsListed tells whether a size starts in a box's resize list: not when
// marked more or hidden.
func (g *Game) startsListed(id string) bool {
	m := g.sizeMark(id)
	return m != scenario.ShopMore && m != scenario.ShopHidden
}

// unlockable tells whether an accepted unlock_sizes adds the size to a
// box's resize list: never when marked more.
func (g *Game) unlockable(id string) bool { return g.sizeMark(id) != scenario.ShopMore }

// PlayerSite is the site the player is on, −1 when elsewhere or travelling,
// a trip accepted for this tick included: what a precondition reads.
func (g *Game) PlayerSite() int {
	if _, _, ok := g.plannedTrip(); ok {
		return outside
	}
	return g.PlayerAt()
}

// Trip is the site the player is travelling to, and whether they are, a
// trip accepted for this tick included.
func (g *Game) Trip() (site int, travelling bool) {
	dest, _, ok := g.plannedTrip()
	return dest, ok
}

// Doers are who may do a repair needing hands on site k now, in the
// owner's order, the default first: the player on the site; the site's
// remote hands; the player from afar, travelling there (not while on
// their way to another site, a trip never being redirected); the site's
// contractor (MS v0.4 §9.2).
func (g *Game) Doers(k int) []Doer {
	st := &g.sc.Hardware.Sites[k]
	dest, arrive, travelling := g.plannedTrip()
	onSite := !travelling && g.PlayerAt() == k
	var out []Doer
	if onSite {
		out = append(out, Doer{ID: registry.DoerSelf})
	}
	if st.RemoteHands != nil {
		out = append(out, Doer{ID: registry.DoerRemoteHands, Cost: *st.RemoteHands})
	}
	switch {
	case onSite:
	case !travelling:
		out = append(out, Doer{ID: registry.DoerSelf, Delay: int64(st.Travel.Time.Seconds()), Cost: st.Travel.Cost})
	case dest == k:
		out = append(out, Doer{ID: registry.DoerSelf, Delay: arrive - g.tick})
	}
	if st.Contractor != nil {
		out = append(out, Doer{ID: registry.DoerContractor, Cost: *st.Contractor})
	}
	return out
}

// plannedTrip is the player's trip: the one in progress or, failing one,
// the first accepted for this tick and not yet applied (a go_on_site, or
// an action by the player from afar), with its destination and arrival.
func (g *Game) plannedTrip() (dest int, arrive int64, ok bool) {
	s := g.siteView
	if !s.HasHardware() {
		return 0, 0, false
	}
	if dest, arrive, ok := s.TripUnderWay(); ok {
		return dest, arrive, true
	}
	for i := range g.actions {
		a := &g.actions[i]
		if a.route != routeHardware {
			continue
		}
		if k, starts := g.startsTrip(a); starts {
			return k, g.tick + s.TravelTicks(k), true
		}
	}
	return 0, 0, false
}

// startsTrip tells whether a queued hardware action, applied with the
// player where they are, starts a trip, and to which site.
func (g *Game) startsTrip(a *queuedAction) (int, bool) {
	if _, ok := a.impl.(registry.TripAction); ok {
		return a.target, true
	}
	by, ok := g.handsBy(a.impl, a.Params)
	if !ok || by != registry.DoerSelf {
		return 0, false
	}
	k := g.SiteOf(a.targetKind, a.target)
	return k, k != g.PlayerAt()
}

// applyHardwareAction applies a hardware action accepted for this tick.
// One needing hands goes by its doer: the player on the target's site, the
// remote hands or the contractor apply it at once, the last two booking
// their cost; the player from afar joins the trip under way there, or
// starts one, and it applies on arrival.
func (g *Game) applyHardwareAction(kind string, h registry.HardwareAction, tk registry.TargetKind, target int, p registry.Block) {
	by, needsHands := g.handsBy(h, p)
	if !needsHands {
		if _, given := p[registry.ParamBy]; given {
			p = maps.Clone(p)
			delete(p, registry.ParamBy)
		}
		h.ApplyOn(&entryGame{g: g, player: true, kind: kind}, tk, target, p)
		return
	}
	k := g.hardware.Power().TargetSite(tk, target)
	st := &g.sc.Hardware.Sites[k]
	switch by {
	case registry.DoerRemoteHands:
		g.intervention(ledger.KindRemoteHandsFee, k, st.RemoteHands)
	case registry.DoerContractor:
		g.intervention(ledger.KindContractorFee, k, st.Contractor)
	case registry.DoerSelf:
		n := len(g.hardware.Facts())
		if waits, started := g.hardware.Player().AwaitArrival(k, site.ThenAction{Kind: kind, TargetKind: tk, Target: target, Params: p}, g.tick, &g.books); waits {
			if started {
				g.afterSite(n)
			}
			return
		}
	default:
		panic(fmt.Sprintf("sim: %s by %q", kind, by))
	}
	h.ApplyOn(&entryGame{g: g, player: true, kind: kind}, tk, target, p)
}

// intervention books a doer's cost on site k at the tick being processed.
func (g *Game) intervention(kind ledger.EntryKind, k int, cost *money.Amount) {
	st := &g.sc.Hardware.Sites[k]
	if cost == nil {
		panic(fmt.Sprintf("sim: %s on site %s, which has none", kind, st.ID))
	}
	_, failures := g.books.Ledger().Intervention(g.tick, kind, st.ID, st.Label, *cost)
	g.books.AddCash(failures)
}
