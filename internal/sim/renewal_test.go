package sim

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/rng"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// renewing is a contract scenario of one account, elm, whose one-month term
// renews a day after the start, at tick 86400; cpuMS sets how well it is
// served, renewal the renewal trait.
func renewing(id, cpuMS, renewal string) contractSpec {
	s := contractDefaults()
	s.accounts = `        - {id: ` + id + `, label: "Elm Partners", users: 120, contract_value: "12000.00", term_months: 1,
           started: "2026-12-05T00:00:00Z", invoicing: monthly}
`
	s.cpuMS, s.renewal = cpuMS, renewal
	return s
}

// takeNotices is the notices of a kind taken from g's outbox.
func takeNotices(g *Game, kind NoticeKind) []Notice {
	var out []Notice
	for _, n := range g.TakeNotices() {
		if n.Kind == kind {
			out = append(out, n)
		}
	}
	return out
}

func fieldsOf(n Notice) map[string]string {
	m := map[string]string{}
	for _, f := range n.Fields {
		m[f.Name] = f.Value
	}
	return m
}

// The renewal's draw is the account's own stream, renewal:<segment>:<account>
// under the scenario's seed, one value per renewal in order: fixed vectors.
// Served well or badly, the account draws the same value; what the service
// changes is p.
//
// @test-link [[rule_renewal_by_draw]]
// @test-link [[specification_contract_renewal_step]]
func TestRenewalDrawIsPinned(t *testing.T) {
	s := rng.New(4242, "renewal:firms:elm")
	if u1, u2 := s.Float64(), s.Float64(); u1 != 0.3413327969934282 || u2 != 0.7939694953352362 {
		t.Fatalf("renewal:firms:elm draws %v, %v", u1, u2)
	}
	var ps []float64
	for _, cpu := range []string{"2", "400"} {
		_, g := loadContract(t, renewing("elm", cpu, ""))
		runTo(t, g, 86400)
		a := market.SeamOf(&g.market).Account(0, 0)
		_, p := market.SeamOf(&g.market).RBarAndP(0, a)
		ps = append(ps, p)
		step(t, g, 1)
		if a.Renewals() != 1 {
			t.Fatalf("cpu %s: %d renewals decided", cpu, a.Renewals())
		}
		if u := a.Draw(); u != 0.7939694953352362 {
			t.Errorf("cpu %s: the stream's next value %v, want the second vector", cpu, u)
		}
	}
	if !(ps[0] > 0.9 && ps[1] < 0.01) {
		t.Errorf("p served well %v, badly %v", ps[0], ps[1])
	}
}

