package market

// The offers' save: the offer list and the checks of what it must give,
// once read (the offers section).
//

import (
	"github.com/kluthen/arch_gm/internal/scenario"
)

// @spec-link [[specification_sim_market_front]]
func (of *offers) encode(e *encoder) {
	e.Int(int64(len(of.list)))
	for k := range of.list {
		o := &of.list[k]
		e.Int(int64(o.event))
		e.Int(o.occ)
		e.Byte(uint8(o.status))
		e.Int(o.opened)
		e.Int(o.answered)
		e.Int(o.rank)
	}
}

// @spec-link [[specification_sim_market_front]]
// @spec-link [[specification_offer_state]]
func (of *offers) decode(d *decoder, tick int64) {
	n := d.Count(41)
	if d.Err() != nil {
		return
	}
	of.list = of.list[:0]
	var ranks []int64
	for range n {
		o, ok := of.decodeOffer(d, tick)
		if !ok {
			return
		}
		if o.status == OfferAccepted {
			ranks = append(ranks, o.rank)
		}
		of.list = append(of.list, o)
	}
	if len(of.list) != of.firedOffers() {
		d.Fail("%d offers, and %d opportunities fired", len(of.list), of.firedOffers())
		return
	}
	if !of.checkRanks(d, len(ranks)) {
		return
	}
	if len(of.sc.Objectives)+of.addedObjectiveCount() > scenario.MaxObjectives {
		d.Fail("the accepted offers add objectives past the %d a game holds", scenario.MaxObjectives)
		return
	}
}

// decodeOffer reads the next offer of the list, in a state at tick tick:
// from an opportunity that fired then, after the offers read before it,
// and answered within its deadline, its acceptance rank set when accepted.
// @spec-link [[specification_offer_state]]
func (of *offers) decodeOffer(d *decoder, tick int64) (offer, bool) {
	var o offer
	ev := d.Int()
	o.occ = d.Int()
	o.status = OfferStatus(d.Enum(uint8(OfferLapsed)+1, "offer status"))
	o.opened, o.answered, o.rank = d.Int(), d.Int(), d.Int()
	if d.Err() != nil {
		return o, false
	}
	if ev < 0 || ev >= int64(of.events.Len()) || of.events.Event(int(ev)).Offer == nil {
		d.Fail("an offer from event %d, which opens none", ev)
		return o, false
	}
	o.event = int(ev)
	if !of.offerFired(&o) {
		d.Fail("offer %d:%d opened at tick %d by no occurrence that fired then", ev, o.occ, o.opened)
		return o, false
	}
	if k := len(of.list); k > 0 && compareOffers(&of.list[k-1], &o) >= 0 {
		d.Fail("the offers are not in opening order")
		return o, false
	}
	of.checkAnswer(d, &o, tick)
	return o, d.Err() == nil
}

// checkAnswer checks an offer's status against its answer and its
// deadline, in a state at tick tick.
// @spec-link [[specification_offer_state]]
func (of *offers) checkAnswer(d *decoder, o *offer, tick int64) {
	dl := of.deadline(o)
	switch {
	case o.status == OfferOpen && (o.answered != -1 || dl < tick):
		d.Fail("offer %s: open, answered at %d, its deadline %d, at tick %d", of.offerID(o), o.answered, dl, tick)
	case o.status != OfferOpen && (o.answered < o.opened || o.answered > dl || o.answered >= tick):
		d.Fail("offer %s: answered at tick %d, out of %d to %d", of.offerID(o), o.answered, o.opened, dl)
	case o.status == OfferLapsed && o.answered != dl:
		d.Fail("offer %s: lapsed at tick %d, not its deadline %d", of.offerID(o), o.answered, dl)
	case (o.status == OfferAccepted) != (o.rank >= 0) || o.rank < -1:
		d.Fail("offer %s: %s with acceptance rank %d", of.offerID(o), o.status, o.rank)
	}
}

// checkRanks checks that the ranks number the n accepted offers from 0 in
// the order they were answered.
// @spec-link [[specification_offer_state]]
func (of *offers) checkRanks(d *decoder, n int) bool {
	byRank := make([]*offer, n)
	for k := range of.list {
		o := &of.list[k]
		if o.status != OfferAccepted {
			continue
		}
		if o.rank >= int64(n) || byRank[o.rank] != nil {
			d.Fail("offer %s: acceptance rank %d of %d accepted", of.offerID(o), o.rank, n)
			return false
		}
		byRank[o.rank] = o
	}
	for r := 1; r < len(byRank); r++ {
		if byRank[r].answered < byRank[r-1].answered {
			d.Fail("offer %s: accepted at tick %d, before offer %s of an earlier rank", of.offerID(byRank[r]),
				byRank[r].answered, of.offerID(byRank[r-1]))
			return false
		}
	}
	return true
}

// addedObjectiveCount is how many objectives the accepted offers add.
func (of *offers) addedObjectiveCount() int {
	n := 0
	for k := range of.list {
		if of.list[k].status != OfferAccepted {
			continue
		}
		for _, ev := range of.terms(&of.list[k]).Effects {
			if ev.Kind == effectAddObjective {
				n++
			}
		}
	}
	return n
}

// effectAddObjective is the effect kind that adds an objective.
const effectAddObjective = "add_objective"

// offerFired reports whether the offer's origin fired at its opening tick.
func (of *offers) offerFired(o *offer) bool {
	ev := of.events.Event(o.event)
	if !ev.Background {
		return o.occ == 0 && ev.FiredWithEffect && ev.Tick == o.opened
	}
	return o.occ >= 1 && o.occ <= int64(len(ev.OccTicks)) && of.events.OccurrenceFiredWithEffect(o.event, int(o.occ-1)) &&
		ev.OccTicks[o.occ-1] == o.opened
}
