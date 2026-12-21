package sim

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/kluthen/arch_gm/internal/sim/market"
)

// offerAt is an events item: an opportunity opening at instant, answered
// within answerWithin, adding the expense line deal-<id>.
func offerAt(id, instant, answerWithin string) string {
	return fmt.Sprintf("  - {id: %s, kind: opportunity, timing: {at: %q}, params: {category: business, title: %q, "+
		"offer: \"A pilot.\", answer_within: %q, effects: [{kind: add_expense, expense: {id: deal-%s, label: Deal, amount: \"1.00\"}}]}, expect: offered}\n",
		id, instant, "Deal "+id, answerWithin, id)
}

// offerSpec is a game whose availability lists both answers, with events.
func offerSpec(events string) spec {
	s := defaults()
	s.actions = "restart, resize, accept_offer, decline_offer"
	s.events = events
	return s
}

func answer(kind, id string) Action { return Action{Kind: kind, Target: id} }

// offerNotices are the notices taken that are about offers.
func offerNotices(g *Game) []Notice {
	var out []Notice
	for _, n := range g.TakeNotices() {
		switch n.Kind {
		case NoticeOfferReceived, NoticeOfferAccepted, NoticeOfferDeclined, NoticeOfferLapsed:
			out = append(out, n)
		}
	}
	return out
}

func wantOfferNotice(t *testing.T, n Notice, kind NoticeKind, sev Severity, tick int64, fields ...Field) {
	t.Helper()
	if n.Kind != kind || n.Severity != sev || n.Tick != tick || fmt.Sprint(n.Fields) != fmt.Sprint(fields) || n.Text == "" {
		t.Fatalf("notice %+v, want %s %s at %d with %v", n, kind, sev, tick, fields)
	}
}

// The tick of 2027-01-04T01:00:00Z, an hour after the start.
const offerTick = 3600

// An offer opens at its event's tick with offer_received; a live run
// (StopOn.Offer) stops after that tick, and nothing holds it there: the
// next run goes on. Accepted at the next tick, it takes rank 0 and gives
// offer_accepted. Another, unanswered, lapses at its deadline with
// offer_lapsed (warning); a third, answered at its deadline tick, counts.
//
// @test-link [[req_offers]]
// @test-link [[rule_offer_accept_decline_lapse]]
// @test-link [[rule_offer_drops_speed_to_x1]]
// @test-link [[specification_offer_state]]
// @test-link [[specification_offer_speed_wait_and_strides]]
func TestOfferLifecycle(t *testing.T) {
	g := newGame(t, offerSpec(offerAt("big", "2027-01-04T01:00:00Z", "3d")+
		offerAt("late", "2027-01-04T02:00:00Z", "1h")+offerAt("edge", "2027-01-04T03:00:00Z", "1h")), Options{})
	g.TakeNotices()
	stop, err := g.StepOn(2*offerTick, StopOn{Alert: true, Offer: true})
	if err != nil || stop.Reason != StopOffer || g.Tick() != offerTick+1 {
		t.Fatalf("stop %+v, %v at tick %d; want an offer stop after tick %d", stop, err, g.Tick(), offerTick)
	}
	ns := offerNotices(g)
	if len(ns) != 1 {
		t.Fatalf("notices %+v", ns)
	}
	wantOfferNotice(t, ns[0], NoticeOfferReceived, Info, offerTick,
		Field{Name: "offer", Value: "big"}, Field{Name: "title", Value: "Deal big"}, Field{Name: "deadline", Value: "2027-01-07T01:00:00Z"})
	o := g.Offers()
	if len(o) != 1 || o[0].ID != "big" || o[0].Status != OfferOpen || !o[0].Answered.IsZero() || o[0].Category != "business" ||
		o[0].Offer != "A pilot." || o[0].Requirements != "" || o[0].Deadline.Format("15:04") != "01:00" {
		t.Fatalf("offers %+v", o)
	}

	g.Queue(answer("accept_offer", "big"))
	stop = step(t, g, 1)
	if stop.Reason != StopDone || market.SeamOf(&g.market).Offer(0).Status != OfferAccepted || market.SeamOf(&g.market).Offer(0).Answered != offerTick+1 || market.SeamOf(&g.market).Offer(0).Rank != 0 {
		t.Fatalf("after accepting: %+v", market.SeamOf(&g.market).Offer(0))
	}
	wantOfferNotice(t, offerNotices(g)[0], NoticeOfferAccepted, Info, offerTick+1, Field{Name: "offer", Value: "big"}, Field{Name: "title", Value: "Deal big"})

	// late opens at 2h and lapses at 3h, after that tick's actions.
	stepTo(t, g, 3*offerTick)
	edgeDeadline := int64(4 * offerTick)
	if market.SeamOf(&g.market).Offer(1).Status != OfferOpen {
		t.Fatalf("late before its deadline tick: %+v", market.SeamOf(&g.market).Offer(1))
	}
	stepTo(t, g, 3*offerTick+1)
	if l := market.SeamOf(&g.market).Offer(1); l.Status != OfferLapsed || l.Answered != 3*offerTick || l.Rank != -1 {
		t.Fatalf("late after its deadline: %+v", l)
	}
	ns = offerNotices(g)
	wantOfferNotice(t, ns[0], NoticeOfferReceived, Info, 2*offerTick,
		Field{Name: "offer", Value: "late"}, Field{Name: "title", Value: "Deal late"}, Field{Name: "deadline", Value: "2027-01-04T03:00:00Z"})
	// edge opens in the event class of the tick late lapses at, before the
	// lapse at the end of its queue phase.
	wantOfferNotice(t, ns[1], NoticeOfferReceived, Info, 3*offerTick,
		Field{Name: "offer", Value: "edge"}, Field{Name: "title", Value: "Deal edge"}, Field{Name: "deadline", Value: "2027-01-04T04:00:00Z"})
	wantOfferNotice(t, ns[2], NoticeOfferLapsed, Warning, 3*offerTick, Field{Name: "offer", Value: "late"}, Field{Name: "title", Value: "Deal late"})
	// edge opened at 3h: answered at its deadline tick, the answer counts.
	stepTo(t, g, edgeDeadline)
	g.Queue(answer("decline_offer", "edge"))
	step(t, g, 1)
	if e := market.SeamOf(&g.market).Offer(2); e.Status != OfferDeclined || e.Answered != edgeDeadline {
		t.Fatalf("edge answered at its deadline tick: %+v", e)
	}
	ns = offerNotices(g)
	wantOfferNotice(t, ns[len(ns)-1], NoticeOfferDeclined, Info, edgeDeadline, Field{Name: "offer", Value: "edge"}, Field{Name: "title", Value: "Deal edge"})
	if _, open := market.SeamOf(&g.market).OpenOffer("edge"); open {
		t.Fatal("a closed offer is still open")
	}
	if !g.OfferOpenedSince(3*offerTick) || g.OfferOpenedSince(3*offerTick+1) {
		t.Fatal("OfferOpenedSince")
	}
}

