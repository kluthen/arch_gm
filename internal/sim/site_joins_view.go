package sim

import (
	"fmt"
	"maps"

	"github.com/kluthen/arch_gm/internal/hardware"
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

// Attended tells whether someone is on site k: the player, or its remote
// hands.
func (g *Game) Attended(k int) bool { return g.hardware.Player().Attended(k) }

// PartLabel names part i for the player: "Disk d1 of App server".
func (g *Game) PartLabel(i int) string { return g.hardware.Parts().Label(i) }

// PartPlace is where part i is installed: its site's index, and its box's
// index, −1 for a part installed on the site itself.
func (g *Game) PartPlace(i int) (site, box int) {
	return g.hardware.Power().PartPlace(i)
}

// PartFee is the monthly fee part i pays and whether it pays one: a line
// on a site that owns its network pays the price fixed when it was
// subscribed (its scenario model's for a line there at the start); a line
// on a shared site, which the rent covers, and any part bought once pay
// none.
func (g *Game) PartFee(i int) (money.Amount, bool) { return g.hardware.Orders().PartFee(i) }

// SitePower is site k's power in words (on, battery or off) and the tick
// its battery runs out, −1 when it is not on battery.
func (g *Game) SitePower(k int) (string, int64) {
	return g.hardware.Power().SitePower(k)
}

// Location is the player's place and trip as the game is at.
func (g *Game) Location() Location { return g.hardware.Player().Location() }

// Shelf is site k's spares on its shelf, per model, by the model's index
// among the scenario's.
func (g *Game) Shelf(k int) []int64 { return g.hardware.Orders().Shelf(k) }

// Deliveries are the orders in transit, in placing order, then the lines
// subscribed and not yet installed, in subscribing order.
func (g *Game) Deliveries() []Delivery { return g.hardware.Orders().Deliveries() }

// ServiceFees are the service fees the company pays now, in booking
// order: each line in use but those on shared sites, then each support
// contract. Nil without hardware.
func (g *Game) ServiceFees() []ledger.ServiceFee { return g.serviceFees() }

// FailureCurve is the model's failure curve for the scenario's preset, and
// whether its rates are outages a year rather than a percent a year.
func (g *Game) FailureCurve(model string) (hardware.Curve, bool) {
	return g.hardware.Shop().FailureCurve(model)
}

// RebuildHit tells, for site box i with a rebuild in progress, whether the
// unrecoverable-read-error draw made at its start hit; false, false when
// no rebuild is in progress.
func (g *Game) RebuildHit(i int) (hit, rebuilding bool) {
	return g.hardware.Work().RebuildHit(i)
}

// Shop lists the shop's models, in the scenario's order; nil without
// hardware.
func (g *Game) Shop() []ShopModel { return g.hardware.Shop().List() }

// ChangeModel sets each field c gives on the model.
func (e *entryGame) ChangeModel(model string, c registry.ModelChange) {
	e.g.hardware.Shop().ChangeModel(model, c)
}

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

// KnownSite tells whether the state of site k's hardware is known to the
// player: the site attended, or covered by the hardware sensor and reached
// by the player.
func (g *Game) KnownSite(k int) bool { return g.hardware.Known().KnownSite(k) }

// ShownAction is the box action the player view shows on box i: the
// player's own (OwnAction); else, on a site box, the boot after the
// player's swap wherever the site, and any other boot where the site is
// known.
func (g *Game) ShownAction(i int) (OwnAction, bool) { return g.hardware.Known().ShownAction(i) }

// HardwareRev is the frame's hardware_rev, and false in a game without a
// hardware block.
func (g *Game) HardwareRev() (int64, bool) {
	return g.hardware.Known().Rev()
}

// DisclosesFailureCurve tells whether the scenario shows the player each
// model's failure curve for its preset (rule_failure_curve_disclosure).
func (g *Game) DisclosesFailureCurve() bool {
	return g.hardware.Shop().DisclosesFailureCurve()
}

// PlayerSite is the site the player is on, −1 when elsewhere or travelling,
// a trip accepted for this tick included: what a precondition reads.
func (g *Game) PlayerSite() int {
	if _, _, ok := g.plannedTrip(); ok {
		return outside
	}
	return g.hardware.Player().At()
}

// Trip is the site the player is travelling to, and whether they are, a
// trip accepted for this tick included.
func (g *Game) Trip() (site int, travelling bool) {
	dest, _, ok := g.plannedTrip()
	return dest, ok
}

// LastArrival is the tick of the player's last arrival on a site, −1 for
// none: what the wait's reason arrived reads.
func (g *Game) LastArrival() int64 { return g.hardware.Player().LastArrival() }

// ArrivedSince reports whether the player reached a site at or after tick
// since.
func (g *Game) ArrivedSince(since int64) bool {
	a := g.LastArrival()
	return a >= 0 && a >= since
}

// Doers are who may do a repair needing hands on site k now, in the
// owner's order, the default first: the player on the site; the site's
// remote hands; the player from afar, travelling there (not while on
// their way to another site, a trip never being redirected); the site's
// contractor (MS v0.4 §9.2).
func (g *Game) Doers(k int) []Doer {
	st := &g.sc.Hardware.Sites[k]
	dest, arrive, travelling := g.plannedTrip()
	onSite := !travelling && g.hardware.Player().At() == k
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
	s := &g.hardware
	if !s.HasHardware() {
		return 0, 0, false
	}
	if dest, arrive, ok := s.Player().Trip(); ok {
		return dest, arrive, true
	}
	for i := range g.actions {
		a := &g.actions[i]
		if a.route != routeHardware {
			continue
		}
		if k, starts := g.startsTrip(a); starts {
			return k, g.tick + s.Player().TravelTicks(k), true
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
	k := g.hardware.Power().TargetSite(a.targetKind, a.target)
	return k, k != g.hardware.Player().At()
}

// SiteOf is the site of a hardware action's target, its index among the
// sites: the site itself, a part's site or its box's, a box's; −1 for a
// box with no site.
func (g *Game) SiteOf(kind registry.TargetKind, target int) int {
	return g.hardware.Power().TargetSite(kind, target)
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

// GoOnSite starts the player's trip to the site.
func (e *entryGame) GoOnSite(site int) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.Player().StartTrip(site, e.g.tick, &e.g.books)
	e.g.afterSite(n)
}

// UnlockModels marks the models shown; decoding leaves the shop to the
// hardware section, which holds it.
func (e *effectGame) UnlockModels(models []string) {
	if e.derive {
		return
	}
	e.g.hardware.Shop().UnlockModels(models)
}
