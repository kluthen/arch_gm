package sim

// @spec-link [[req_offer_effects]]
// @spec-link [[rule_availability_widened_by_offers]]
// @spec-link [[rule_objectives_added_by_offers]]
// @spec-link [[specification_segment_activation]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// applyEffects applies accepted offer k's effects in order; derive, it
// rebuilds only what no section holds.
// @spec-link [[specification_offer_effects_registry]]
func (g *Game) applyEffects(k int, derive bool) {
	for i, ev := range g.marketView.Offers().Terms(k).Effects {
		e, err := g.set.Effects.Lookup(ev.Kind)
		if err != nil {
			panic(fmt.Sprintf("sim: offer %s: %v", g.marketView.Offers().ID(k), err))
		}
		e.Impl.Apply(&effectGame{g: g, k: k, effect: i, derive: derive}, ev.Params)
	}
}

// deriveOffers rebuilds, after decoding the offer list, what the accepted
// offers brought, in acceptance order then effect order.
func (g *Game) deriveOffers() {
	for _, k := range g.marketView.Offers().ByRank() {
		g.applyEffects(k, true)
	}
}

// NoticeSegmentActivated is the notice of a segment an offer activated
// (MS v0.3 §11.1 item 6).
const NoticeSegmentActivated NoticeKind = "segment_activated"

// effectAddAccount is the effect kind that adds an account.
const effectAddAccount = market.EffectAddAccount

// startOfferPush starts the delayed push effect i of offer k.
// @spec-link [[specification_offer_effects_registry]]
func (g *Game) startOfferPush(k, i int) {
	seg, p, _, ok := g.marketView.Offers().OfferPush(k, i)
	if !ok {
		panic(fmt.Sprintf("sim: no push effect %d in offer %d", i, k))
	}
	g.startPush(market.NewPushOrigin(market.OriginOffer, int64(k), int64(i)), seg, p)
}

// gameNames are the scenario's labels, as an effect's sentence names
// things.
type gameNames struct {
	sc     *scenario.Scenario
	market market.View
}

func (n gameNames) Segment(id string) string {
	for _, s := range n.sc.Customers.Segments {
		if s.ID == id {
			return s.Label
		}
	}
	return id
}

func (n gameNames) SegmentKind(id string) string {
	for _, s := range n.sc.Customers.Segments {
		if s.ID == id {
			return s.Kind
		}
	}
	return ""
}

func (n gameNames) Box(id string) string {
	for _, b := range n.sc.Architecture.Boxes {
		if b.ID == id {
			return b.Label
		}
	}
	return id
}

func (n gameNames) Model(id string) string {
	if h := n.sc.Hardware; h != nil {
		for _, m := range h.Models {
			if m.ID == id {
				return m.Label
			}
		}
	}
	return id
}

func (n gameNames) StartingCustomers(segment string) int64 {
	return n.sc.StartingCustomers(segment)
}

func (n gameNames) Account(segment, id string) string {
	if s, a, ok := n.market.Accounts().AccountIndex(segment, id); ok {
		return n.market.Accounts().AccountLabel(s, a)
	}
	label := id
	n.sc.OfferEffects(func(_, _ int, ev registry.EffectValue) {
		if acc, ok := ev.Params["account"]; ok && ev.Params["segment"].Text == segment && acc.Type == registry.Record &&
			acc.Record["id"].Text == id {
			label = acc.Record["label"].Text
		}
	})
	return label
}

// effectCash is the effect kind that pays cash.
const effectCash = "cash"