// Served well, the account renews: a new term from the renewal instant,
// notice account_renewed. Served badly, it is lost, unhappy with the
// service: it stays in the state with its tick and cause, the segment's
// customers, users and MRR drop it, its users make no traffic, notice
// account_lost. Both restore to the same next draw.
//
// @test-link [[rule_renewal_outcome]]
// @test-link [[req_contract_segments]]
// @test-link [[specification_contract_account_state]]
// @test-link [[specification_contract_renewal_step]]
func TestRenewalOutcome(t *testing.T) {
	sc, g := loadContract(t, renewing("elm", "2", ""))
	runTo(t, g, 86400)
	g.TakeNotices()
	step(t, g, 1)
	a := market.SeamOf(&g.market).Account(0, 0)
	next := tickOf(t, g, "2027-02-05T00:00:00Z")
	if !a.Active() || a.TermStart() != 86400 || a.RenewalTick() != next || a.Term().Count != 0 || a.Outlook() != "" {
		t.Fatalf("renewed: %+v", a)
	}
	ns := takeNotices(g, NoticeAccountRenewed)
	if len(ns) != 1 || ns[0].Tick != 86400 || ns[0].Severity != Info ||
		fieldsOf(ns[0])["next_renewal"] != "2027-02-05T00:00:00Z" || fieldsOf(ns[0])["account"] != "elm" || fieldsOf(ns[0])["segment"] != "firms" {
		t.Fatalf("account_renewed: %+v", ns)
	}
	if got := g.AccountOutcomes(); len(got) != 1 || got[0].Outcome != AccountRenewed {
		t.Errorf("outcomes %+v", got)
	}
	// The new term's notice comes 30 days before its renewal, on the 6th.
	if a.Outlook() != "" || market.SeamOf(&g.market).NextContract() != tickOf(t, g, "2027-01-06T00:00:00Z") {
		t.Errorf("the new term: outlook %q, contract step at %d", a.Outlook(), market.SeamOf(&g.market).NextContract())
	}

	_, b := loadContract(t, renewing("elm", "400", ""))
	runTo(t, b, 86400)
	b.TakeNotices()
	step(t, b, 1)
	s := market.SeamOf(&b.market).Seg(0)
	l := market.SeamOf(&b.market).Account(0, 0)
	if !l.Lost() || l.LostTick() != 86400 || l.Cause() != customers.CauseUnhappy {
		t.Fatalf("lost: %+v", l)
	}
	if s.State().Customers != 0 || market.SeamOf(&b.market).Seg(0).Users() != 0 || s.MRR() != 0 || s.State().LostUnhappy != 1 || s.State().LostOther != 0 {
		t.Errorf("after the loss: customers %d, users %d, MRR %d, lost %d/%d", s.State().Customers, market.SeamOf(&b.market).Seg(0).Users(), s.MRR(), s.State().LostUnhappy, s.State().LostOther)
	}
	if got := b.traffic.Input().Journeys[b.place(s.Journey(0).Tree())].Arrivals; got != 0 {
		t.Errorf("a lost account's users still arrive: %v", got)
	}
	ns = takeNotices(b, NoticeAccountLost)
	if len(ns) != 1 || ns[0].Severity != Critical || fieldsOf(ns[0])["cause"] != "unhappy" {
		t.Fatalf("account_lost: %+v", ns)
	}
	if got := b.AccountOutcomes(); len(got) != 1 || got[0].Outcome != AccountLost || got[0].Cause != "unhappy" || got[0].Label != "Elm Partners" {
		t.Errorf("outcomes %+v", got)
	}
	if market.SeamOf(&b.market).NextContract() != -1 {
		t.Errorf("the contract step still due at %d with no active account", market.SeamOf(&b.market).NextContract())
	}

	// Both restore, the lost account included, to the same next draw.
	for _, x := range []*Game{g, b} {
		r, err := Restore(sc, x.set, x.Encode(), x.EncodeOutputs())
		if err != nil {
			t.Fatal(err)
		}
		if u, v := market.SeamOf(&x.market).Account(0, 0).Draw(), market.SeamOf(&r.market).Account(0, 0).Draw(); u != v {
			t.Errorf("restored draw %v, want %v", v, u)
		}
		if market.SeamOf(&r.market).NextContract() != market.SeamOf(&x.market).NextContract() {
			t.Errorf("restored contract step at %d, want %d", market.SeamOf(&r.market).NextContract(), market.SeamOf(&x.market).NextContract())
		}
	}
}

// An account lost though R̄ was above the threshold left for other
// reasons.
//
// @test-link [[rule_renewal_outcome]]
func TestRenewalLostForOtherReasons(t *testing.T) {
	// acme draws 0.644 first; renew_base 0.5 caps p under it.
	_, g := loadContract(t, renewing("acme", "2", "{model: logistic_renewal, renew_base: 0.5}"))
	runTo(t, g, 86401)
	s := market.SeamOf(&g.market).Seg(0)
	if a := market.SeamOf(&g.market).Account(0, 0); !a.Lost() || a.Cause() != customers.CauseOther || s.State().LostOther != 1 {
		t.Fatalf("lost: %+v, lost for other reasons %d", a, s.State().LostOther)
	}
	if ns := takeNotices(g, NoticeAccountLost); len(ns) != 1 || fieldsOf(ns[0])["cause"] != "other" {
		t.Errorf("account_lost %+v", ns)
	}
}

