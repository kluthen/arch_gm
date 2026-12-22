package market

// @spec-link [[req_contract_segments]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/rng"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/books"
)

// accountStatus is an account's status, numbered as the encoding writes it.
type accountStatus uint8

// The account statuses.
const (
	accountActive accountStatus = iota
	accountLost
)

// outlook is the account manager's read for the current term, numbered as
// the encoding writes it: none until its renewal_upcoming notice.
type outlook uint8

// The outlooks.
const (
	outlookNone outlook = iota
	outlookOnTrack
	outlookAtRisk
)

var outlookNames = map[outlook]string{outlookOnTrack: customers.OutlookOnTrack, outlookAtRisk: customers.OutlookAtRisk}

// lossCause is why a lost account left, numbered as the encoding writes it:
// none while it is active.
type lossCause uint8

// The causes.
const (
	causeNone lossCause = iota
	causeUnhappy
	causeOther
)

var causeNames = map[lossCause]string{causeUnhappy: customers.CauseUnhappy, causeOther: customers.CauseOther}

// account is one contract account (specification_contract_account_state):
// its fixed fields read from its origin, and its changing fields.
// @spec-link [[specification_contract_account_state]]
type account struct {
	// origin is where the account comes from: event −1 and its index among
	// the file's accounts of its segment, or an offer's event and effect
	// index (chunk 12b).
	OriginEvent, originIndex int64
	spec                     registry.Account

	status    accountStatus
	termStart int64 // the current term's start, in seconds from the scenario's start
	renewals  int64 // the renewals decided, which is the values drawn from stream
	term      customers.Term
	invoices  int64 // the current term's invoices issued so far (specification_contract_invoices_state)
	outlook   outlook
	lostTick  int64 // −1 while active
	cause     lossCause

	// stream is renewal:<segment>:<account>; renewal, its tick, derived
	// from the term's start: neither is encoded.
	stream  *rng.Stream
	renewal int64

	// brought is set for an account an offer brought: one an add_account
	// added, or a file account of a segment inactive at the start, whose
	// first term starts at the next 00:00 UTC after its activation
	// (specification_segment_activation). waiting is set for such an
	// account until its first term has started: it counts in no figure
	// and issues nothing. Neither is encoded.
	brought, waiting bool
}

// contract is a contract segment's accounts and what follows from them.
type contract struct {
	accounts []account // the file's in file order, then the offers' in acceptance order
	renewal  customers.Renewal
	// startCustomers and startMRR are the figures at the start, which the
	// result reports.
	startCustomers int64
	startMRR       money.Amount
}

// decidedRenewal is a renewal decided in the tick being processed.
type decidedRenewal struct {
	seg, acc int
	registry.ObjectiveRenewal
}

// accounts is the market's contract accounts: each contract segment's
// accounts, their terms, renewals, invoices and receivables. It reads the
// segments it serves and hands them their figures; it holds no game.
// @spec-link [[specification_sim_market_front]]
type accounts struct {
	// contracts are the contract segments' accounts, by segment index, nil
	// for a segment that is no contract.
	contracts []*contract
	// renewals are the renewals decided in the tick being processed, which
	// the renewal objectives are judged on.
	renewals []decidedRenewal
	// nextContract is the tick the contract step is next due at, −1 for
	// none: derived from the accounts (planContract), never encoded.
	nextContract int64

	// Its ports, handed once and never encoded: the segments, read, and
	// handed their figures; the scenario, read only; the clock, a copy; the
	// books, for the contract invoices; the notice outbox; and the
	// validator's reads, for the renewals drawn.
	segs  *segments
	sc    *scenario.Scenario
	clock clock
	books *books.Books
	out   *noticeOutbox
	reads Reads
}

// Open hands the accounts their ports.
// @spec-link [[specification_sim_market_front]]
func (acs *accounts) open(segs *segments, sc *scenario.Scenario, c clock, b *books.Books, out *noticeOutbox, reads Reads) {
	acs.segs, acs.sc, acs.clock, acs.books, acs.out, acs.reads = segs, sc, c, b, out, reads
	acs.nextContract = -1
}

// BeginTick forgets the renewals the previous tick decided.
func (acs *accounts) beginTick() { acs.renewals = acs.renewals[:0] }

// build builds the contract segments' accounts the segments' build left,
// each with its figures handed to its segment, and the start figures the
// result reports.
func (acs *accounts) build(cbs []contractBuild) {
	acs.contracts = make([]*contract, acs.segs.Len())
	for _, cb := range cbs {
		acs.buildContract(cb.seg, cb.id, cb.kind, cb.params, cb.renewal)
		c := acs.contracts[cb.seg]
		c.startCustomers, c.startMRR = acs.figures(cb.seg)
	}
}

// streamKey is an account's renewal stream's key.
func streamKey(segment, account string) string { return "renewal:" + segment + ":" + account }

