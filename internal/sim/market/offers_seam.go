package market

// The offers' read methods (spec D611): what the tests ask of the offers that
// opened, as a record, never the fields.
//

// OfferRec is an offer that has opened, as the tests read it.
// @spec-link [[specification_sim_market_api]]
type OfferRec struct {
	Event    int
	Occ      int64
	Status   OfferStatus
	Opened   int64
	Answered int64
	Rank     int64
}

// Count is the number of offers that have opened.
func (of *offers) Count() int { return len(of.list) }

// Rec is offer k's record.
// @spec-link [[specification_sim_market_api]]
func (of *offers) Rec(k int) OfferRec {
	o := of.list[k]
	return OfferRec{Event: o.event, Occ: o.occ, Status: o.status, Opened: o.opened, Answered: o.answered, Rank: o.rank}
}

// OpenOffer is the index of the open offer of the event with the id.
func (of *offers) OpenOffer(id string) (int, bool) { return of.openIndex(id) }