// An alert firing on the tick an offer opens gives one stop, alert; a run
// that does not stop on offers runs past an opening.
//
// @test-link [[rule_offer_drops_speed_to_x1]]
// @test-link [[specification_offer_speed_wait_and_strides]]
func TestOfferStopSubsumedByAlert(t *testing.T) {
	g := newGame(t, offerSpec(offerAt("big", "2027-01-04T01:00:00Z", "3d")), Options{})
	stepTo(t, g, offerTick)
	g.QueueAlert(AlertAction{Kind: AlertSet, Rule: "any", Condition: "cash>0"})
	stop, err := g.StepOn(10, StopOn{Alert: true, Offer: true})
	if err != nil || stop.Reason != StopAlert || stop.Ticks != 1 || market.SeamOf(&g.market).OfferCount() != 1 {
		t.Fatalf("stop %+v, %v, %d offers; want one alert stop", stop, err, market.SeamOf(&g.market).OfferCount())
	}

	h := newGame(t, offerSpec(offerAt("big", "2027-01-04T01:00:00Z", "3d")), Options{})
	if stop := step(t, h, 2*offerTick); stop.Reason != StopDone || market.SeamOf(&h.market).OfferCount() != 1 {
		t.Fatalf("a run not stopping on offers: %+v, %d offers", stop, market.SeamOf(&h.market).OfferCount())
	}
}

// Occurrence n of a background opportunity opens the offer <id>:<n>.
//
// @test-link [[specification_offer_state]]
// @test-link [[req_offers]]
func TestBackgroundOfferIDs(t *testing.T) {
	g := newGame(t, offerSpec("  - {id: leads, kind: opportunity, timing: {background: {mean_interval: \"5d\"}}, "+
		"params: {category: tech, title: \"A tool\", offer: \"Cheaper.\", answer_within: \"1h\", effects: [{kind: unlock_actions, actions: [resize]}]}, expect: offered}\n"), Options{})
	ticks := drawn(t, g, 0)
	if len(ticks) < 2 {
		t.Fatalf("the fixture draws %d occurrences; it needs two", len(ticks))
	}
	stepTo(t, g, ticks[1]+1)
	o := g.Offers()
	if len(o) != 2 || o[0].ID != "leads:1" || o[1].ID != "leads:2" || o[0].Status != OfferLapsed || o[1].Status != OfferOpen ||
		o[1].OpenedTick != ticks[1] || o[1].Category != "tech" {
		t.Fatalf("offers %+v", o)
	}
}

