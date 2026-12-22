package market

import (
	"fmt"
	"math"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/rng"
)

// accountsSave is the accounts' save: their sections' encoder and decoder,
// and the checks of what is read.
// @spec-link [[specification_sim_market_front]]
type accountsSave struct{ acs *accounts }

// save is the accounts' save.
func (acs *accounts) save() accountsSave { return accountsSave{acs} }

// checkInvoice refuses an open invoice out of range: no such account, an
// amount below 0, a due instant other than its issue plus the account's
// payment terms, an issue the game has not reached, or a paying batch
// already past, in a state at tick tick.
// @spec-link [[specification_contract_invoices_state]]
func (sv accountsSave) checkInvoice(inv ledger.Invoice, tick int64) error {
	if inv.Segment < 0 || inv.Segment >= len(sv.acs.contracts) || sv.acs.contracts[inv.Segment] == nil {
		return fmt.Errorf("segment %d is no contract segment", inv.Segment)
	}
	c := sv.acs.contracts[inv.Segment]
	if inv.Account < 0 || inv.Account >= len(c.accounts) {
		return fmt.Errorf("segment %s has no account %d", sv.acs.segs.seg(inv.Segment).ID, inv.Account)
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
	if b := sv.acs.books.Ledger().PayingBatch(inv.Due); b <= 0 || b < tick {
		return fmt.Errorf("account %s: its paying batch at tick %d is past", a.spec.ID, b)
	}
	return nil
}

// @spec-link [[specification_contract_account_state]]
func (sv accountsSave) encode(e *encoder) {
	for _, c := range sv.acs.contracts {
		if c == nil {
			continue
		}
		e.Int(int64(len(c.accounts)))
		for k := range c.accounts {
			a := &c.accounts[k]
			e.Int(a.OriginEvent)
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

func (sv accountsSave) decode(d *decoder, tick int64, added AddedAccountOf) {
	for i, c := range sv.acs.contracts {
		if c == nil {
			continue
		}
		if err := sv.decodeSegmentAccounts(i, d, tick, added); err != nil {
			d.Fail("segment %s: %v", sv.acs.segs.seg(i).ID, err)
			return
		}
	}
	sv.acs.planContract()
}

// termAfter reports whether an account's term's start is the one its
// renewals decided give: its file term's start, renewed once per renewal
// decided, the last one excepted for a lost account, each at or before the
// tick the game is at.
func (sv accountsSave) termAfter(a *account, tick int64) bool {
	renewed := a.renewals
	if a.status == accountLost {
		renewed--
	}
	if renewed < 0 {
		return false
	}
	t := sv.acs.clock.TicksTo(a.spec.Started)
	for range renewed {
		if t = sv.acs.clock.TicksTo(customers.RenewalInstant(sv.acs.clock.Instant(t), a.spec.TermMonths)); t >= tick {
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
func (sv accountsSave) decodeSegmentAccounts(i int, d *decoder, tick int64, added AddedAccountOf) error {
	c := sv.acs.contracts[i]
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
			spec, ok := added(sv.acs.segs.seg(i).ID, ev, idx)
			if !ok {
				return fmt.Errorf("account %d: origin (%d, %d), no add_account on this segment", k, ev, idx)
			}
			a.OriginEvent, a.originIndex, a.spec = ev, idx, spec
		} else if ev != a.OriginEvent || idx != a.originIndex {
			return fmt.Errorf("account %d: origin (%d, %d), not the file's (-1, %d)", k, ev, idx, k)
		}
		if a.brought {
			brought = true
			continue
		}
		if err := sv.checkAccount(i, a, sv.issueLimit(a, tick), tick); err != nil {
			return err
		}
	}
	if brought {
		return nil
	}
	return sv.checkFigures(i)
}

// checkAccount checks an account's changing fields against its term's
// start and the tick the game is at, its invoices issued to tick limit,
// then rebuilds its renewal tick and its stream.
// @spec-link [[specification_contract_account_state]]
func (sv accountsSave) checkAccount(i int, a *account, limit, tick int64) error {
	c := sv.acs.contracts[i]
	switch {
	case !sv.termAfter(a, tick):
		return fmt.Errorf("account %s: %d renewals decided, and a term started at tick %d", a.spec.ID, a.renewals, a.termStart)
	case a.term.Count < 0 || a.term.Count > tick/60 || !(a.term.Sum >= 0 && a.term.Sum <= float64(a.term.Count)) || math.IsNaN(a.term.Sum):
		return fmt.Errorf("account %s: R_term's sum %v over %d minutes", a.spec.ID, a.term.Sum, a.term.Count)
	case a.invoices != sv.acs.issuedBy(a, limit):
		return fmt.Errorf("account %s: %d invoices issued", a.spec.ID, a.invoices)
	case a.status == accountActive && (a.lostTick != -1 || a.cause != causeNone):
		return fmt.Errorf("account %s: active, lost at tick %d for cause %d", a.spec.ID, a.lostTick, a.cause)
	case a.status == accountLost && (a.lostTick < 0 || a.lostTick >= tick || a.cause == causeNone || a.outlook != outlookNone):
		return fmt.Errorf("account %s: lost at tick %d for cause %d with outlook %d", a.spec.ID, a.lostTick, a.cause, a.outlook)
	}
	a.renewal = sv.acs.renewalTick(a)
	notice := c.noticeTick(a)
	switch {
	case a.status == accountActive && a.renewal < tick:
		return fmt.Errorf("account %s: active, its renewal at tick %d already past", a.spec.ID, a.renewal)
	case a.status == accountActive && a.outlook == outlookNone && notice < min(tick, sv.acs.clock.EndTick()):
		return fmt.Errorf("account %s: no outlook, and its notice was due at tick %d", a.spec.ID, notice)
	case a.status == accountActive && a.outlook != outlookNone && notice >= tick:
		return fmt.Errorf("account %s: an outlook before its notice, due at tick %d", a.spec.ID, notice)
	case a.status == accountLost && a.lostTick != a.renewal:
		return fmt.Errorf("account %s: lost at tick %d, and its renewal was at %d", a.spec.ID, a.lostTick, a.renewal)
	}
	a.stream = rng.New(uint64(sv.acs.sc.Seed), streamKey(sv.acs.segs.seg(i).ID, a.spec.ID))
	for range a.renewals {
		a.stream.Float64()
	}
	return nil
}

// checkFigures recomputes a contract segment's figures from its accounts
// and refuses customers the accounts do not give.
func (sv accountsSave) checkFigures(i int) error {
	n := sv.acs.segs.seg(i).Customers
	if got, _ := sv.acs.figures(i); got != n {
		return fmt.Errorf("%d customers, and %d active accounts", n, got)
	}
	return nil
}

// checkBrought checks, in the consistency pass, an account an offer
// brought whose first term starts at tick first, −1 while its segment
// waits for an activation: until then the account is as built, then as
// startFirstTerm left it until the game has run its first term's start,
// then checked as any other, its invoices issued from its first term's
// start on (spec D244).
// @spec-link [[specification_segment_activation]]
func (sv accountsSave) checkBrought(i int, a *account, first, tick int64) error {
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
		sv.acs.startFirstTerm(a, first)
		a.stream = rng.New(uint64(sv.acs.sc.Seed), streamKey(sv.acs.segs.seg(i).ID, a.spec.ID))
		return nil
	}
	a.spec.Started = sv.acs.clock.Instant(first)
	a.waiting = false
	return sv.checkAccount(i, a, sv.issueLimit(a, tick), tick)
}

// AddedAccountOf answers, for the add_account effect idx of event ev on the
// segment with the id, the account it adds, or false when that effect is
// none: the coordinator's, which reads the events and asks the effect, keyed
// by the segment's id (spec D628).
type AddedAccountOf func(segmentID string, ev, idx int64) (registry.Account, bool)

// issueLimit is the last tick an account's invoices have been issued to:
// the tick before the game's, or the tick it was lost at for a lost
// account.
func (sv accountsSave) issueLimit(a *account, tick int64) int64 {
	if a.status == accountLost {
		return a.lostTick
	}
	return max(0, tick-1)
}

// checkBroughtAccounts checks contract segment i's accounts an offer
// brought: its file accounts, whose first term starts at fileFirst (−1
// while the segment waits for an activation), then those offers added,
// origins as added lists them, each one's first term starting at the tick
// addedFirst gives.
// @spec-link [[specification_segment_activation]]
func (sv accountsSave) checkBroughtAccounts(i int, fileFirst int64, added [][2]int64, addedFirst []int64, tick int64) error {
	c := sv.acs.contracts[i]
	file := 0
	for file < len(c.accounts) && c.accounts[file].OriginEvent < 0 {
		file++
	}
	if len(c.accounts)-file != len(added) {
		return fmt.Errorf("%d accounts added, and the offers accepted add %d", len(c.accounts)-file, len(added))
	}
	has := false
	for k := range c.accounts {
		a := &c.accounts[k]
		if !a.brought {
			continue
		}
		has = true
		first := fileFirst
		if k >= file {
			o := added[k-file]
			if a.OriginEvent != o[0] || a.originIndex != o[1] {
				return fmt.Errorf("account %s: origin (%d, %d), and the next account the offers add is (%d, %d)",
					a.spec.ID, a.OriginEvent, a.originIndex, o[0], o[1])
			}
			first = addedFirst[k-file]
		}
		if err := sv.checkBrought(i, a, first, tick); err != nil {
			return err
		}
		if first >= 0 && !a.waiting {
			sv.acs.segs.addWonOffer(i, 1)
		}
	}
	if !has {
		return nil
	}
	return sv.checkFigures(i)
}
