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

	clk "github.com/kluthen/arch_gm/internal/sim/clock"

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
func (m *market) buildContract(seg *segment, id string, kind registry.AccountKind, p registry.Block, renewal customers.Renewal) {
	c := &contract{renewal: renewal}
	for i, a := range kind.Accounts(p) {
		ac := account{
			originEvent: -1, originIndex: int64(i), spec: a, lostTick: -1,
			stream: rng.New(uint64(m.sc.Seed), streamKey(id, a.ID)),
		}
		if !seg.active {
			ac.brought, ac.waiting = true, true
			c.accounts = append(c.accounts, ac)
			continue
		}
		ac.termStart = m.clock.TicksTo(a.Started)
		ac.renewal = m.renewalTick(&ac)
		// The current term's invoices issued at or before the start count
		// as issued (specification_contract_invoices_state).
		ac.invoices = m.issuedBy(&ac, 0)
		c.accounts = append(c.accounts, ac)
	}
	seg.contract = c
}

// nextMidnight is the tick of the first 00:00 UTC strictly after tick t.
func (m *market) nextMidnight(t int64) int64 {
	y, mo, d := m.clock.Instant(t).Date()
	return m.clock.TicksTo(time.Date(y, mo, d+1, 0, 0, 0, 0, time.UTC))
}

// startFirstTerm sets a brought account's first term to start at tick at:
// listed active, waiting until then.
func (m *market) startFirstTerm(a *account, at int64) {
	a.spec.Started = m.clock.Instant(at)
	a.termStart, a.waiting = at, true
	a.renewal = m.renewalTick(a)
}

// renewalTick is the tick of an account's current term's renewal.
func (m *market) renewalTick(a *account) int64 {
	return m.clock.TicksTo(customers.RenewalInstant(m.clock.Instant(a.termStart), a.spec.TermMonths))
}

// term is an account's current term, which its invoices derive from.
func (m *market) term(a *account) ledger.Term {
	return ledger.Term{
		Start: m.clock.Instant(a.termStart), Months: a.spec.TermMonths, Invoicing: a.spec.Invoicing,
		Value: a.spec.ContractValue, PaymentDays: a.spec.PaymentTermsDays,
	}
}

// issuedBy is how many of an account's current term's invoices have their
// issue at or before tick limit.
func (m *market) issuedBy(a *account, limit int64) int64 {
	term := m.term(a)
	var k int64
	for n := term.Invoices(); k < n && m.clock.TicksTo(term.Issued(k)) <= limit; k++ {
	}
	return k
}

// invoice is invoice k of an account's current term, the account at index
// account of the segment at index segment.
func (m *market) invoice(segment, account int, a *account, k int64) ledger.Invoice {
	term := m.term(a)
	return ledger.Invoice{
		Segment: segment, Account: account, Amount: term.Amount(k),
		Issued: m.clock.TicksTo(term.Issued(k)), Due: m.clock.TicksTo(term.Due(k)),
	}
}

// buildInvoices puts in the open list the receivables at the start: the
// file accounts' invoices issued at or before the start whose paying batch
// falls strictly after it (MS v0.3 §9.3). The others were settled before
// the game.
func (m *market) buildInvoices() {
	for i := range m.segments {
		c := m.segments[i].contract
		if c == nil {
			continue
		}
		for k := range c.accounts {
			a := &c.accounts[k]
			for n := range a.invoices {
				if inv := m.invoice(i, k, a, n); m.books.Ledger().PayingBatch(inv.Due) > 0 {
					m.books.Invoices().Add(inv)
				}
			}
		}
	}
}

// issueInvoices issues, at tick t, the invoices of an account's current
// term whose issue instant has come, in the open list.
func (m *market) issueInvoices(segment, account int, a *account, t int64) {
	for n := m.term(a).Invoices(); a.invoices < n; a.invoices++ {
		inv := m.invoice(segment, account, a, a.invoices)
		if inv.Issued > t {
			return
		}
		m.books.Invoices().Add(inv)
	}
}

