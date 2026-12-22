package market

// @spec-link [[specification_sim_market_front]]
// @spec-link [[req_contract_segments]]

import (
	"fmt"
	"time"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/notice"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/rng"
)

// figures hands contract segment i the customers, users and MRR of its
// accounts: the active ones, those whose first term has started. A segment
// not active has none. It returns the customers and the MRR.
// @spec-link [[specification_contract_account_state]]
func (acs *accounts) figures(i int) (int64, money.Amount) {
	c := acs.contracts[i]
	var n, users int64
	var values []money.Amount
	if acs.segs.seg(i).Active() {
		for k := range c.accounts {
			a := &c.accounts[k]
			if a.status == accountActive && !a.waiting {
				n++
				users += a.spec.Users
				values = append(values, a.spec.ContractValue)
			}
		}
	}
	mrr := customers.ContractMRR(values)
	acs.segs.setFigures(i, n, users, mrr)
	return n, mrr
}

// start are the customers and the MRR of contract segment i at the start,
// which the result reports.
func (acs *accounts) start(i int) (int64, money.Amount) {
	c := acs.contracts[i]
	return c.startCustomers, c.startMRR
}

// contractDueAt reports whether the contract step is due at tick t.
func (acs *accounts) contractDueAt(t int64) bool { return acs.nextContract == t }

// isContract reports a contract segment i.
func (acs *accounts) isContract(i int) bool { return acs.contracts[i] != nil }

// accumulateTerms adds the minute's R, the segment's remembered
// satisfaction, to every active account's R_term of segment i when it had
// traffic in the minute: the satisfaction stage's last step, after the
// satisfaction model has run.
// @spec-link [[specification_contract_account_state]]
func (acs *accounts) accumulateTerms(i int, in customers.MinuteInputs) {
	c := acs.contracts[i]
	if c == nil {
		return
	}
	r := acs.segs.seg(i).Remembered
	for k := range c.accounts {
		if a := &c.accounts[k]; a.status == accountActive && !a.waiting {
			a.term.Add(in, r)
		}
	}
}

// noticeTick is the tick of the renewal_upcoming notice of an account's
// current term: notice_ahead before its renewal, or the term's start or
// the game's when that is later.
func (c *contract) noticeTick(a *account) int64 {
	return max(0, a.termStart, a.renewal-clk.Seconds(c.renewal.NoticeAhead()))
}

// accountIndex is a contract account's segment and its index in the
// segment's accounts.
func (acs *accounts) accountIndex(segment, account string) (seg, acc int, ok bool) {
	i, found := acs.segs.indexOf(segment)
	if !found || acs.contracts[i] == nil {
		return 0, 0, false
	}
	for k := range acs.contracts[i].accounts {
		if acs.contracts[i].accounts[k].spec.ID == account {
			return i, k, true
		}
	}
	return 0, 0, false
}

// accountLabel is the label of account k of contract segment i.
func (acs *accounts) accountLabel(i, k int) string { return acs.contracts[i].accounts[k].spec.Label }

// renewalDecided records a renewal decided at this tick for the game
// checks.
func (acs *accounts) renewalDecided(seg, acc int, renewed bool) {
	acs.renewals = append(acs.renewals, decidedRenewal{seg, acc, registry.ObjectiveRenewal{
		Segment: acs.segs.seg(seg).ID, Account: acs.contracts[seg].accounts[acc].spec.ID, Renewed: renewed,
	}})
}

// decidedAt reports whether the renewal of account acc of segment seg was
// decided at this tick.
func (acs *accounts) decidedAt(seg, acc int) bool {
	for _, r := range acs.renewals {
		if r.seg == seg && r.acc == acc {
			return true
		}
	}
	return false
}

// appendDecided appends to dst the renewals decided at this tick, in the
// order decided.
func (acs *accounts) appendDecided(dst []registry.ObjectiveRenewal) []registry.ObjectiveRenewal {
	for _, r := range acs.renewals {
		dst = append(dst, r.ObjectiveRenewal)
	}
	return dst
}

// ActivateSegment starts, for contract segment i activated at tick, every
// account's first term at the next 00:00 UTC: the accounts' part of an
// activation.
// @spec-link [[specification_segment_activation]]
func (acs *accounts) activateSegment(i int, tick int64) {
	first := acs.nextMidnight(tick)
	for n := range acs.contracts[i].accounts {
		acs.startFirstTerm(&acs.contracts[i].accounts[n], first)
	}
	acs.planContract()
}

