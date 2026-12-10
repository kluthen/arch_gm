package sim

// @spec-link [[specification_contract_account_state]]
// @spec-link [[req_contract_segments]]
// @spec-link [[rule_renewal_by_draw]]

import (
	"fmt"
	"math"

	"github.com/kluthen/arch_gm/internal/customers"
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
// with its stream, in its current term at the start.
func (g *Game) buildContract(seg *segment, id string, kind registry.AccountKind, p registry.Block, renewal customers.Renewal) {
	c := &contract{renewal: renewal}
	for i, a := range kind.Accounts(p) {
		ac := account{
			originEvent: -1, originIndex: int64(i), spec: a,
			termStart: g.clock.ticksTo(a.Started), lostTick: -1,
			stream: rng.New(uint64(g.sc.Seed), streamKey(id, a.ID)),
		}
		ac.renewal = g.renewalTick(&ac)
		c.accounts = append(c.accounts, ac)
	}
	seg.contract = c
}

// renewalTick is the tick of an account's current term's renewal.
func (g *Game) renewalTick(a *account) int64 {
	return g.clock.ticksTo(customers.RenewalInstant(g.clock.instant(a.termStart), a.spec.TermMonths))
}

// figures recomputes the segment's figures from its active accounts: its
// customers, its users and its MRR. A segment not active has none.
func (s *segment) figures() {
	c := s.contract
	var n, users int64
	var values []money.Amount
	if s.active {
		for i := range c.accounts {
			a := &c.accounts[i]
			if a.status == accountActive {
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
		if a := &s.contract.accounts[i]; a.status == accountActive {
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
// built from the file, refusing a value out of range.
func (g *Game) decodeAccounts(s *segment, d *decoder) error {
	c := s.contract
	if n := d.count(67); d.err == nil && n != len(c.accounts) {
		// Only offers add accounts (chunk 12b); until then the list is the
		// file's.
		return fmt.Errorf("%d accounts, not the file's %d", n, len(c.accounts))
	}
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
		switch {
		case ev != a.originEvent || idx != a.originIndex:
			return fmt.Errorf("account %d: origin (%d, %d), not the file's (-1, %d)", k, ev, idx, k)
		case !g.termAfter(a):
			return fmt.Errorf("account %s: %d renewals decided, and a term started at tick %d", a.spec.ID, a.renewals, a.termStart)
		case a.term.Count < 0 || a.term.Count > g.tick/60 || !(a.term.Sum >= 0 && a.term.Sum <= float64(a.term.Count)) || math.IsNaN(a.term.Sum):
			return fmt.Errorf("account %s: R_term's sum %v over %d minutes", a.spec.ID, a.term.Sum, a.term.Count)
		case a.invoices < 0:
			return fmt.Errorf("account %s: %d invoices issued", a.spec.ID, a.invoices)
		case a.status == accountActive && (a.lostTick != -1 || a.cause != causeNone):
			return fmt.Errorf("account %s: active, lost at tick %d for cause %d", a.spec.ID, a.lostTick, a.cause)
		case a.status == accountLost && (a.lostTick < 0 || a.lostTick >= g.tick || a.cause == causeNone || a.outlook != outlookNone):
			return fmt.Errorf("account %s: lost at tick %d for cause %d with outlook %d", a.spec.ID, a.lostTick, a.cause, a.outlook)
		}
		a.renewal = g.renewalTick(a)
		if a.status == accountActive && a.renewal < g.tick {
			return fmt.Errorf("account %s: active, its renewal at tick %d already past", a.spec.ID, a.renewal)
		}
		a.stream = rng.New(uint64(g.sc.Seed), streamKey(s.ID, a.spec.ID))
		for range a.renewals {
			a.stream.Float64()
		}
	}
	n := s.Customers
	s.figures()
	if s.Customers != n {
		return fmt.Errorf("%d customers, and %d active accounts", n, s.Customers)
	}
	return nil
}