// renewal_upcoming comes notice_ahead before the renewal, with the outlook
// p gives then (a warning at risk), or at tick 0 when that instant is not
// after the start.
//
// @test-link [[rule_renewal_outlook]]
// @test-link [[specification_contract_renewal_step]]
func TestRenewalUpcoming(t *testing.T) {
	_, g := loadContract(t, renewing("elm", "2", "{model: logistic_renewal, notice_ahead: 1h}"))
	ahead := int64(86400 - 3600)
	runTo(t, g, ahead)
	if ns := takeNotices(g, NoticeRenewalUpcoming); len(ns) != 0 {
		t.Fatalf("renewal_upcoming before notice_ahead: %+v", ns)
	}
	step(t, g, 1)
	ns := takeNotices(g, NoticeRenewalUpcoming)
	if len(ns) != 1 || ns[0].Tick != ahead || ns[0].Severity != Info {
		t.Fatalf("renewal_upcoming: %+v", ns)
	}
	want := map[string]string{"segment": "firms", "account": "elm", "renewal": "2027-01-05T00:00:00Z", "outlook": "on_track"}
	if got := fieldsOf(ns[0]); len(got) != 4 || got["renewal"] != want["renewal"] || got["outlook"] != want["outlook"] || got["account"] != "elm" {
		t.Errorf("fields %v, want %v", got, want)
	}
	if a := market.SeamOf(&g.market).Account(0, 0); a.Outlook() != customers.OutlookOnTrack {
		t.Errorf("the account keeps outlook %q", a.Outlook())
	}

	_, b := loadContract(t, renewing("elm", "400", "{model: logistic_renewal, notice_ahead: 1h}"))
	runTo(t, b, ahead+1)
	if ns := takeNotices(b, NoticeRenewalUpcoming); len(ns) != 1 || ns[0].Severity != Warning || fieldsOf(ns[0])["outlook"] != "at_risk" {
		t.Errorf("served badly: %+v", ns)
	}

	// notice_ahead 30d, the default, reaches before the start: at tick 0.
	_, c := loadContract(t, renewing("elm", "2", ""))
	step(t, c, 1)
	if ns := takeNotices(c, NoticeRenewalUpcoming); len(ns) != 1 || ns[0].Tick != 0 {
		t.Errorf("at the start: %+v", ns)
	}

	// A renewed term shorter than notice_ahead (to the 28th of February)
	// has its notice at its start, right after account_renewed.
	d := renewing("elm", "2", "")
	d.start, d.end = "2027-01-29T00:00:00Z", "2027-03-15T00:00:00Z"
	d.accounts = strings.Replace(d.accounts, "2026-12-05", "2026-12-30", 1)
	_, e := loadContract(t, d)
	runTo(t, e, 86400)
	e.TakeNotices()
	step(t, e, 1)
	var kinds []NoticeKind
	for _, n := range e.TakeNotices() {
		kinds = append(kinds, n.Kind)
		if n.Kind == NoticeRenewalUpcoming && fieldsOf(n)["renewal"] != "2027-02-28T00:00:00Z" {
			t.Errorf("the new term's notice: %+v", n)
		}
	}
	if !slices.Equal(kinds, []NoticeKind{NoticeAccountRenewed, NoticeRenewalUpcoming}) {
		t.Errorf("notices at the renewal: %v", kinds)
	}
}

// A renewal at or after the end is not decided and draws nothing: pending
// when its renewal_upcoming came in the game, in_term when none did.
//
// @test-link [[rule_renewal_after_end_pending]]
// @test-link [[specification_contract_renewal_step]]
func TestRenewalAtEndIsPending(t *testing.T) {
	for _, c := range []struct {
		renewal, want string
		notices       int
	}{
		{"", AccountPending, 1},
		{"{model: logistic_renewal, notice_ahead: 0s}", AccountInTerm, 0},
	} {
		s := renewing("elm", "2", c.renewal)
		s.end = "2027-01-05T00:00:00Z" // the renewal's instant
		_, g := loadContract(t, s)
		step(t, g, g.EndTick())
		if !g.Ended() {
			t.Fatal("the game has not ended")
		}
		a := market.SeamOf(&g.market).Account(0, 0)
		if a.Renewals() != 0 || !a.Active() {
			t.Errorf("%s: a renewal at the end decided: %+v", c.want, a)
		}
		if u := a.Draw(); u != 0.3413327969934282 {
			t.Errorf("%s: the stream drew before the end: next %v", c.want, u)
		}
		if got := g.AccountOutcomes(); len(got) != 1 || got[0].Outcome != c.want {
			t.Errorf("outcomes %+v, want %s", got, c.want)
		}
		if ns := takeNotices(g, NoticeRenewalUpcoming); len(ns) != c.notices {
			t.Errorf("%s: %d renewal_upcoming notices", c.want, len(ns))
		}
	}
}

// The contract step is a billing-class entry before the billing: at 00:00
// UTC on a 1st, before the month's.
//
// @test-link [[specification_contract_renewal_step]]
func TestContractStepBeforeBilling(t *testing.T) {
	s := contractDefaults()
	s.accounts = `        - {id: elm, label: "Elm Partners", users: 120, contract_value: "12000.00", term_months: 1,
           started: "2027-01-01T00:00:00Z", invoicing: monthly}
`
	_, g := loadContract(t, s)
	first := tickOf(t, g, "2027-02-01T00:00:00Z")
	if g.books.NextBilling() != first {
		t.Fatalf("billing at %d, want %d", g.books.NextBilling(), first)
	}
	runTo(t, g, first)
	if market.SeamOf(&g.market).NextContract() != first {
		t.Fatalf("the contract step at %d, want %d", market.SeamOf(&g.market).NextContract(), first)
	}
	if q := g.due(first); len(q) < 2 || q[0] != (entry{kind: entryContract}) || q[1] != (entry{kind: entryBilling}) {
		t.Errorf("entries %+v, want the contract step, then the billing", q)
	}
	before := bytes.Clone(g.Encode())
	step(t, g, 1)
	if bytes.Equal(before, g.Encode()) || market.SeamOf(&g.market).Account(0, 0).Renewals() != 1 {
		t.Error("the renewal was not decided on the 1st")
	}
	if !slices.ContainsFunc(g.TakeNotices(), func(n Notice) bool { return n.Kind == NoticeBilling }) {
		t.Error("no billing after the contract step")
	}
}
