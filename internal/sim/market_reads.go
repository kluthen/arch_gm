package sim

// The market's exported reads, one line each: a call to the type whose
// state it reads, until the market is a package (chunk 26).
//
// @spec-link [[specification_sim_market_front]]

// Receivables is the open invoices, in the open list's order.
func (g *Game) Receivables() []Receivable { return g.market.acc.receivables() }

// AccountOutcomes lists every contract account's outcome, segments in
// scenario order, accounts in list order.
func (g *Game) AccountOutcomes() []AccountOutcome { return g.market.acc.outcomes() }

// Reputation is the company's reputation, for the omniscient view.
func (g *Game) Reputation() float64 { return g.market.segs.reputationLevel() }

// Customers is the customers of every segment.
func (g *Game) Customers() int64 { return g.market.segs.customers() }
