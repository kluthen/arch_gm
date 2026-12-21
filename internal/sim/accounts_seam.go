package sim

// The accounts' read and force methods (spec D611): what the tests ask of a
// contract and of its accounts, and the states they set by hand, never the
// fields. A handle holds the pointer; the Force methods are plain writes that
// only test files call, held by TestNoGameCodeCallsAForce.
//
// @spec-link [[specification_sim_market_api]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/customers"
)

// AccountsSeam is the accounts' handle for the tests, apart from the type so
// its method count holds.
type AccountsSeam struct{ acs *accounts }

// accountsSeam is the accounts' handle.
func accountsSeam(acs *accounts) AccountsSeam { return AccountsSeam{acs} }

// NextContract is the tick the contract step is next due at, −1 for none.
func (v AccountsSeam) NextContract() int64 { return v.acs.nextContract }

// HasContract reports whether segment seg is a contract segment.
func (v AccountsSeam) HasContract(seg int) bool { return v.acs.contracts[seg] != nil }

// Contract is segment seg's contract handle.
func (v AccountsSeam) Contract(seg int) ContractSeam { return ContractSeam{v.acs.contracts[seg]} }

// Account is account k of segment seg's handle.
func (v AccountsSeam) Account(seg, k int) AccSeam {
	return AccSeam{&v.acs.contracts[seg].accounts[k]}
}

// RBarAndP are what the account's renewal reads now.
func (v AccountsSeam) RBarAndP(seg int, a AccSeam) (rBar, p float64) {
	return v.acs.rBarAndP(seg, a.a)
}

// ContractSeam is a contract segment's accounts' handle for the tests.
type ContractSeam struct{ c *contract }

// ContractOf is segment seg's contract handle.
func (acs *accounts) ContractOf(seg int) ContractSeam { return ContractSeam{acs.contracts[seg]} }

// AccountCount is the number of accounts.
func (v ContractSeam) AccountCount() int { return len(v.c.accounts) }

// Account is account k's handle.
func (v ContractSeam) Account(k int) AccSeam { return AccSeam{&v.c.accounts[k]} }

// ForceTruncate keeps the first n accounts.
func (v ContractSeam) ForceTruncate(n int) { v.c.accounts = v.c.accounts[:n] }

// AccSeam is an account's handle for the tests.
type AccSeam struct{ a *account }

// ID is the account's id in its spec.
func (v AccSeam) ID() string { return v.a.spec.ID }

// OriginEvent and OriginIndex are where the account comes from.
func (v AccSeam) OriginEvent() int64 { return v.a.originEvent }
func (v AccSeam) OriginIndex() int64 { return v.a.originIndex }

// Active and Lost say the account's status.
func (v AccSeam) Active() bool { return v.a.status == accountActive }
func (v AccSeam) Lost() bool   { return v.a.status == accountLost }

// Outlook is the account manager's read, empty until its renewal_upcoming
// notice; Cause is why a lost account left, empty while it is active.
func (v AccSeam) Outlook() string { return outlookNames[v.a.outlook] }
func (v AccSeam) Cause() string   { return causeNames[v.a.cause] }

// LostTick is the tick the account was lost at, −1 while active.
func (v AccSeam) LostTick() int64 { return v.a.lostTick }

// TermStart is the current term's start.
func (v AccSeam) TermStart() int64 { return v.a.termStart }

// Renewals is the renewals decided.
func (v AccSeam) Renewals() int64 { return v.a.renewals }

// Invoices is the current term's invoices issued so far.
func (v AccSeam) Invoices() int64 { return v.a.invoices }

// Term is the current term's R sums.
func (v AccSeam) Term() customers.Term { return v.a.term }

// RenewalTick is the tick the account's renewal is decided at.
func (v AccSeam) RenewalTick() int64 { return v.a.renewal }

// Waiting reports whether its first term has not started.
func (v AccSeam) Waiting() bool { return v.a.waiting }

// Draw is the next value of the account's renewal stream.
func (v AccSeam) Draw() float64 { return v.a.stream.Float64() }

// ForceRenewals sets the renewals decided.
func (v AccSeam) ForceRenewals(n int64) { v.a.renewals = n }

// ForceTerm sets the current term's R sums.
func (v AccSeam) ForceTerm(t customers.Term) { v.a.term = t }

// ForceInvoices sets the term's invoices issued.
func (v AccSeam) ForceInvoices(n int64) { v.a.invoices = n }

// String is the account's fields, for a test's failure message.
func (v AccSeam) String() string { return fmt.Sprintf("%+v", *v.a) }