// buildContract builds a contract segment's accounts from the file, each
// with its stream, in its current term at the start. A segment inactive at
// the start has its accounts waiting, their term's start 0 until an
// activation sets it.
// @spec-link [[specification_contract_account_state]]
func (acs *accounts) buildContract(i int, id string, kind registry.AccountKind, p registry.Block, renewal customers.Renewal) {
	c := &contract{renewal: renewal}
	active := acs.segs.seg(i).Active()
	for n, a := range kind.Accounts(p) {
		ac := account{
			OriginEvent: -1, originIndex: int64(n), spec: a, lostTick: -1,
			stream: rng.New(uint64(acs.sc.Seed), streamKey(id, a.ID)),
		}
		if !active {
			ac.brought, ac.waiting = true, true
			c.accounts = append(c.accounts, ac)
			continue
		}
		ac.termStart = acs.clock.TicksTo(a.Started)
		ac.renewal = acs.renewalTick(&ac)
		// The current term's invoices issued at or before the start count
		// as issued (specification_contract_invoices_state).
		ac.invoices = acs.issuedBy(&ac, 0)
		c.accounts = append(c.accounts, ac)
	}
	acs.contracts[i] = c
}

// nextMidnight is the tick of the first 00:00 UTC strictly after tick t.
// @spec-link [[specification_segment_activation]]
func (acs *accounts) nextMidnight(t int64) int64 {
	y, mo, d := acs.clock.Instant(t).Date()
	return acs.clock.TicksTo(time.Date(y, mo, d+1, 0, 0, 0, 0, time.UTC))
}

// startFirstTerm sets a brought account's first term to start at tick at:
// listed active, waiting until then.
// @spec-link [[specification_segment_activation]]
func (acs *accounts) startFirstTerm(a *account, at int64) {
	a.spec.Started = acs.clock.Instant(at)
	a.termStart, a.waiting = at, true
	a.renewal = acs.renewalTick(a)
}

// renewalTick is the tick of an account's current term's renewal.
// @spec-link [[specification_contract_account_state]]
func (acs *accounts) renewalTick(a *account) int64 {
	return acs.clock.TicksTo(customers.RenewalInstant(acs.clock.Instant(a.termStart), a.spec.TermMonths))
}

// term is an account's current term, which its invoices derive from.
func (acs *accounts) term(a *account) ledger.Term {
	return ledger.Term{
		Start: acs.clock.Instant(a.termStart), Months: a.spec.TermMonths, Invoicing: a.spec.Invoicing,
		Value: a.spec.ContractValue, PaymentDays: a.spec.PaymentTermsDays,
	}
}

// issuedBy is how many of an account's current term's invoices have their
// issue at or before tick limit.
func (acs *accounts) issuedBy(a *account, limit int64) int64 {
	term := acs.term(a)
	var k int64
	for n := term.Invoices(); k < n && acs.clock.TicksTo(term.Issued(k)) <= limit; k++ {
	}
	return k
}

// invoice is invoice k of an account's current term, the account at index
// account of the segment at index segment.
// @spec-link [[rule_contract_invoicing]]
func (acs *accounts) invoice(segment, account int, a *account, k int64) ledger.Invoice {
	term := acs.term(a)
	return ledger.Invoice{
		Segment: segment, Account: account, Amount: term.Amount(k),
		Issued: acs.clock.TicksTo(term.Issued(k)), Due: acs.clock.TicksTo(term.Due(k)),
	}
}

// buildInvoices puts in the open list the receivables at the start: the
// file accounts' invoices issued at or before the start whose paying batch
// falls strictly after it (MS v0.3 §9.3). The others were settled before
// the game.
func (acs *accounts) buildInvoices() {
	for i, c := range acs.contracts {
		if c == nil {
			continue
		}
		for k := range c.accounts {
			a := &c.accounts[k]
			for n := range a.invoices {
				if inv := acs.invoice(i, k, a, n); acs.books.Ledger().PayingBatch(inv.Due) > 0 {
					acs.books.Invoices().Add(inv)
				}
			}
		}
	}
}

// issueInvoices issues, at tick t, the invoices of an account's current
// term whose issue instant has come, in the open list.
// @spec-link [[specification_contract_invoices_state]]
func (acs *accounts) issueInvoices(segment, account int, a *account, t int64) {
	for n := acs.term(a).Invoices(); a.invoices < n; a.invoices++ {
		inv := acs.invoice(segment, account, a, a.invoices)
		if inv.Issued > t {
			return
		}
		acs.books.Invoices().Add(inv)
	}
}

// paid is an open invoice as the batch paying it books it.
func (acs *accounts) paid(inv ledger.Invoice) ledger.InvoicePaid {
	a := &acs.contracts[inv.Segment].accounts[inv.Account]
	return ledger.InvoicePaid{Account: a.spec.ID, Label: a.spec.Label, Amount: inv.Amount, Issued: acs.clock.Instant(inv.Issued)}
}

// Receivable is an open invoice, as the view shows it (MS v0.3 §9.6).
type Receivable struct {
	Segment string // the segment's id
	Account string // the account's id
	Label   string // the account's label
	Amount  money.Amount
	Issued  time.Time
	Due     time.Time
}

// @spec-link [[specification_contract_invoices_state]]
func (acs *accounts) receivables() []Receivable {
	var out []Receivable
	for _, inv := range acs.books.Invoices().List() {
		a := &acs.contracts[inv.Segment].accounts[inv.Account]
		out = append(out, Receivable{
			Segment: acs.segs.seg(inv.Segment).ID, Account: a.spec.ID, Label: a.spec.Label,
			Amount: inv.Amount, Issued: acs.clock.Instant(inv.Issued), Due: acs.clock.Instant(inv.Due),
		})
	}
	return out
}