// addAccount appends an account to contract segment i, its origin the
// offer's event and the effect's index, its first term starting at the
// next 00:00 UTC after tick tick; until then it counts in nothing
// (specification_offer_effects_registry).
// @spec-link [[specification_segment_activation]]
func (acs *accounts) addAccount(i int, a registry.Account, event, effect, tick int64) {
	s := acs.segs.seg(i)
	c := acs.contracts[i]
	if c == nil || !s.Active() {
		panic(fmt.Sprintf("sim: add_account %s on segment %s, not an active contract segment", a.ID, s.ID))
	}
	ac := account{
		OriginEvent: event, originIndex: effect, spec: a, lostTick: -1, brought: true,
		stream: rng.New(uint64(acs.sc.Seed), streamKey(s.ID, a.ID)),
	}
	acs.startFirstTerm(&ac, acs.nextMidnight(tick))
	c.accounts = append(c.accounts, ac)
	acs.planContract()
}

// planContract sets the tick the contract step is next due at: the
// earliest renewal_upcoming notice not yet given, renewal or invoice to
// issue of an active account of an active contract segment, within the
// game; −1 for none.
// It is derived from the state, never encoded.
// @spec-link [[specification_contract_renewal_step]]
func (acs *accounts) planContract() {
	acs.nextContract = -1
	next := func(t int64) {
		if t < acs.clock.EndTick() && (acs.nextContract < 0 || t < acs.nextContract) {
			acs.nextContract = t
		}
	}
	for i, c := range acs.contracts {
		if c == nil || !acs.segs.seg(i).Active() {
			continue
		}
		for k := range c.accounts {
			a := &c.accounts[k]
			if a.status != accountActive {
				continue
			}
			if a.waiting {
				next(a.termStart)
				continue
			}
			if a.outlook == outlookNone {
				next(c.noticeTick(a))
			}
			next(a.renewal)
			if a.invoices < acs.term(a).Invoices() {
				next(acs.invoice(i, k, a, a.invoices).Issued)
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
// @spec-link [[specification_contract_renewal_step]]
func (acs *accounts) contractStep(t int64) {
	for i, c := range acs.contracts {
		if c == nil || !acs.segs.seg(i).Active() {
			continue
		}
		for k := range c.accounts {
			a := &c.accounts[k]
			if a.status != accountActive {
				continue
			}
			if a.waiting {
				if a.termStart != t {
					continue
				}
				acs.firstTermStarts(i, a)
			}
			acs.renewalUpcoming(i, a, t)
			if a.renewal == t {
				acs.renew(i, k, a, t)
				// A term shorter than notice_ahead has its notice at its
				// start.
				acs.renewalUpcoming(i, a, t)
			}
			if a.status == accountActive {
				acs.issueInvoices(i, k, a, t)
			}
		}
	}
	acs.planContract()
}

// firstTermStarts starts a brought account's first term: it counts from
// now, once in the segment's won and won_offer
// (specification_offer_effects_registry).
// @spec-link [[specification_segment_activation]]
func (acs *accounts) firstTermStarts(i int, a *account) {
	a.waiting = false
	acs.segs.seg(i).Won++
	acs.segs.addWonOffer(i, 1)
	acs.figures(i)
}

// rBarAndP are what the account's renewal reads now: R̄ from its R_term and
// the segment's R, and p from R̄.
// @spec-link [[rule_renewal_by_draw]]
func (acs *accounts) rBarAndP(i int, a *account) (rBar, p float64) {
	r := acs.segs.seg(i).Remembered
	rBar = customers.RBar(a.term.Mean(r), r)
	return rBar, acs.contracts[i].renewal.P(rBar)
}

// renewalUpcoming gives an active account's renewal_upcoming notice when it
// is due and not yet given this term, with the outlook it keeps for the
// term.
func (acs *accounts) renewalUpcoming(i int, a *account, t int64) {
	if a.status != accountActive || a.outlook != outlookNone || acs.contracts[i].noticeTick(a) > t {
		return
	}
	_, p := acs.rBarAndP(i, a)
	a.outlook = outlookOnTrack
	if customers.Outlook(p) == customers.OutlookAtRisk {
		a.outlook = outlookAtRisk
	}
	acs.renewalNotice(t, acs.segs.seg(i).ID, a.spec, acs.clock.Instant(a.renewal), outlookNames[a.outlook])
}

// renew decides account k of segment i's renewal at tick t: the next value
// of its stream against p. Renewed, its term restarts at the renewal; lost,
// it stays in the list with its tick and cause, and the segment's figures
// drop it.
// @spec-link [[specification_contract_renewal_step]]
// @spec-link [[rule_renewal_by_draw]]
func (acs *accounts) renew(i, k int, a *account, t int64) {
	s := acs.segs.seg(i)
	rBar, p := acs.rBarAndP(i, a)
	u := a.stream.Float64()
	a.renewals++
	acs.reads.AddRenewal(RenewalDraw{Segment: s.ID, Account: a.spec.ID, Tick: t, Drawn: u, Probability: p, Renewed: u < p})
	if u < p {
		a.termStart, a.term, a.invoices, a.outlook = a.renewal, customers.Term{}, 0, outlookNone
		a.renewal = acs.renewalTick(a)
		acs.accountRenewed(t, s.ID, a.spec, acs.clock.Instant(a.renewal))
		acs.renewalDecided(i, k, true)
		return
	}
	a.status, a.lostTick, a.outlook = accountLost, t, outlookNone
	a.cause = causeOther
	if customers.LostCause(acs.contracts[i].renewal, rBar) == customers.CauseUnhappy {
		a.cause = causeUnhappy
		s.LostUnhappy++
	} else {
		s.LostOther++
	}
	acs.figures(i)
	acs.accountLost(t, s.ID, a.spec, causeNames[a.cause])
	acs.renewalDecided(i, k, false)
}

// renewalNotice emits renewal_upcoming: the account manager's outlook for
// an account's renewal, a warning when at risk.
func (acs *accounts) renewalNotice(t int64, segment string, a registry.Account, renewal time.Time, outlook string) {
	sev, read := notice.Info, "on track"
	if outlook == customers.OutlookAtRisk {
		sev, read = notice.Warning, "at risk"
	}
	acs.out.Notify(t, NoticeRenewalUpcoming, sev,
		fmt.Sprintf("%s's contract comes up for renewal on %s; the account manager says it is %s.", a.Label, registry.InstantText(renewal), read),
		Field{Name: "segment", Value: segment}, Field{Name: "account", Value: a.ID}, Field{Name: "renewal", Value: registry.InstantText(renewal)}, Field{Name: "outlook", Value: outlook})
}

// accountRenewed emits account_renewed: the account's new term has started.
func (acs *accounts) accountRenewed(t int64, segment string, a registry.Account, next time.Time) {
	acs.out.Notify(t, NoticeAccountRenewed, notice.Info,
		fmt.Sprintf("%s renewed its contract; its next renewal is on %s.", a.Label, registry.InstantText(next)),
		Field{Name: "segment", Value: segment}, Field{Name: "account", Value: a.ID}, Field{Name: "next_renewal", Value: registry.InstantText(next)})
}

// accountLost emits account_lost: the account did not renew, and why.
func (acs *accounts) accountLost(t int64, segment string, a registry.Account, cause string) {
	why := "for other reasons"
	if cause == customers.CauseUnhappy {
		why = "unhappy with the service"
	}
	acs.out.Notify(t, NoticeAccountLost, notice.Critical, fmt.Sprintf("%s did not renew its contract, %s.", a.Label, why),
		Field{Name: "segment", Value: segment}, Field{Name: "account", Value: a.ID}, Field{Name: "cause", Value: cause})
}

// unissued adds to open the invoices of contract segment i's active
// accounts' current terms not yet issued, which the coming bills count.
func (acs *accounts) unissued(i int, open *ledger.Open) {
	c := acs.contracts[i]
	for k := range c.accounts {
		a := &c.accounts[k]
		if a.status != accountActive {
			continue
		}
		for n := a.invoices; n < acs.term(a).Invoices(); n++ {
			open.Add(acs.invoice(i, k, a, n))
		}
	}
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
func (acs *accounts) statuses(i int) []AccountStatus {
	c := acs.contracts[i]
	out := make([]AccountStatus, 0, len(c.accounts))
	for k := range c.accounts {
		a := &c.accounts[k]
		st := AccountStatus{
			ID: a.spec.ID, Label: a.spec.Label, Users: a.spec.Users, ContractValue: a.spec.ContractValue,
			TermMonths: a.spec.TermMonths, TermStart: acs.clock.Instant(a.termStart), Invoicing: a.spec.Invoicing,
			PaymentTermsDays: a.spec.PaymentTermsDays,
		}
		if a.status == accountLost {
			st.Lost, st.LostAt, st.Cause = true, acs.clock.Instant(a.lostTick), causeNames[a.cause]
		} else {
			st.Renewal, st.Outlook = acs.clock.Instant(a.renewal), outlookNames[a.outlook]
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

// outcomes lists every contract account's outcome, segments in
// scenario order, accounts in list order: lost; renewed when it renewed in
// the game; pending when its renewal_upcoming was given and its renewal not
// decided; in_term otherwise. At the end, a pending account's renewal is
// at or after the end.
// @spec-link [[rule_renewal_after_end_pending]]
func (acs *accounts) outcomes() []AccountOutcome {
	var out []AccountOutcome
	for i, c := range acs.contracts {
		if c == nil {
			continue
		}
		for k := range c.accounts {
			a := &c.accounts[k]
			o := AccountOutcome{Segment: acs.segs.seg(i).ID, ID: a.spec.ID, Label: a.spec.Label}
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
