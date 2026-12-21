package sim

// @spec-link [[req_winning_and_losing]]
// @spec-link [[rule_objective_status]]
// @spec-link [[rule_failures_on_one_tick_ordered]]
// @spec-link [[rule_end_of_game_result]]
// @spec-link [[rule_bankruptcy_below_overdraft]]
// @spec-link [[rule_unbilled_hosting_reported]]
// @spec-link [[rule_customers_not_won_tracked]]
// @spec-link [[rule_cash_checks_on_any_day]]
// @spec-link [[rule_hardware_ledger_entry_kinds]]

import (
	"math"
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/books"
)

// The outcomes, and the reason a game won at its end gives.
const (
	OutcomeWon  = "won"
	OutcomeLost = "lost"
	ReasonEnd   = "end"
)

// checks runs the game checks of tick t (MS §6.3, steps 5 and 6), each
// pending objective judged by its mode on the state after the tick
// (specification_objective_mode): on, once, at its dated tick; during, at
// each judging point of its period (a minute's end, a tick whose cash
// checks ran, its last tick), failed at the first where it does not hold,
// met at its last tick; over the whole game, at each tick whose cash checks
// ran and at the last tick. A cash objective held during a period fails on
// the cash check result at a tick in it, never recomputed. The tick's
// failures are bankruptcy, from the cash check result, then the failed
// objectives in file order. A failure ends the game, lost; the objectives
// it leaves pending are unresolved. On the last tick, a game not lost is
// won when no objective failed.
func (g *Game) checks(t int64, cash books.TickCash) {
	last := t+1 == g.clock.EndTick()
	bankrupt := len(cash.Failures) > 0 && cash.Failures[0].Bankrupt
	var failures []Failure
	if bankrupt {
		failures = append(failures, Failure{Bankrupt: true})
	}
	j := judgment{tick: t, last: last, bankrupt: bankrupt, cash: cash}
	for i := range g.objectives.count() {
		switch g.objectives.judge(i, &j) {
		case ObjectiveMet:
			if !last {
				g.objectiveMet(i, g.objectives.kindOf(i))
			}
		case ObjectiveFailed:
			failures = append(failures, Failure{Objective: i})
			g.objectiveFailed(i, g.objectives.kindOf(i))
		}
	}

	switch {
	case len(failures) > 0:
		g.objectives.giveUp()
		g.failures = failures
		g.status = ended
		g.gameEnded(OutcomeLost, failures[0].String())
	case last:
		// The end-of-game evaluation judged every objective, met here.
		g.objectives.giveUp()
		g.status = ended
		g.gameEnded(OutcomeWon, ReasonEnd)
	}
}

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
	// Hardware is what owned hardware cost over the game: purchases,
	// travel, interventions and service fees; nil without a hardware block.
	Hardware *ledger.HardwareTotals
	// RestoreOutcomes are the last 64 restores' and tests' outcomes,
	// oldest first (MS v0.5 §15.3); none without one.
	RestoreOutcomes []RestoreOutcome
	Objectives      []ObjectiveResult
	Segments        []SegmentResult
	Omniscient      OmniscientResult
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
	WonOffer       int64 // of which brought by offers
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
		End:      g.clock.Instant(g.tick),
		Cash:     g.books.Ledger().Balance(),
		Unbilled: g.books.Ledger().Unbilled(g.tick),
	}
	if len(g.failures) > 0 {
		r.Outcome, r.Reason = OutcomeLost, g.failures[0].String()
	}
	journal := g.books.Ledger().Journal()
	if g.hardware.HasHardware() {
		totals := journal.HardwareTotals()
		r.Hardware = &totals
	}
	r.RestoreOutcomes = g.RestoreOutcomes()
	if len(r.RestoreOutcomes) == 0 {
		r.RestoreOutcomes = nil
	}
	r.LowestBalance = journal.StartingCash()
	for _, e := range journal.Entries(0) {
		r.LowestBalance = min(r.LowestBalance, e.BalanceAfter)
	}
	r.Objectives = append(r.Objectives, g.Objectives()...)
	for i := range g.marketView.Segments().Len() {
		s := g.marketView.Segments().Seg(i)
		startCustomers, startMRR := s.Spec().InitialCustomers, money.Amount(s.Spec().InitialCustomers)*s.MonthlyValue()
		switch {
		case !s.AtStart():
			// a segment an offer activated had no customers at the start
			startCustomers, startMRR = 0, 0
		case s.IsContract():
			startCustomers, startMRR = g.marketView.Accounts().Start(i)
		}
		r.Segments = append(r.Segments, SegmentResult{
			ID: s.ID(), CustomersStart: startCustomers, CustomersEnd: s.State().Customers,
			Won: s.State().Won, WonPush: s.WonPush(), WonOffer: s.WonOffer(), LostUnhappy: s.State().LostUnhappy, LostOther: s.State().LostOther,
			NotWon:   math.Round(s.State().NotWon*10) / 10,
			MRRStart: startMRR,
			MRREnd:   s.MRR(),
		})
		r.Omniscient.Segments = append(r.Omniscient.Segments, OmniscientSegment{
			ID: s.ID(), Satisfaction: s.State().Satisfaction, BadServiceCustomerMinutes: s.BadMinutes(),
		})
	}
	return r, true
}

// ExpenseLines are the recurring expense lines: the scenario's in file
// order, then those offers added in acceptance order.
func (g *Game) ExpenseLines() []scenario.Expense {
	return append(slices.Clone(g.sc.Economy.RecurringExpenses), g.books.AddedExpenses()...)
}
