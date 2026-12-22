package sim

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// The tick of 2027-01-05T00:00:00Z, the first 00:00 UTC after the offer.
const nextMidnightTick = 86400

// activationGame is the contract test game with one offer opening at
// offerTick carrying effects: the firms declared active: false, their
// account without started, when firmsInactive; the bakeries beside them,
// declared active: false when bakeriesInactive.
func activationGame(t *testing.T, effects string, firmsInactive, bakeriesInactive bool) *Game {
	t.Helper()
	s := contractDefaults()
	s.bakeries = true
	s.end = "2027-01-06T00:00:00Z"
	if firmsInactive {
		s.accounts = `        - {id: acme, label: "Acme & Co", users: 120, contract_value: "12000.00", term_months: 12,
           invoicing: quarterly, payment_terms_days: 60}
`
	}
	text := s.yaml()
	edit := func(old, new string) {
		if !strings.Contains(text, old) {
			t.Fatalf("the scenario has no %q", old)
		}
		text = strings.Replace(text, old, new, 1)
	}
	if firmsInactive {
		edit(`label: "Accounting firms"`, "label: \"Accounting firms\"\n      active: false")
	}
	if bakeriesInactive {
		edit(`label: "Bakeries"`, "label: \"Bakeries\"\n      active: false")
	}
	edit("actions: [restart]", "actions: [restart, accept_offer, decline_offer]")
	edit("events: []\n", "events:\n"+effectsOffer("deal", effects))
	set := registries(t)
	sc, err := scenario.Load(set, []byte(text), scenario.Input{})
	if err != nil {
		t.Fatalf("loading: %v\n%s", err, text)
	}
	g, err := New(sc, set, Options{})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// accept accepts the offer deal at the tick after it opened and runs that
// tick; it returns the accepting tick.
func acceptDeal(t *testing.T, g *Game) int64 {
	t.Helper()
	stepTo(t, g, offerTick+1)
	g.Queue(answer("accept_offer", "deal"))
	at := g.Tick()
	stepTo(t, g, at+1)
	return at
}

const cobalt = `{kind: add_account, segment: firms, account: {id: cobalt, label: "Cobalt", users: 40, ` +
	`contract_value: "6000.00", term_months: 12, invoicing: monthly}}`

// restoreSame restores g's state and checks it re-encodes to the same
// bytes.
func restoreSame(t *testing.T, g *Game) *Game {
	t.Helper()
	state := g.Encode()
	r, err := Restore(g.sc, g.set, state, g.EncodeOutputs())
	if err != nil {
		t.Fatalf("restoring at tick %d: %v", g.Tick(), err)
	}
	if !bytes.Equal(r.Encode(), state) {
		t.Fatal("the restored game encodes differently")
	}
	return r
}

// A contract segment an offer activates, with an account the same offer
// adds, carries its users from the activation's flow phase on, but counts
// no customer and issues nothing until the next 00:00 UTC; then both
// accounts count, once each in won and won_offer, and issue their first
// invoices. segment_activated announces it, no customers_won. The game
// restores while the accounts wait and after, and steps on the same; an
// encoding whose issued count disagrees with the schedule, or that drops
// the added account, is refused.
//
// @test-link [[specification_segment_activation]]
// @test-link [[specification_offer_effects_registry]]
// @test-link [[req_offer_effects]]
func TestContractSegmentActivated(t *testing.T) {
	g := activationGame(t, "{kind: activate_segment, segment: firms}, "+cobalt, true, false)
	firms := market.SeamOf(&g.market).Seg(0)
	if firms.Active() || g.place(firms.Journey(0).Tree()) >= 0 {
		t.Fatal("the firms are active at the start")
	}
	g.TakeNotices()
	at := acceptDeal(t, g)
	var kinds []NoticeKind
	for _, n := range g.TakeNotices() {
		kinds = append(kinds, n.Kind)
	}
	if !slices.Contains(kinds, NoticeSegmentActivated) || slices.Contains(kinds, NoticeCustomersWon) {
		t.Fatalf("notices %v", kinds)
	}
	if !firms.Active() || g.place(firms.Journey(0).Tree()) < 0 {
		t.Fatal("the firms are not in the flow after the activation")
	}
	c := market.SeamOf(&g.market).Contract(0)
	if c.AccountCount() != 2 || c.Account(1).ID() != "cobalt" || c.Account(1).OriginEvent() != 0 || c.Account(1).OriginIndex() != 1 {
		t.Fatalf("%d accounts", c.AccountCount())
	}
	for k := range c.AccountCount() {
		a := c.Account(k)
		if !a.Waiting() || a.TermStart() != nextMidnightTick || a.Invoices() != 0 {
			t.Fatalf("account %s: waiting %v, term from %d, %d invoices", a.ID(), a.Waiting(), a.TermStart(), a.Invoices())
		}
	}
	if firms.State().Customers != 0 || firms.Users() != 0 || firms.MRR() != 0 || firms.State().Won != 0 || firms.WonOffer() != 0 {
		t.Fatalf("before the term: %d customers, %d users, MRR %d, won %d", firms.State().Customers, firms.Users(), firms.MRR(), firms.State().Won)
	}
	if at >= nextMidnightTick {
		t.Fatal("accepted after the midnight")
	}
	waiting := restoreSame(t, g)

	stepTo(t, g, nextMidnightTick+1)
	stepTo(t, waiting, nextMidnightTick+1)
	if g.Hash() != waiting.Hash() {
		t.Fatal("the game restored while its accounts waited diverged")
	}
	if firms.State().Customers != 2 || firms.Users() != 160 || firms.State().Won != 2 || firms.WonOffer() != 2 {
		t.Fatalf("after the term's start: %d customers, %d users, won %d, won_offer %d", firms.State().Customers, firms.Users(), firms.State().Won, firms.WonOffer())
	}
	issued := 0
	for _, r := range g.Receivables() {
		if r.Issued.Equal(g.clock.Instant(nextMidnightTick)) {
			issued++
		}
	}
	if issued != 2 || c.Account(0).Invoices() != 1 || c.Account(1).Invoices() != 1 {
		t.Fatalf("%d invoices issued at the term's start, %+v", issued, g.Receivables())
	}
	end := restoreSame(t, g)
	stepTo(t, end, end.EndTick())
	if res, ok := end.Result(); !ok || res.Segments[0].CustomersStart != 0 || res.Segments[0].MRRStart != 0 ||
		res.Segments[0].Won != 2 || res.Segments[0].WonOffer != 2 || res.Segments[0].CustomersEnd != 2 {
		t.Fatalf("result %+v", res.Segments)
	}

	c.Account(1).ForceInvoices(0)
	if _, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs()); err == nil {
		t.Fatal("an encoding with the added account's first invoice not issued restored")
	}
	c.Account(1).ForceInvoices(1)
	c.ForceTruncate(1)
	if _, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs()); err == nil {
		t.Fatal("an encoding without the added account restored")
	}
}

