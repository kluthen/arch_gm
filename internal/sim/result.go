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
	"github.com/kluthen/arch_gm/internal/registry"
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
	cashFailed := func(i int) bool {
		for _, f := range cash.Failures {
			if !f.Bankrupt && f.Objective == i {
				return true
			}
		}
		return false
	}
	var in *registry.ObjectiveInputs
	holds := func(o *objective) bool {
		if in == nil {
			in = g.objectiveInputs(bankrupt)
		}
		own := *in
		own.Since = o.since
		own.Final = last
		return o.impl.Holds(own, o.params)
	}

	var failures []Failure
	if bankrupt {
		failures = append(failures, Failure{Bankrupt: true})
	}
	for i := range g.objectives {
		o := &g.objectives[i]
		if o.status != ObjectivePending {
			continue
		}
		judged, met, failed := false, false, false
		switch o.mode {
		case registry.ModeOn:
			if t == o.due {
				judged = true
				met = holds(o)
				failed = !met
			}
		case registry.ModeDuring, registry.ModePush:
			// Over a push: its period is the push's, its count moving only
			// at a minute's end.
			if t < o.first || t > o.last {
				break
			}
			judged = true
			switch {
			case o.cash:
				failed = cashFailed(i)
			case endsMinute(t) || cash.Checked || t == o.last:
				failed = !holds(o)
			}
			met = !failed && t == o.last
		case registry.ModeWholeGame:
			if cash.Checked || last {
				judged = true
				failed = !holds(o)
				met = !failed && last
			}
		case registry.ModeRenewal:
			if g.decided(o) {
				judged = true
				met = holds(o)
				failed = !met
			}
		}
		if !judged {
			continue
		}
		switch {
		case met:
			o.status = ObjectiveMet
			if !last {
				g.objectiveMet(i, o.kind)
			}
		case failed:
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

// objectiveInputs are a judgment's inputs on the state after the tick.
func (g *Game) objectiveInputs(bankrupt bool) *registry.ObjectiveInputs {
	in := &registry.ObjectiveInputs{Balance: g.books.Ledger().Balance(), Bankrupt: bankrupt, Pushes: g.market.objectivePushes(), Data: g.front.Reads().ObjectiveData()}
	for _, r := range g.market.renewals {
		in.Renewals = append(in.Renewals, r.ObjectiveRenewal)
	}
	for i := range g.market.segments {
		s := &g.market.segments[i]
		seg := registry.ObjectiveSegment{ID: s.ID, Customers: s.Customers, MRR: s.mrr(), LostUnhappy: s.LostUnhappy, LostOther: s.LostOther}
		in.Customers += seg.Customers
		in.MRR += seg.MRR
		in.Segments = append(in.Segments, seg)
	}
	return in
}

// Customers is the customers of every segment.
func (g *Game) Customers() int64 {
	var n int64
	for i := range g.market.segments {
		n += g.market.segments[i].Customers
	}
	return n
}

// Balance is the company's cash.
func (g *Game) Balance() money.Amount { return g.books.Ledger().Balance() }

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
	if g.hardware.Reads().HasHardware() {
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
	for i := range g.objectives {
		r.Objectives = append(r.Objectives, ObjectiveResult{Index: i, Kind: g.objectives[i].kind, Status: g.objectives[i].status})
	}
	for i := range g.market.segments {
		s := &g.market.segments[i]
		startCustomers, startMRR := s.spec.InitialCustomers, money.Amount(s.spec.InitialCustomers)*s.monthlyValue()
		switch {
		case !s.activeAtStart:
			// a segment an offer activated had no customers at the start
			startCustomers, startMRR = 0, 0
		case s.contract != nil:
			startCustomers, startMRR = s.contract.startCustomers, s.contract.startMRR
		}
		r.Segments = append(r.Segments, SegmentResult{
			ID: s.ID, CustomersStart: startCustomers, CustomersEnd: s.Customers,
			Won: s.Won, WonPush: s.wonPush, WonOffer: s.wonOffer, LostUnhappy: s.LostUnhappy, LostOther: s.LostOther,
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

// ExpenseLines are the recurring expense lines: the scenario's in file
// order, then those offers added in acceptance order.
func (g *Game) ExpenseLines() []scenario.Expense {
	return append(slices.Clone(g.sc.Economy.RecurringExpenses), g.books.AddedExpenses()...)
}

// ObjectiveTerms is an objective as it is judged: its kind, its parameter
// block (an added objective's offsets resolved at its acceptance) and the
// modes its kind takes.
type ObjectiveTerms struct {
	Kind   string
	Params registry.Block
	Modes  registry.ObjectiveModes
}

// ObjectiveTerms lists each objective's terms, the scenario's in file order
// then those offers added in acceptance order.
func (g *Game) ObjectiveTerms() []ObjectiveTerms {
	out := make([]ObjectiveTerms, len(g.objectives))
	for i := range g.objectives {
		o := &g.objectives[i]
		out[i] = ObjectiveTerms{Kind: o.kind, Params: o.params, Modes: o.impl.Modes()}
	}
	return out
}

// Objectives lists each objective's status, in file order.
func (g *Game) Objectives() []ObjectiveResult {
	out := make([]ObjectiveResult, len(g.objectives))
	for i := range g.objectives {
		out[i] = ObjectiveResult{Index: i, Kind: g.objectives[i].kind, Status: g.objectives[i].status}
	}
	return out
}
