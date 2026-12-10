package sim

// @spec-link [[specification_contract_account_state]]
// @spec-link [[specification_contract_renewal_step]]
// @spec-link [[rule_renewal_after_end_pending]]
// @spec-link [[req_contract_segments]]
// @spec-link [[rule_renewal_by_draw]]
// @spec-link [[specification_contract_invoices_state]]
// @spec-link [[rule_contract_invoicing]]
// @spec-link [[specification_segment_activation]]

import (
	"fmt"
	"math"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/rng"
	"github.com/kluthen/arch_gm/internal/scenario"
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
type account struct {
	// origin is where the account comes from: event −1 and its index among
	// the file's accounts of its segment, or an offer's event and effect
	// index (chunk 12b).
	originEvent, originIndex int64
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
	// users and mrr are the active accounts' figures, recomputed whenever
	// an account's status changes or an account joins.
	users int64
	mrr   money.Amount
	// startCustomers and startMRR are the figures at the start, which the
	// result reports.
	startCustomers int64
	startMRR       money.Amount
}

// streamKey is an account's renewal stream's key.
func streamKey(segment, account string) string { return "renewal:" + segment + ":" + account }

// buildContract builds a contract segment's accounts from the file, each
// with its stream, in its current term at the start. A segment inactive at
// the start has its accounts waiting, their term's start 0 until an
// activation sets it.
func (g *Game) buildContract(seg *segment, id string, kind registry.AccountKind, p registry.Block, renewal customers.Renewal) {
	c := &contract{renewal: renewal}
	for i, a := range kind.Accounts(p) {
		ac := account{
			originEvent: -1, originIndex: int64(i), spec: a, lostTick: -1,
			stream: rng.New(uint64(g.sc.Seed), streamKey(id, a.ID)),
		}
		if !seg.active {
			ac.brought, ac.waiting = true, true
			c.accounts = append(c.accounts, ac)
			continue
		}
		ac.termStart = g.clock.ticksTo(a.Started)
		ac.renewal = g.renewalTick(&ac)
		// The current term's invoices issued at or before the start count
		// as issued (specification_contract_invoices_state).
		ac.invoices = g.issuedBy(&ac, 0)
		c.accounts = append(c.accounts, ac)
	}
	seg.contract = c
}

// nextMidnight is the tick of the first 00:00 UTC strictly after tick t.
func (g *Game) nextMidnight(t int64) int64 {
	y, m, d := g.clock.instant(t).Date()
	return g.clock.ticksTo(time.Date(y, m, d+1, 0, 0, 0, 0, time.UTC))
}

// startFirstTerm sets a brought account's first term to start at tick at:
// listed active, waiting until then.
func (g *Game) startFirstTerm(a *account, at int64) {
	a.spec.Started = g.clock.instant(at)
	a.termStart, a.waiting = at, true
	a.renewal = g.renewalTick(a)
}

// renewalTick is the tick of an account's current term's renewal.
func (g *Game) renewalTick(a *account) int64 {
	return g.clock.ticksTo(customers.RenewalInstant(g.clock.instant(a.termStart), a.spec.TermMonths))
}

// term is an account's current term, which its invoices derive from.
func (g *Game) term(a *account) ledger.Term {
	return ledger.Term{
		Start: g.clock.instant(a.termStart), Months: a.spec.TermMonths, Invoicing: a.spec.Invoicing,
		Value: a.spec.ContractValue, PaymentDays: a.spec.PaymentTermsDays,
	}
}

// issuedBy is how many of an account's current term's invoices have their
// issue at or before tick limit.
func (g *Game) issuedBy(a *account, limit int64) int64 {
	term := g.term(a)
	var k int64
	for n := term.Invoices(); k < n && g.clock.ticksTo(term.Issued(k)) <= limit; k++ {
	}
	return k
}

// invoice is invoice k of an account's current term, the account at index
// account of the segment at index segment.
func (g *Game) invoice(segment, account int, a *account, k int64) ledger.Invoice {
	term := g.term(a)
	return ledger.Invoice{
		Segment: segment, Account: account, Amount: term.Amount(k),
		Issued: g.clock.ticksTo(term.Issued(k)), Due: g.clock.ticksTo(term.Due(k)),
	}
}

// buildInvoices puts in the open list the receivables at the start: the
// file accounts' invoices issued at or before the start whose paying batch
// falls strictly after it (MS v0.3 §9.3). The others were settled before
// the game.
func (g *Game) buildInvoices() {
	for i := range g.segments {
		c := g.segments[i].contract
		if c == nil {
			continue
		}
		for k := range c.accounts {
			a := &c.accounts[k]
			for n := range a.invoices {
				if inv := g.invoice(i, k, a, n); g.ledger.PayingBatch(inv.Due) > 0 {
					g.invoices.Add(inv)
				}
			}
		}
	}
}

// issueInvoices issues, at tick t, the invoices of an account's current
// term whose issue instant has come, in the open list.
func (g *Game) issueInvoices(segment, account int, a *account, t int64) {
	for n := g.term(a).Invoices(); a.invoices < n; a.invoices++ {
		inv := g.invoice(segment, account, a, a.invoices)
		if inv.Issued > t {
			return
		}
		g.invoices.Add(inv)
	}
}

// paid is an open invoice as the batch paying it books it.
func (g *Game) paid(inv ledger.Invoice) ledger.InvoicePaid {
	a := &g.segments[inv.Segment].contract.accounts[inv.Account]
	return ledger.InvoicePaid{Account: a.spec.ID, Label: a.spec.Label, Amount: inv.Amount, Issued: g.clock.instant(inv.Issued)}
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

// Receivables is the open invoices, in the open list's order.
func (g *Game) Receivables() []Receivable {
	var out []Receivable
	for _, inv := range g.invoices.List() {
		a := &g.segments[inv.Segment].contract.accounts[inv.Account]
		out = append(out, Receivable{
			Segment: g.segments[inv.Segment].ID, Account: a.spec.ID, Label: a.spec.Label,
			Amount: inv.Amount, Issued: g.clock.instant(inv.Issued), Due: g.clock.instant(inv.Due),
		})
	}
	return out
}

// invoicesSection is the open invoices' optional state section, present in
// a scenario with a contract segment and registered after the accounts':
// the list's length, then each invoice's segment, account, amount in
// micro-units, issue and due instants (specification_contract_invoices_state).
var invoicesSection = &optionalSection{
	name:    "contract_invoices",
	present: accountsSection.present,
	encode: func(g *Game, e *encoder) {
		list := g.invoices.List()
		e.int(int64(len(list)))
		for _, inv := range list {
			e.int(int64(inv.Segment))
			e.int(int64(inv.Account))
			e.int(int64(inv.Amount))
			e.int(inv.Issued)
			e.int(inv.Due)
		}
	},
	decode: func(g *Game, d *decoder) {
		list := make([]ledger.Invoice, d.count(40))
		for i := range list {
			inv := ledger.Invoice{Segment: int(d.int()), Account: int(d.int()), Amount: money.Amount(d.int()), Issued: d.int(), Due: d.int()}
			if d.err != nil {
				return
			}
			if err := g.checkInvoice(inv); err != nil {
				d.fail("open invoice %d: %v", i, err)
				return
			}
			list[i] = inv
		}
		if !ledger.Sorted(list) {
			d.fail("the open invoices are not in issue order, then segment, then account")
			return
		}
		g.invoices.Set(list)
	},
}

// checkInvoice refuses an open invoice out of range: no such account, an
// amount below 0, a due instant other than its issue plus the account's
// payment terms, an issue the game has not reached, or a paying batch
// already past.
func (g *Game) checkInvoice(inv ledger.Invoice) error {
	if inv.Segment < 0 || inv.Segment >= len(g.segments) || g.segments[inv.Segment].contract == nil {
		return fmt.Errorf("segment %d is no contract segment", inv.Segment)
	}
	c := g.segments[inv.Segment].contract
	if inv.Account < 0 || inv.Account >= len(c.accounts) {
		return fmt.Errorf("segment %s has no account %d", g.segments[inv.Segment].ID, inv.Account)
	}
	a := &c.accounts[inv.Account]
	switch {
	case inv.Amount < 0:
		return fmt.Errorf("account %s: an amount of %d", a.spec.ID, inv.Amount)
	case inv.Due != inv.Issued+a.spec.PaymentTermsDays*secondsPerDay:
		return fmt.Errorf("account %s: issued at %d and due at %d, at net %d", a.spec.ID, inv.Issued, inv.Due, a.spec.PaymentTermsDays)
	case inv.Issued > max(0, g.tick-1):
		return fmt.Errorf("account %s: issued at tick %d, not yet reached", a.spec.ID, inv.Issued)
	}
	if b := g.ledger.PayingBatch(inv.Due); b <= 0 || b < g.tick {
		return fmt.Errorf("account %s: its paying batch at tick %d is past", a.spec.ID, b)
	}
	return nil
}

// customers, its users and its MRR. A segment not active has none.
func (s *segment) figures() {
	c := s.contract
	var n, users int64
	var values []money.Amount
	if s.active {
		for i := range c.accounts {
			a := &c.accounts[i]
			if a.status == accountActive && !a.waiting {
				n++
				users += a.spec.Users
				values = append(values, a.spec.ContractValue)
			}
		}
	}
	s.Customers, c.users, c.mrr = n, users, customers.ContractMRR(values)
}

// people is who makes a segment's traffic: a contract segment's users, the
// customers of any other.
func (s *segment) people() int64 {
	if s.contract != nil {
		return s.contract.users
	}
	return s.Customers
}

// mrr is the segment's monthly recurring revenue: a contract segment's
// accounts', each other customer's monthly value.
func (s *segment) mrr() money.Amount {
	if s.contract != nil {
		return s.contract.mrr
	}
	return money.Amount(s.Customers) * s.monthlyValue()
}

// accumulateTerms adds the minute's R to every active account's R_term when
// the segment had traffic in it: the satisfaction stage's last step, after
// the satisfaction model has run.
func (s *segment) accumulateTerms(in customers.MinuteInputs) {
	if s.contract == nil {
		return
	}
	for i := range s.contract.accounts {
		if a := &s.contract.accounts[i]; a.status == accountActive && !a.waiting {
			a.term.Add(in, s.Remembered)
		}
	}
}

// accountsSection is the contract accounts' optional state section, present
// in a scenario with a contract segment: for each contract segment in
// scenario order, the length of its account list, then each account's
// origin, status, term's start, renewals decided, R sum and count, invoices
// issued, outlook, lost tick and cause. Decoding rebuilds the streams, the
// renewals' ticks and the segments' figures.
var accountsSection = &optionalSection{
	name: "contract_accounts",
	present: func(s *scenario.Scenario) bool {
		for _, g := range s.Customers.Segments {
			if g.Kind == customers.KindContract {
				return true
			}
		}
		return false
	},
	encode: func(g *Game, e *encoder) {
		for i := range g.segments {
			c := g.segments[i].contract
			if c == nil {
				continue
			}
			e.int(int64(len(c.accounts)))
			for k := range c.accounts {
				a := &c.accounts[k]
				e.int(a.originEvent)
				e.int(a.originIndex)
				e.byte(uint8(a.status))
				e.int(a.termStart)
				e.int(a.renewals)
				e.float(a.term.Sum)
				e.int(a.term.Count)
				e.int(a.invoices)
				e.byte(uint8(a.outlook))
				e.int(a.lostTick)
				e.byte(uint8(a.cause))
			}
		}
	},
	decode: func(g *Game, d *decoder) {
		for i := range g.segments {
			s := &g.segments[i]
			if s.contract == nil {
				continue
			}
			if err := g.decodeAccounts(s, d); err != nil {
				d.fail("segment %s: %v", s.ID, err)
				return
			}
		}
		g.planContract()
	},
}

// termAfter reports whether an account's term's start is the one its
// renewals decided give: its file term's start, renewed once per renewal
// decided, the last one excepted for a lost account, each at or before the
// tick the game is at.
func (g *Game) termAfter(a *account) bool {
	renewed := a.renewals
	if a.status == accountLost {
		renewed--
	}
	if renewed < 0 {
		return false
	}
	t := g.clock.ticksTo(a.spec.Started)
	for range renewed {
		if t = g.clock.ticksTo(customers.RenewalInstant(g.clock.instant(t), a.spec.TermMonths)); t >= g.tick {
			return false
		}
	}
	return t == a.termStart
}

// decodeAccounts reads one contract segment's accounts over those New
// built from the file, then the accounts offers added, each one's fields
// read from the add_account effect its origin names, refusing a value out
// of range. An account an offer brought is checked in the consistency
// pass, once the offers are read (spec D244).
func (g *Game) decodeAccounts(s *segment, d *decoder) error {
	c := s.contract
	file := len(c.accounts)
	n := d.count(67)
	if d.err != nil {
		return nil
	}
	if n < file {
		return fmt.Errorf("%d accounts, fewer than the file's %d", n, file)
	}
	for range n - file {
		c.accounts = append(c.accounts, account{brought: true, lostTick: -1})
	}
	brought := false
	for k := range c.accounts {
		a := &c.accounts[k]
		ev, idx := d.int(), d.int()
		a.status = accountStatus(d.enum(uint8(accountLost)+1, "account status"))
		a.termStart = d.int()
		a.renewals = d.int()
		a.term = customers.Term{Sum: d.float(), Count: d.int()}
		a.invoices = d.int()
		a.outlook = outlook(d.enum(uint8(outlookAtRisk)+1, "outlook"))
		a.lostTick = d.int()
		a.cause = lossCause(d.enum(uint8(causeOther)+1, "cause"))
		if d.err != nil {
			return nil
		}
		if k >= file {
			spec, ok := g.addedAccount(s, ev, idx)
			if !ok {
				return fmt.Errorf("account %d: origin (%d, %d), no add_account on this segment", k, ev, idx)
			}
			a.originEvent, a.originIndex, a.spec = ev, idx, spec
		} else if ev != a.originEvent || idx != a.originIndex {
			return fmt.Errorf("account %d: origin (%d, %d), not the file's (-1, %d)", k, ev, idx, k)
		}
		if a.brought {
			brought = true
			continue
		}
		if err := g.checkAccount(s, a, g.issueLimit(a)); err != nil {
			return err
		}
	}
	if brought {
		return nil
	}
	return g.checkFigures(s)
}

// checkAccount checks an account's changing fields against its term's
// start and the tick the game is at, its invoices issued to tick limit,
// then rebuilds its renewal tick and its stream.
func (g *Game) checkAccount(s *segment, a *account, limit int64) error {
	c := s.contract
	switch {
	case !g.termAfter(a):
		return fmt.Errorf("account %s: %d renewals decided, and a term started at tick %d", a.spec.ID, a.renewals, a.termStart)
	case a.term.Count < 0 || a.term.Count > g.tick/60 || !(a.term.Sum >= 0 && a.term.Sum <= float64(a.term.Count)) || math.IsNaN(a.term.Sum):
		return fmt.Errorf("account %s: R_term's sum %v over %d minutes", a.spec.ID, a.term.Sum, a.term.Count)
	case a.invoices != g.issuedBy(a, limit):
		return fmt.Errorf("account %s: %d invoices issued", a.spec.ID, a.invoices)
	case a.status == accountActive && (a.lostTick != -1 || a.cause != causeNone):
		return fmt.Errorf("account %s: active, lost at tick %d for cause %d", a.spec.ID, a.lostTick, a.cause)
	case a.status == accountLost && (a.lostTick < 0 || a.lostTick >= g.tick || a.cause == causeNone || a.outlook != outlookNone):
		return fmt.Errorf("account %s: lost at tick %d for cause %d with outlook %d", a.spec.ID, a.lostTick, a.cause, a.outlook)
	}
	a.renewal = g.renewalTick(a)
	notice := c.noticeTick(a)
	switch {
	case a.status == accountActive && a.renewal < g.tick:
		return fmt.Errorf("account %s: active, its renewal at tick %d already past", a.spec.ID, a.renewal)
	case a.status == accountActive && a.outlook == outlookNone && notice < min(g.tick, g.clock.endTick):
		return fmt.Errorf("account %s: no outlook, and its notice was due at tick %d", a.spec.ID, notice)
	case a.status == accountActive && a.outlook != outlookNone && notice >= g.tick:
		return fmt.Errorf("account %s: an outlook before its notice, due at tick %d", a.spec.ID, notice)
	case a.status == accountLost && a.lostTick != a.renewal:
		return fmt.Errorf("account %s: lost at tick %d, and its renewal was at %d", a.spec.ID, a.lostTick, a.renewal)
	}
	a.stream = rng.New(uint64(g.sc.Seed), streamKey(s.ID, a.spec.ID))
	for range a.renewals {
		a.stream.Float64()
	}
	return nil
}

// checkFigures recomputes a contract segment's figures from its accounts
// and refuses customers the accounts do not give.
func (g *Game) checkFigures(s *segment) error {
	n := s.Customers
	s.figures()
	if s.Customers != n {
		return fmt.Errorf("%d customers, and %d active accounts", n, s.Customers)
	}
	return nil
}

// checkBrought checks, in the consistency pass, an account an offer
// brought whose first term starts at tick first, −1 while its segment
// waits for an activation: until then the account is as built, then as
// startFirstTerm left it until the game has run its first term's start,
// then checked as any other, its invoices issued from its first term's
// start on (spec D244).
func (g *Game) checkBrought(s *segment, a *account, first int64) error {
	pristine := a.status == accountActive && a.renewals == 0 && a.term == (customers.Term{}) && a.invoices == 0 &&
		a.outlook == outlookNone && a.lostTick == -1 && a.cause == causeNone
	switch {
	case first < 0:
		if !pristine || a.termStart != 0 {
			return fmt.Errorf("account %s: not as built, and its segment is not active", a.spec.ID)
		}
		return nil
	case first >= g.tick:
		if !pristine || a.termStart != first {
			return fmt.Errorf("account %s: not waiting for its first term at tick %d", a.spec.ID, first)
		}
		g.startFirstTerm(a, first)
		a.stream = rng.New(uint64(g.sc.Seed), streamKey(s.ID, a.spec.ID))
		return nil
	}
	a.spec.Started = g.clock.instant(first)
	a.waiting = false
	return g.checkAccount(s, a, g.issueLimit(a))
}

// addedAccount is the account the add_account effect idx of event ev adds
// to segment s, or false when that effect is none.
func (g *Game) addedAccount(s *segment, ev, idx int64) (registry.Account, bool) {
	if ev < 0 || ev >= int64(len(g.events)) || g.events[ev].offer == nil {
		return registry.Account{}, false
	}
	effects := g.events[ev].offer.Effects
	if idx < 0 || idx >= int64(len(effects)) || effects[idx].Kind != effectAddAccount {
		return registry.Account{}, false
	}
	e, err := g.set.Effects.Lookup(effects[idx].Kind)
	if err != nil {
		return registry.Account{}, false
	}
	var found registry.Account
	ok := false
	e.Impl.Apply(&effectGame{g: g, peek: func(segment string, a registry.Account) {
		found, ok = a, segment == s.ID
	}}, effects[idx].Params)
	return found, ok
}

// issueLimit is the last tick an account's invoices have been issued to:
// the tick before the game's, or the tick it was lost at for a lost
// account.
func (g *Game) issueLimit(a *account) int64 {
	if a.status == accountLost {
		return a.lostTick
	}
	return max(0, g.tick-1)
}

// seqContract is the contract step's sequence in the billing class: it
// applies before the month's billing or the daily batch due on its tick
// (specification_contract_renewal_step).
const seqContract = -1

// noticeTick is the tick of the renewal_upcoming notice of an account's
// current term: notice_ahead before its renewal, or the term's start or
// the game's when that is later.
func (c *contract) noticeTick(a *account) int64 {
	return max(0, a.termStart, a.renewal-seconds(c.renewal.NoticeAhead()))
}

// planContract sets the tick the contract step is next due at: the
// earliest renewal_upcoming notice not yet given, renewal or invoice to
// issue of an active account of an active contract segment, within the
// game; −1 for none.
// It is derived from the state, never encoded.
func (g *Game) planContract() {
	g.nextContract = -1
	next := func(t int64) {
		if t < g.clock.endTick && (g.nextContract < 0 || t < g.nextContract) {
			g.nextContract = t
		}
	}
	for i := range g.segments {
		s := &g.segments[i]
		if s.contract == nil || !s.active {
			continue
		}
		for k := range s.contract.accounts {
			a := &s.contract.accounts[k]
			if a.status != accountActive {
				continue
			}
			if a.waiting {
				next(a.termStart)
				continue
			}
			if a.outlook == outlookNone {
				next(s.contract.noticeTick(a))
			}
			next(a.renewal)
			if a.invoices < g.term(a).Invoices() {
				next(g.invoice(i, k, a, a.invoices).Issued)
			}
		}
	}
}

// contractStep is the contract step at tick t: contract segments in
// scenario order, each one's accounts in list order, each account's
// renewal_upcoming notice if due, then its renewal if due, then the
// invoices of its current term whose issue instant has come, a renewed
// account's first among them. A renewal is decided only on a tick before
// the end tick, from the R the last minute's end left.
func (g *Game) contractStep(t int64) {
	for i := range g.segments {
		s := &g.segments[i]
		if s.contract == nil || !s.active {
			continue
		}
		for k := range s.contract.accounts {
			a := &s.contract.accounts[k]
			if a.status != accountActive {
				continue
			}
			if a.waiting {
				if a.termStart != t {
					continue
				}
				g.firstTermStarts(s, a)
			}
			g.renewalUpcoming(s, a, t)
			if a.renewal == t {
				g.renew(s, a, t)
				// A term shorter than notice_ahead has its notice at its
				// start.
				g.renewalUpcoming(s, a, t)
			}
			if a.status == accountActive {
				g.issueInvoices(i, k, a, t)
			}
		}
	}
	g.planContract()
}

// firstTermStarts starts a brought account's first term: it counts from
// now, once in the segment's won and won_offer
// (specification_offer_effects_registry).
func (g *Game) firstTermStarts(s *segment, a *account) {
	a.waiting = false
	s.Won++
	s.wonOffer++
	s.figures()
}

// rBarAndP are what the account's renewal reads now: R̄ from its R_term and
// the segment's R, and p from R̄.
func (s *segment) rBarAndP(a *account) (rBar, p float64) {
	r := s.Remembered
	rBar = customers.RBar(a.term.Mean(r), r)
	return rBar, s.contract.renewal.P(rBar)
}

// renewalUpcoming gives an active account's renewal_upcoming notice when it
// is due and not yet given this term, with the outlook it keeps for the
// term.
func (g *Game) renewalUpcoming(s *segment, a *account, t int64) {
	if a.status != accountActive || a.outlook != outlookNone || s.contract.noticeTick(a) > t {
		return
	}
	_, p := s.rBarAndP(a)
	a.outlook = outlookOnTrack
	if customers.Outlook(p) == customers.OutlookAtRisk {
		a.outlook = outlookAtRisk
	}
	g.renewalNotice(s.ID, a.spec, g.clock.instant(a.renewal), outlookNames[a.outlook])
}

// renew decides an account's renewal at tick t: the next value of its
// stream against p. Renewed, its term restarts at the renewal; lost, it
// stays in the list with its tick and cause, and the segment's figures
// drop it.
func (g *Game) renew(s *segment, a *account, t int64) {
	rBar, p := s.rBarAndP(a)
	u := a.stream.Float64()
	a.renewals++
	g.reads.renewals = append(g.reads.renewals, RenewalDraw{Segment: s.ID, Account: a.spec.ID, Tick: t, Drawn: u, Probability: p, Renewed: u < p})
	if u < p {
		a.termStart, a.term, a.invoices, a.outlook = a.renewal, customers.Term{}, 0, outlookNone
		a.renewal = g.renewalTick(a)
		g.accountRenewed(s.ID, a.spec, g.clock.instant(a.renewal))
		g.renewalDecided(g.segmentIndex(s), g.accountIndexIn(s, a), true)
		return
	}
	a.status, a.lostTick, a.outlook = accountLost, t, outlookNone
	a.cause = causeOther
	if customers.LostCause(s.contract.renewal, rBar) == customers.CauseUnhappy {
		a.cause = causeUnhappy
		s.LostUnhappy++
	} else {
		s.LostOther++
	}
	s.figures()
	g.accountLost(s.ID, a.spec, causeNames[a.cause])
	g.renewalDecided(g.segmentIndex(s), g.accountIndexIn(s, a), false)
}

// AccountStatus is a contract account as the player view shows it (MS v0.3
// §11.1 item 2): its fixed fields, its current term, and its status. An
// active account has its renewal and its outlook (empty before its
// renewal_upcoming of the current term); a lost one the instant it was
// lost and its cause.
type AccountStatus struct {
	ID               string
	Label            string
	Users            int64
	ContractValue    money.Amount
	TermMonths       int64
	TermStart        time.Time
	Invoicing        string
	PaymentTermsDays int64
	Lost             bool
	Renewal          time.Time // an active account's
	Outlook          string    // an active account's: customers.OutlookOnTrack, customers.OutlookAtRisk or empty
	LostAt           time.Time // a lost account's
	Cause            string    // a lost account's: customers.CauseUnhappy or customers.CauseOther
}

// accountStatuses are contract segment s's accounts, in list order: an
// account an offer added from its acceptance, one whose term has not
// started listed active with its future term.
func (g *Game) accountStatuses(s *segment) []AccountStatus {
	out := make([]AccountStatus, 0, len(s.contract.accounts))
	for k := range s.contract.accounts {
		a := &s.contract.accounts[k]
		st := AccountStatus{
			ID: a.spec.ID, Label: a.spec.Label, Users: a.spec.Users, ContractValue: a.spec.ContractValue,
			TermMonths: a.spec.TermMonths, TermStart: g.clock.instant(a.termStart), Invoicing: a.spec.Invoicing,
			PaymentTermsDays: a.spec.PaymentTermsDays,
		}
		if a.status == accountLost {
			st.Lost, st.LostAt, st.Cause = true, g.clock.instant(a.lostTick), causeNames[a.cause]
		} else {
			st.Renewal, st.Outlook = g.clock.instant(a.renewal), outlookNames[a.outlook]
		}
		out = append(out, st)
	}
	return out
}

// The outcomes of a contract account in the result (MS v0.3 §11.1 item 8).
const (
	AccountRenewed = "renewed" // renewed in the game and not lost since
	AccountLost    = "lost"
	AccountPending = "pending" // its renewal_upcoming given, its renewal not decided
	AccountInTerm  = "in_term" // no renewal_upcoming yet
)

// AccountOutcome is a contract account's outcome so far.
type AccountOutcome struct {
	Segment string
	ID      string
	Label   string
	Outcome string // AccountRenewed, AccountLost, AccountPending or AccountInTerm
	Cause   string // a lost account's: customers.CauseUnhappy or customers.CauseOther
}

// AccountOutcomes lists every contract account's outcome, segments in
// scenario order, accounts in list order: lost; renewed when it renewed in
// the game; pending when its renewal_upcoming was given and its renewal not
// decided; in_term otherwise. At the end, a pending account's renewal is
// at or after the end.
func (g *Game) AccountOutcomes() []AccountOutcome {
	var out []AccountOutcome
	for i := range g.segments {
		s := &g.segments[i]
		if s.contract == nil {
			continue
		}
		for k := range s.contract.accounts {
			a := &s.contract.accounts[k]
			o := AccountOutcome{Segment: s.ID, ID: a.spec.ID, Label: a.spec.Label}
			switch {
			case a.status == accountLost:
				o.Outcome, o.Cause = AccountLost, causeNames[a.cause]
			case a.renewals > 0:
				o.Outcome = AccountRenewed
			case a.outlook != outlookNone:
				o.Outcome = AccountPending
			default:
				o.Outcome = AccountInTerm
			}
			out = append(out, o)
		}
	}
	return out
}
