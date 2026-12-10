package sim

// @spec-link [[req_winning_and_losing]]
// @spec-link [[rule_objective_status]]
// @spec-link [[rule_failures_on_one_tick_ordered]]
// @spec-link [[rule_end_of_game_result]]
// @spec-link [[rule_bankruptcy_below_overdraft]]
// @spec-link [[rule_unbilled_hosting_reported]]
// @spec-link [[rule_customers_not_won_tracked]]
// @spec-link [[rule_cash_checks_on_any_day]]

import (
	"math"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// The outcomes, and the reason a game won at its end gives.
const (
	OutcomeWon  = "won"
	OutcomeLost = "lost"
	ReasonEnd   = "end"
)

// checks runs the game checks of tick t (MS §6.3, steps 5 and 6). An
// objective is judged on a tick where its judgment can change: a tick whose
// cash checks ran (after its batch, a 1st's or any day's, or after an entry
// booked outside a batch), its dated tick, and the last tick, where the end-of-game
// evaluation judges every objective still pending. The tick's failures are
// bankruptcy, from the cash check result, then the failed objectives in
// file order, the cash objectives' failures taken from that same result,
// never recomputed. A failure ends the game, lost; the objectives it leaves
// pending are unresolved. On the last tick, a game not lost is won when
// every objective is met.
func (g *Game) checks(t int64, cash tickCash) {
	last := t+1 == g.clock.endTick
	bankrupt := len(cash.failures) > 0 && cash.failures[0].Bankrupt
	cashFailed := func(i int) bool {
		for _, f := range cash.failures {
			if !f.Bankrupt && f.Objective == i {
				return true
			}
		}
		return false
	}
	customers := g.Customers()

	var failures []Failure
	if bankrupt {
		failures = append(failures, Failure{Bankrupt: true})
	}
	for i := range g.objectives {
		o := &g.objectives[i]
		if o.status != ObjectivePending {
			continue
		}
		due := o.dated && o.due == t
		if !cash.checked && !due && !last {
			continue
		}
		j := o.impl.Judge(registry.ObjectiveCheck{
			Tick: t, Customers: customers, Bankrupt: bankrupt, CashFailed: cashFailed(i), Due: due, End: last,
		}, o.params)
		switch j {
		case registry.Met:
			o.status = ObjectiveMet
			if !last {
				g.objectiveMet(i, o.kind)
			}
		case registry.Failed:
			o.status = ObjectiveFailed
			failures = append(failures, Failure{Objective: i})
			g.objectiveFailed(i, o.kind)
		}
	}

	switch {
	case len(failures) > 0:
		for i := range g.objectives {
			if g.objectives[i].status == ObjectivePending {
				g.objectives[i].status = ObjectiveUnresolved
			}
		}
		g.failures = failures
		g.status = ended
		g.gameEnded(OutcomeLost, failures[0].String())
	case last:
		// The end-of-game evaluation judged every objective, met here.
		for i := range g.objectives {
			if g.objectives[i].status == ObjectivePending {
				g.objectives[i].status = ObjectiveUnresolved
			}
		}
		g.status = ended
		g.gameEnded(OutcomeWon, ReasonEnd)
	}
}

// Customers is the customers of every segment.
func (g *Game) Customers() int64 {
	var n int64
	for i := range g.segments {
		n += g.segments[i].Customers
	}
	return n
}

// Balance is the company's cash.
func (g *Game) Balance() money.Amount { return g.ledger.Balance() }

// Result is the end-of-game result (MS §11.6): its player part, then the
// omniscient part.
type Result struct {
	Outcome  string    // won or lost
	Reason   string    // end, bankrupt or objective_failed:<index>
	Failures []Failure // every failure of the final tick, in order
	End      time.Time // the instant the game ended
	Cash     money.Amount
	// LowestBalance is the lowest balance reached: the starting cash or the
	// balance after an entry.
	LowestBalance money.Amount
	Unbilled      money.Amount // the current month's hosting, not booked
	Objectives    []ObjectiveResult
	Segments      []SegmentResult
	Omniscient    OmniscientResult
}

// ObjectiveResult is one objective's status at the end.
type ObjectiveResult struct {
	Index  int
	Kind   string
	Status ObjectiveStatus
}

// SegmentResult is one segment's part of the player result.
type SegmentResult struct {
	ID             string
	CustomersStart int64
	CustomersEnd   int64
	Won            int64 // every customer who joined, whatever brought them
	WonPush        int64 // of which from marketing pushes
	LostUnhappy    int64
	LostOther      int64
	NotWon         float64 // rounded to one decimal
	MRRStart       money.Amount
	MRREnd         money.Amount
}

// OmniscientResult is what the omniscient result adds.
type OmniscientResult struct {
	Segments []OmniscientSegment
}

// OmniscientSegment is one segment's part of the omniscient result.
type OmniscientSegment struct {
	ID           string
	Satisfaction float64
	// BadServiceCustomerMinutes is the customer-minutes of bad service:
	// minutes whose Apdex was below adequacy, times the customers active.
	BadServiceCustomerMinutes float64
}

// Result gives the end-of-game result once the game has ended; ok is false
// while it runs.
func (g *Game) Result() (r Result, ok bool) {
	if g.status != ended {
		return Result{}, false
	}
	r = Result{
		Outcome:  OutcomeWon,
		Reason:   ReasonEnd,
		Failures: append([]Failure(nil), g.failures...),
		End:      g.clock.instant(g.tick),
		Cash:     g.ledger.Balance(),
		Unbilled: g.ledger.Unbilled(g.tick),
	}
	if len(g.failures) > 0 {
		r.Outcome, r.Reason = OutcomeLost, g.failures[0].String()
	}
	journal := g.ledger.Journal()
	r.LowestBalance = journal.StartingCash()
	for _, e := range journal.Entries(0) {
		r.LowestBalance = min(r.LowestBalance, e.BalanceAfter)
	}
	for i := range g.objectives {
		r.Objectives = append(r.Objectives, ObjectiveResult{Index: i, Kind: g.objectives[i].kind, Status: g.objectives[i].status})
	}
	for i := range g.segments {
		s := &g.segments[i]
		startCustomers, startMRR := s.spec.InitialCustomers, money.Amount(s.spec.InitialCustomers)*s.monthlyValue()
		if s.contract != nil {
			startCustomers, startMRR = s.contract.startCustomers, s.contract.startMRR
		}
		r.Segments = append(r.Segments, SegmentResult{
			ID: s.ID, CustomersStart: startCustomers, CustomersEnd: s.Customers,
			Won: s.Won, WonPush: s.wonPush, LostUnhappy: s.LostUnhappy, LostOther: s.LostOther,
			NotWon:   math.Round(s.NotWon*10) / 10,
			MRRStart: startMRR,
			MRREnd:   s.mrr(),
		})
		r.Omniscient.Segments = append(r.Omniscient.Segments, OmniscientSegment{
			ID: s.ID, Satisfaction: s.Satisfaction, BadServiceCustomerMinutes: s.badMinutes,
		})
	}
	return r, true
}

// Objectives lists each objective's status, in file order.
func (g *Game) Objectives() []ObjectiveResult {
	out := make([]ObjectiveResult, len(g.objectives))
	for i := range g.objectives {
		out[i] = ObjectiveResult{Index: i, Kind: g.objectives[i].kind, Status: g.objectives[i].status}
	}
	return out
}