// A game with an alert rule on a segment an offer activated restores: the
// rule's observable is in the player view of the state being decoded, though
// the alerts come before the segments' active flags in the encoding. The
// restored game keeps the rule and plays on the same.
//
// @test-link [[specification_state_encoding]]
// @test-link [[specification_segment_activation]]
func TestRuleOnActivatedSegmentRestores(t *testing.T) {
	g := activationGame(t, "{kind: activate_segment, segment: bakeries}", false, true)
	acceptDeal(t, g)
	setRule(g, "won", "bakeries.customers>=1")
	stepTo(t, g, g.Tick()+60)
	r := restoreSame(t, g)
	sameGame(t, r, g)
	stepTo(t, g, offerTick+3*3600)
	stepTo(t, r, offerTick+3*3600)
	if g.Hash() != r.Hash() {
		t.Fatal("diverged")
	}
}

// An encoding with an alert rule on a segment not active is refused.
//
// @test-link [[specification_state_encoding]]
// @test-link [[specification_alert_conditions]]
func TestRuleOnInactiveSegmentRefused(t *testing.T) {
	early := activationGame(t, "{kind: activate_segment, segment: bakeries}", false, true)
	bakeries := market.SeamOf(&early.market).Seg(1)
	bakeries.ForceActive(true)
	setRule(early, "won", "bakeries.customers>=1")
	bakeries.ForceActive(false)
	stepTo(t, early, 1)
	_, err := Restore(early.sc, early.set, early.Encode(), early.EncodeOutputs())
	if err == nil || !strings.Contains(err.Error(), CodeUnknownObservable) {
		t.Fatalf("a rule on a segment not active: %v, want %s", err, CodeUnknownObservable)
	}
}

// A self_serve segment an offer activates has its initial customers at
// once, counted in won and won_offer, without customers_won; an
// anniversary-less one bills them on the 1st as present customers. Its
// result's customers at the start are 0. An encoding claiming the segment
// active with no offer accepted is refused.
//
// @test-link [[specification_segment_activation]]
func TestSelfServeSegmentActivated(t *testing.T) {
	g := activationGame(t, "{kind: activate_segment, segment: bakeries}", false, true)
	bakeries := market.SeamOf(&g.market).Seg(1)
	restoreSame(t, g)
	g.TakeNotices()
	acceptDeal(t, g)
	for _, n := range g.TakeNotices() {
		if n.Kind == NoticeCustomersWon {
			t.Fatalf("customers_won on the activation: %+v", n)
		}
	}
	if !bakeries.Active() || bakeries.State().Customers != 10 || bakeries.State().Won != 10 || bakeries.WonOffer() != 10 {
		t.Fatalf("bakeries: active %v, %d customers, won %d, won_offer %d", bakeries.Active(), bakeries.State().Customers, bakeries.State().Won, bakeries.WonOffer())
	}
	if !slices.ContainsFunc(market.SeamOf(&g.market).MonthlyBills(), func(b ledger.SegmentBill) bool { return b.ID == "bakeries" && b.Customers == 10 }) {
		t.Fatalf("bills %+v", market.SeamOf(&g.market).MonthlyBills())
	}
	r := restoreSame(t, g)
	if market.SeamOf(&r.market).Seg(1).WonOffer() != 10 {
		t.Fatalf("restored won_offer %d", market.SeamOf(&r.market).Seg(1).WonOffer())
	}
	stepTo(t, g, offerTick+3*3600)
	stepTo(t, r, offerTick+3*3600)
	if g.Hash() != r.Hash() {
		t.Fatal("diverged")
	}

	// The state a tick after the start (a state at tick 0 restores only
	// as the start) with the bakeries' flag set is refused.
	fresh := activationGame(t, "{kind: activate_segment, segment: bakeries}", false, true)
	stepTo(t, fresh, 1)
	before := fresh.Encode()
	market.SeamOf(&fresh.market).Seg(1).ForceActive(true)
	if bytes.Equal(fresh.Encode(), before) {
		t.Fatal("the flag is not in the encoding")
	}
	if _, err := Restore(fresh.sc, fresh.set, fresh.Encode(), fresh.EncodeOutputs()); err == nil {
		t.Fatal("a segment active without an activation restored")
	}
}
