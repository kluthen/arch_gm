package sim

import (
	"fmt"
	"maps"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/site"
)

// A hardware action applied by its doer, and what the doer costs.
//
// @spec-link [[specification_sim_site_api]]

// applyHardwareAction applies a hardware action accepted for this tick.
// One needing hands goes by its doer: the player on the target's site, the
// remote hands or the contractor apply it at once, the last two booking
// their cost; the player from afar joins the trip under way there, or
// starts one, and it applies on arrival.
// @spec-link [[module_simulation]]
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