// An accept run accepts each offer as it opens, at its opening tick, and
// logs no action.
//
// @test-link [[specification_accept_run_entry_point]]
func TestAcceptRun(t *testing.T) {
	s := offerSpec(offerAt("big", "2027-01-04T01:00:00Z", "3d") + offerAt("other", "2027-01-04T02:00:00Z", "3d"))
	g := newGame(t, s, Options{Accept: []int{1}})
	stepTo(t, g, 2*offerTick+1)
	if a, b := market.SeamOf(&g.market).Offer(0), market.SeamOf(&g.market).Offer(1); a.Status != OfferOpen || b.Status != OfferAccepted || b.Answered != 2*offerTick || b.Rank != 0 {
		t.Fatalf("offers %+v %+v", a, b)
	}
	if _, err := New(g.sc, g.set, Options{Accept: []int{5}}); err == nil {
		t.Fatal("Accept of no opportunity: no error")
	}
}

// An accept run of a background offer accepts each occurrence at its
// opening tick.
//
// @test-link [[specification_accept_run_entry_point]]
func TestAcceptRunBackground(t *testing.T) {
	g := newGame(t, offerSpec("  - {id: leads, kind: opportunity, timing: {background: {mean_interval: \"5d\"}}, "+
		"params: {category: tech, title: \"A tool\", offer: \"Cheaper.\", answer_within: \"1h\", effects: [{kind: unlock_actions, actions: [resize]}]}, expect: offered}\n"),
		Options{Accept: []int{0}})
	ticks := drawn(t, g, 0)
	if len(ticks) < 2 {
		t.Fatalf("the fixture draws %d occurrences; it needs two", len(ticks))
	}
	stepTo(t, g, ticks[1]+1)
	o := g.Offers()
	if len(o) != 2 || o[0].Status != OfferAccepted || o[1].Status != OfferAccepted || o[0].OpenedTick != ticks[0] || o[1].OpenedTick != ticks[1] {
		t.Fatalf("offers %+v", o)
	}
	for i := range market.SeamOf(&g.market).OfferCount() {
		x := market.SeamOf(&g.market).Offer(i)
		if x.Answered != ticks[i] {
			t.Errorf("offer %d answered at %d, opened at %d", i, x.Answered, ticks[i])
		}
	}
}

// A game with offers open, accepted, declined and lapsed restores to a
// state that re-encodes to the same bytes; a scenario without an
// opportunity has no offers section; an encoding naming an offer that did
// not open, or out of order, is refused.
//
// @test-link [[specification_offer_state]]
// @test-link [[specification_state_optional_sections]]
func TestOffersRestore(t *testing.T) {
	if g := newGame(t, defaults(), Options{}); len(g.optional) != 0 {
		t.Fatalf("a game without an opportunity has %d optional sections", len(g.optional))
	}
	g := newGame(t, offerSpec(offerAt("a", "2027-01-04T01:00:00Z", "3d")+offerAt("b", "2027-01-04T01:00:00Z", "1h")+
		offerAt("c", "2027-01-04T02:30:00Z", "1d")+offerAt("d", "2027-01-04T03:00:00Z", "1d")), Options{})
	stepTo(t, g, offerTick+1)
	g.Queue(answer("accept_offer", "a"))
	stepTo(t, g, 2*offerTick+1800+1)
	g.Queue(answer("decline_offer", "c"))
	stepTo(t, g, 3*offerTick+1)
	if len(g.optional) != 1 || g.optional[0] != offersSection || market.SeamOf(&g.market).OfferCount() != 4 {
		t.Fatalf("%d sections, %d offers", len(g.optional), market.SeamOf(&g.market).OfferCount())
	}
	state := g.Encode()
	r, err := Restore(g.sc, g.set, state, g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(r.Encode(), state) || fmt.Sprint(r.Offers()) != fmt.Sprint(g.Offers()) {
		t.Fatal("the restored game differs")
	}
	// The same game, stepped on, from both.
	g.Queue(answer("accept_offer", "d"))
	r.Queue(answer("accept_offer", "d"))
	stepTo(t, g, 4*offerTick)
	stepTo(t, r, 4*offerTick)
	if g.Hash() != r.Hash() || market.SeamOf(&r.market).Offer(3).Rank != 1 {
		t.Fatalf("diverged: %+v", market.SeamOf(&r.market).Offer(3))
	}

	// The offer list is the last section: count, then 41 bytes per offer.
	base := len(state) - 8 - 4*41
	for _, c := range []struct {
		what string
		at   int
		v    byte
	}{
		{"an event that opens no offer", base + 8, 9},
		{"an occurrence of an event that is not background", base + 8 + 8, 1},
		{"an unknown status", base + 8 + 16, 7},
		{"an open offer with an answer", base + 8 + 16, byte(OfferOpen)},
		{"a lapse before the deadline", base + 8 + 2*41 + 16, byte(OfferLapsed)},
		{"a rank on a declined offer", base + 8 + 16, byte(OfferDeclined)},
		{"an accepted offer without a rank", base + 8 + 2*41 + 16, byte(OfferAccepted)},
		{"an offer still open after its deadline", base + 8 + 41 + 16, byte(OfferOpen)},
	} {
		bad := bytes.Clone(state)
		bad[c.at] = c.v
		if _, err := Restore(g.sc, g.set, bad, g.EncodeOutputs()); err == nil {
			t.Errorf("%s: restored", c.what)
		}
	}
}
