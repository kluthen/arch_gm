package sim

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/scenario"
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
	firms := g.market.segs.seg(0)
	if firms.active || g.place(firms.journeys[0].tree) >= 0 {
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
	if !firms.active || g.place(firms.journeys[0].tree) < 0 {
		t.Fatal("the firms are not in the flow after the activation")
	}
	c := g.market.acc.contracts[0]
	if len(c.accounts) != 2 || c.accounts[1].spec.ID != "cobalt" || c.accounts[1].originEvent != 0 || c.accounts[1].originIndex != 1 {
		t.Fatalf("accounts %+v", c.accounts)
	}
	for _, a := range c.accounts {
		if !a.waiting || a.termStart != nextMidnightTick || a.invoices != 0 {
			t.Fatalf("account %s: waiting %v, term from %d, %d invoices", a.spec.ID, a.waiting, a.termStart, a.invoices)
		}
	}
	if firms.Customers != 0 || firms.users != 0 || firms.mrr() != 0 || firms.Won != 0 || firms.wonOffer != 0 {
		t.Fatalf("before the term: %d customers, %d users, MRR %d, won %d", firms.Customers, firms.users, firms.mrr(), firms.Won)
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
	if firms.Customers != 2 || firms.users != 160 || firms.Won != 2 || firms.wonOffer != 2 {
		t.Fatalf("after the term's start: %d customers, %d users, won %d, won_offer %d", firms.Customers, firms.users, firms.Won, firms.wonOffer)
	}
	issued := 0
	for _, r := range g.Receivables() {
		if r.Issued.Equal(g.clock.Instant(nextMidnightTick)) {
			issued++
		}
	}
	if issued != 2 || c.accounts[0].invoices != 1 || c.accounts[1].invoices != 1 {
		t.Fatalf("%d invoices issued at the term's start, %+v", issued, g.Receivables())
	}
	end := restoreSame(t, g)
	stepTo(t, end, end.EndTick())
	if res, ok := end.Result(); !ok || res.Segments[0].CustomersStart != 0 || res.Segments[0].MRRStart != 0 ||
		res.Segments[0].Won != 2 || res.Segments[0].WonOffer != 2 || res.Segments[0].CustomersEnd != 2 {
		t.Fatalf("result %+v", res.Segments)
	}

	c.accounts[1].invoices = 0
	if _, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs()); err == nil {
		t.Fatal("an encoding with the added account's first invoice not issued restored")
	}
	c.accounts[1].invoices = 1
	c.accounts = c.accounts[:1]
	if _, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs()); err == nil {
		t.Fatal("an encoding without the added account restored")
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
	bakeries := g.market.segs.seg(1)
	restoreSame(t, g)
	g.TakeNotices()
	acceptDeal(t, g)
	for _, n := range g.TakeNotices() {
		if n.Kind == NoticeCustomersWon {
			t.Fatalf("customers_won on the activation: %+v", n)
		}
	}
	if !bakeries.active || bakeries.Customers != 10 || bakeries.Won != 10 || bakeries.wonOffer != 10 {
		t.Fatalf("bakeries: active %v, %d customers, won %d, won_offer %d", bakeries.active, bakeries.Customers, bakeries.Won, bakeries.wonOffer)
	}
	if !slices.ContainsFunc(g.market.segs.monthlyBills(), func(b ledger.SegmentBill) bool { return b.ID == "bakeries" && b.Customers == 10 }) {
		t.Fatalf("bills %+v", g.market.segs.monthlyBills())
	}
	r := restoreSame(t, g)
	if r.market.segs.seg(1).wonOffer != 10 {
		t.Fatalf("restored won_offer %d", r.market.segs.seg(1).wonOffer)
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
	fresh.market.segs.seg(1).active = true
	if bytes.Equal(fresh.Encode(), before) {
		t.Fatal("the flag is not in the encoding")
	}
	if _, err := Restore(fresh.sc, fresh.set, fresh.Encode(), fresh.EncodeOutputs()); err == nil {
		t.Fatal("a segment active without an activation restored")
	}
}