// paid is an open invoice as the batch paying it books it.
func (m *market) paid(inv ledger.Invoice) ledger.InvoicePaid {
	a := &m.segments[inv.Segment].contract.accounts[inv.Account]
	return ledger.InvoicePaid{Account: a.spec.ID, Label: a.spec.Label, Amount: inv.Amount, Issued: m.clock.Instant(inv.Issued)}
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
func (g *Game) Receivables() []Receivable { return g.market.receivables() }

func (m *market) receivables() []Receivable {
	var out []Receivable
	for _, inv := range m.books.Invoices().List() {
		a := &m.segments[inv.Segment].contract.accounts[inv.Account]
		out = append(out, Receivable{
			Segment: m.segments[inv.Segment].ID, Account: a.spec.ID, Label: a.spec.Label,
			Amount: inv.Amount, Issued: m.clock.Instant(inv.Issued), Due: m.clock.Instant(inv.Due),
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
		list := g.books.Invoices().List()
		e.Int(int64(len(list)))
		for _, inv := range list {
			e.Int(int64(inv.Segment))
			e.Int(int64(inv.Account))
			e.Int(int64(inv.Amount))
			e.Int(inv.Issued)
			e.Int(inv.Due)
		}
	},
	decode: func(g *Game, d *decoder) {
		list := make([]ledger.Invoice, d.Count(40))
		for i := range list {
			inv := ledger.Invoice{Segment: int(d.Int()), Account: int(d.Int()), Amount: money.Amount(d.Int()), Issued: d.Int(), Due: d.Int()}
			if d.Err() != nil {
				return
			}
			if err := g.market.checkInvoice(inv, g.tick); err != nil {
				d.Fail("open invoice %d: %v", i, err)
				return
			}
			list[i] = inv
		}
		if !ledger.Sorted(list) {
			d.Fail("the open invoices are not in issue order, then segment, then account")
			return
		}
		g.books.Invoices().Set(list)
	},
}

// checkInvoice refuses an open invoice out of range: no such account, an
// amount below 0, a due instant other than its issue plus the account's
// payment terms, an issue the game has not reached, or a paying batch
// already past, in a state at tick tick.
func (m *market) checkInvoice(inv ledger.Invoice, tick int64) error {
	if inv.Segment < 0 || inv.Segment >= len(m.segments) || m.segments[inv.Segment].contract == nil {
		return fmt.Errorf("segment %d is no contract segment", inv.Segment)
	}
	c := m.segments[inv.Segment].contract
	if inv.Account < 0 || inv.Account >= len(c.accounts) {
		return fmt.Errorf("segment %s has no account %d", m.segments[inv.Segment].ID, inv.Account)
	}
	a := &c.accounts[inv.Account]
	switch {
	case inv.Amount < 0:
		return fmt.Errorf("account %s: an amount of %d", a.spec.ID, inv.Amount)
	case inv.Due != inv.Issued+a.spec.PaymentTermsDays*secondsPerDay:
		return fmt.Errorf("account %s: issued at %d and due at %d, at net %d", a.spec.ID, inv.Issued, inv.Due, a.spec.PaymentTermsDays)
	case inv.Issued > max(0, tick-1):
		return fmt.Errorf("account %s: issued at tick %d, not yet reached", a.spec.ID, inv.Issued)
	}
	if b := m.books.Ledger().PayingBatch(inv.Due); b <= 0 || b < tick {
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
	encode: func(g *Game, e *encoder) { g.market.encodeAccounts(e) },
	decode: func(g *Game, d *decoder) { g.market.decodeAccounts(d, g.tick) },
}

func (m *market) encodeAccounts(e *encoder) {
	for i := range m.segments {
		c := m.segments[i].contract
		if c == nil {
			continue
		}
		e.Int(int64(len(c.accounts)))
		for k := range c.accounts {
			a := &c.accounts[k]
			e.Int(a.originEvent)
			e.Int(a.originIndex)
			e.Byte(uint8(a.status))
			e.Int(a.termStart)
			e.Int(a.renewals)
			e.Float(a.term.Sum)
			e.Int(a.term.Count)
			e.Int(a.invoices)
			e.Byte(uint8(a.outlook))
			e.Int(a.lostTick)
			e.Byte(uint8(a.cause))
		}
	}
}

func (m *market) decodeAccounts(d *decoder, tick int64) {
	for i := range m.segments {
		s := &m.segments[i]
		if s.contract == nil {
			continue
		}
		if err := m.decodeSegmentAccounts(s, d, tick); err != nil {
			d.Fail("segment %s: %v", s.ID, err)
			return
		}
	}
	m.planContract()
}

// termAfter reports whether an account's term's start is the one its
// renewals decided give: its file term's start, renewed once per renewal
// decided, the last one excepted for a lost account, each at or before the
// tick the game is at.
func (m *market) termAfter(a *account, tick int64) bool {
	renewed := a.renewals
	if a.status == accountLost {
		renewed--
	}
	if renewed < 0 {
		return false
	}
	t := m.clock.TicksTo(a.spec.Started)
	for range renewed {
		if t = m.clock.TicksTo(customers.RenewalInstant(m.clock.Instant(t), a.spec.TermMonths)); t >= tick {
			return false
		}
	}
	return t == a.termStart
}

// decodeSegmentAccounts reads one contract segment's accounts over those New
// built from the file, then the accounts offers added, each one's fields
// read from the add_account effect its origin names, refusing a value out
// of range. An account an offer brought is checked in the consistency
// pass, once the offers are read (spec D244).
func (m *market) decodeSegmentAccounts(s *segment, d *decoder, tick int64) error {
	c := s.contract
	file := len(c.accounts)
	n := d.Count(67)
	if d.Err() != nil {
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
		ev, idx := d.Int(), d.Int()
		a.status = accountStatus(d.Enum(uint8(accountLost)+1, "account status"))
		a.termStart = d.Int()
		a.renewals = d.Int()
		a.term = customers.Term{Sum: d.Float(), Count: d.Int()}
		a.invoices = d.Int()
		a.outlook = outlook(d.Enum(uint8(outlookAtRisk)+1, "outlook"))
		a.lostTick = d.Int()
		a.cause = lossCause(d.Enum(uint8(causeOther)+1, "cause"))
		if d.Err() != nil {
			return nil
		}
		if k >= file {
			spec, ok := m.addedAccount(s, ev, idx)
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
		if err := m.checkAccount(s, a, m.issueLimit(a, tick), tick); err != nil {
			return err
		}
	}
	if brought {
		return nil
	}
	return m.checkFigures(s)
}

// checkAccount checks an account's changing fields against its term's
// start and the tick the game is at, its invoices issued to tick limit,
// then rebuilds its renewal tick and its stream.
func (m *market) checkAccount(s *segment, a *account, limit, tick int64) error {
	c := s.contract
	switch {
	case !m.termAfter(a, tick):
		return fmt.Errorf("account %s: %d renewals decided, and a term started at tick %d", a.spec.ID, a.renewals, a.termStart)
	case a.term.Count < 0 || a.term.Count > tick/60 || !(a.term.Sum >= 0 && a.term.Sum <= float64(a.term.Count)) || math.IsNaN(a.term.Sum):
		return fmt.Errorf("account %s: R_term's sum %v over %d minutes", a.spec.ID, a.term.Sum, a.term.Count)
	case a.invoices != m.issuedBy(a, limit):
		return fmt.Errorf("account %s: %d invoices issued", a.spec.ID, a.invoices)
	case a.status == accountActive && (a.lostTick != -1 || a.cause != causeNone):
		return fmt.Errorf("account %s: active, lost at tick %d for cause %d", a.spec.ID, a.lostTick, a.cause)
	case a.status == accountLost && (a.lostTick < 0 || a.lostTick >= tick || a.cause == causeNone || a.outlook != outlookNone):
		return fmt.Errorf("account %s: lost at tick %d for cause %d with outlook %d", a.spec.ID, a.lostTick, a.cause, a.outlook)
	}
	a.renewal = m.renewalTick(a)
	notice := c.noticeTick(a)
	switch {
	case a.status == accountActive && a.renewal < tick:
		return fmt.Errorf("account %s: active, its renewal at tick %d already past", a.spec.ID, a.renewal)
	case a.status == accountActive && a.outlook == outlookNone && notice < min(tick, m.clock.EndTick()):
		return fmt.Errorf("account %s: no outlook, and its notice was due at tick %d", a.spec.ID, notice)
	case a.status == accountActive && a.outlook != outlookNone && notice >= tick:
		return fmt.Errorf("account %s: an outlook before its notice, due at tick %d", a.spec.ID, notice)
	case a.status == accountLost && a.lostTick != a.renewal:
		return fmt.Errorf("account %s: lost at tick %d, and its renewal was at %d", a.spec.ID, a.lostTick, a.renewal)
	}
	a.stream = rng.New(uint64(m.sc.Seed), streamKey(s.ID, a.spec.ID))
	for range a.renewals {
		a.stream.Float64()
	}
	return nil
}

// checkFigures recomputes a contract segment's figures from its accounts
// and refuses customers the accounts do not give.
func (m *market) checkFigures(s *segment) error {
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
func (m *market) checkBrought(s *segment, a *account, first, tick int64) error {
	pristine := a.status == accountActive && a.renewals == 0 && a.term == (customers.Term{}) && a.invoices == 0 &&
		a.outlook == outlookNone && a.lostTick == -1 && a.cause == causeNone
	switch {
	case first < 0:
		if !pristine || a.termStart != 0 {
			return fmt.Errorf("account %s: not as built, and its segment is not active", a.spec.ID)
		}
		return nil
	case first >= tick:
		if !pristine || a.termStart != first {
			return fmt.Errorf("account %s: not waiting for its first term at tick %d", a.spec.ID, first)
		}
		m.startFirstTerm(a, first)
		a.stream = rng.New(uint64(m.sc.Seed), streamKey(s.ID, a.spec.ID))
		return nil
	}
	a.spec.Started = m.clock.Instant(first)
	a.waiting = false
	return m.checkAccount(s, a, m.issueLimit(a, tick), tick)
}

// addedAccount is the account the add_account effect idx of event ev adds
// to segment s, or false when that effect is none.
func (m *market) addedAccount(s *segment, ev, idx int64) (registry.Account, bool) {
	if ev < 0 || ev >= int64(len(m.events)) || m.events[ev].offer == nil {
		return registry.Account{}, false
	}
	effects := m.events[ev].offer.Effects
	if idx < 0 || idx >= int64(len(effects)) || effects[idx].Kind != effectAddAccount {
		return registry.Account{}, false
	}
	e, err := m.set.Effects.Lookup(effects[idx].Kind)
	if err != nil {
		return registry.Account{}, false
	}
	var found registry.Account
	ok := false
	// A peek reads the effect's account and acts on no game.
	e.Impl.Apply(&effectGame{peek: func(segment string, a registry.Account) {
		found, ok = a, segment == s.ID
	}}, effects[idx].Params)
	return found, ok
}

// issueLimit is the last tick an account's invoices have been issued to:
// the tick before the game's, or the tick it was lost at for a lost
// account.
func (m *market) issueLimit(a *account, tick int64) int64 {
	if a.status == accountLost {
		return a.lostTick
	}
	return max(0, tick-1)
}

// noticeTick is the tick of the renewal_upcoming notice of an account's
// current term: notice_ahead before its renewal, or the term's start or
// the game's when that is later.
func (c *contract) noticeTick(a *account) int64 {
	return max(0, a.termStart, a.renewal-clk.Seconds(c.renewal.NoticeAhead()))
}

// planContract sets the tick the contract step is next due at: the
// earliest renewal_upcoming notice not yet given, renewal or invoice to
// issue of an active account of an active contract segment, within the
// game; −1 for none.
// It is derived from the state, never encoded.
func (m *market) planContract() {
	m.nextContract = -1
	next := func(t int64) {
		if t < m.clock.EndTick() && (m.nextContract < 0 || t < m.nextContract) {
			m.nextContract = t
		}
	}
	for i := range m.segments {
		s := &m.segments[i]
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
			if a.invoices < m.term(a).Invoices() {
				next(m.invoice(i, k, a, a.invoices).Issued)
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
func (m *market) contractStep(t int64) {
	for i := range m.segments {
		s := &m.segments[i]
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
				m.firstTermStarts(s, a)
			}
			m.renewalUpcoming(s, a, t)
			if a.renewal == t {
				m.renew(s, a, t)
				// A term shorter than notice_ahead has its notice at its
				// start.
				m.renewalUpcoming(s, a, t)
			}
			if a.status == accountActive {
				m.issueInvoices(i, k, a, t)
			}
		}
	}
	m.planContract()
}

// firstTermStarts starts a brought account's first term: it counts from
// now, once in the segment's won and won_offer
// (specification_offer_effects_registry).
func (m *market) firstTermStarts(s *segment, a *account) {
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
func (m *market) renewalUpcoming(s *segment, a *account, t int64) {
	if a.status != accountActive || a.outlook != outlookNone || s.contract.noticeTick(a) > t {
		return
	}
	_, p := s.rBarAndP(a)
	a.outlook = outlookOnTrack
	if customers.Outlook(p) == customers.OutlookAtRisk {
		a.outlook = outlookAtRisk
	}
	m.renewalNotice(t, s.ID, a.spec, m.clock.Instant(a.renewal), outlookNames[a.outlook])
}

// renew decides an account's renewal at tick t: the next value of its
// stream against p. Renewed, its term restarts at the renewal; lost, it
// stays in the list with its tick and cause, and the segment's figures
// drop it.
func (m *market) renew(s *segment, a *account, t int64) {
	rBar, p := s.rBarAndP(a)
	u := a.stream.Float64()
	a.renewals++
	m.reads.renewals = append(m.reads.renewals, RenewalDraw{Segment: s.ID, Account: a.spec.ID, Tick: t, Drawn: u, Probability: p, Renewed: u < p})
	if u < p {
		a.termStart, a.term, a.invoices, a.outlook = a.renewal, customers.Term{}, 0, outlookNone
		a.renewal = m.renewalTick(a)
		m.accountRenewed(t, s.ID, a.spec, m.clock.Instant(a.renewal))
		m.renewalDecided(m.segmentIndex(s), m.accountIndexIn(s, a), true)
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
	m.accountLost(t, s.ID, a.spec, causeNames[a.cause])
	m.renewalDecided(m.segmentIndex(s), m.accountIndexIn(s, a), false)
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
func (m *market) accountStatuses(s *segment) []AccountStatus {
	out := make([]AccountStatus, 0, len(s.contract.accounts))
	for k := range s.contract.accounts {
		a := &s.contract.accounts[k]
		st := AccountStatus{
			ID: a.spec.ID, Label: a.spec.Label, Users: a.spec.Users, ContractValue: a.spec.ContractValue,
			TermMonths: a.spec.TermMonths, TermStart: m.clock.Instant(a.termStart), Invoicing: a.spec.Invoicing,
			PaymentTermsDays: a.spec.PaymentTermsDays,
		}
		if a.status == accountLost {
			st.Lost, st.LostAt, st.Cause = true, m.clock.Instant(a.lostTick), causeNames[a.cause]
		} else {
			st.Renewal, st.Outlook = m.clock.Instant(a.renewal), outlookNames[a.outlook]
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
func (g *Game) AccountOutcomes() []AccountOutcome { return g.market.accountOutcomes() }

func (m *market) accountOutcomes() []AccountOutcome {
	var out []AccountOutcome
	for i := range m.segments {
		s := &m.segments[i]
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
