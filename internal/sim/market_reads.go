package sim

// The market's exported reads, one line each: a call to the type whose
// state it reads, until the market is a package (chunk 29).
//
// @spec-link [[specification_sim_market_front]]
// @spec-link [[specification_offer_state]]

import "time"

// Receivables is the open invoices, in the open list's order.
func (g *Game) Receivables() []Receivable { return g.market.Accounts().Receivables() }

// AccountOutcomes lists every contract account's outcome, segments in
// scenario order, accounts in list order.
func (g *Game) AccountOutcomes() []AccountOutcome { return g.market.Accounts().Outcomes() }

// Reputation is the company's reputation, for the omniscient view.
func (g *Game) Reputation() float64 { return g.market.Segments().ReputationLevel() }

// Customers is the customers of every segment.
func (g *Game) Customers() int64 { return g.market.Segments().Customers() }

// OfferInfo is one offer that has opened, as the views read it.
type OfferInfo struct {
	ID           string
	Category     string
	Title        string
	Offer        string // the terms, in words
	Requirements string // empty for none
	Opened       time.Time
	Deadline     time.Time
	Status       OfferStatus
	Answered     time.Time // zero while open
	OpenedTick   int64
	Effects      []EffectInfo // in order, each with its sentence
}

// Offers lists every offer that has opened, in opening order, each with its
// effects in words.
func (g *Game) Offers() []OfferInfo {
	out := g.market.Offers().Infos()
	for k := range out {
		out[k].Effects = g.effectInfos(k)
	}
	return out
}

// OfferOpenedSince reports whether an offer opened at or after tick since.
func (g *Game) OfferOpenedSince(since int64) bool { return g.market.Offers().OpenedSince(since) }
