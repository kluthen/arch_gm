package ledger

import "github.com/kluthen/arch_gm/internal/money"

// CashObjective is a keep_cash_above objective: it fails after a cash batch,
// or an entry booked outside one, that leaves the balance below Amount.
// @spec-link [[rule_objective_keep_cash_above]]
type CashObjective struct {
	Index  int          // its index in the scenario's objectives
	Amount money.Amount // the balance it keeps above
}

// Failure is one failed cash check.
type Failure struct {
	Bankrupt  bool // the balance is below minus the overdraft
	Objective int  // otherwise, the failed objective's index in the scenario
}

// CheckCash runs the cash checks (MS §9.3) on balance: bankruptcy when it
// is below minus the overdraft, so that exactly minus the overdraft
// survives, then each cash objective it is below, in the order given (file
// order). It returns the failures in that order; none means it passed. The
// ledger judges cash only: what a failure does to the game is the
// simulation's.
// @spec-link [[module_ledger]]
// @spec-link [[rule_bankruptcy_below_overdraft]]
// @spec-link [[rule_failures_on_one_tick_ordered]]
// @spec-link [[rule_objective_keep_cash_above]]
// @spec-link [[rule_cash_checks_on_any_day]]
func CheckCash(balance, overdraft money.Amount, objectives []CashObjective) []Failure {
	var failures []Failure
	if balance < -overdraft {
		failures = append(failures, Failure{Bankrupt: true})
	}
	for _, o := range objectives {
		if balance < o.Amount {
			failures = append(failures, Failure{Objective: o.Index})
		}
	}
	return failures
}
