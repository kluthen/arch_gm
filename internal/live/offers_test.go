package live

import (
	"slices"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/view"
)

// offerEdits are few-days's edits for a game whose only event is an offer
// opening at 01:00 (tick 3600), with both answers available.
var offerEdits = []string{
	"actions: [restart, resize]", "actions: [restart, resize, accept_offer, decline_offer]",
	"\nevents: []\n", "\nevents:\n" + `  - id: big-deal
    kind: opportunity
    timing: {at: "2027-01-04T01:00:00Z"}
    params: {category: business, title: "A pilot", offer: "A pilot.", answer_within: "1d", effects: [{kind: unlock_actions, actions: [restart]}]}
    expect: offered
`,
	noEvents,
}

func hasNotice(ns []sim.Notice, kind sim.NoticeKind) bool {
	return slices.ContainsFunc(ns, func(n sim.Notice) bool { return n.Kind == kind })
}

// At x10,000 an offer opening stops the batch at its tick: the speed drops
// to x1 with reason offer, holding nothing, so a speed request right after
// is accepted. A wait started before returns offer at the opening; one
// whose since is before it returns at once.
//
// @test-link [[rule_offer_drops_speed_to_x1]]
// @test-link [[rule_offer_wakes_the_wait]]
// @test-link [[specification_offer_speed_wait_and_strides]]
func TestOfferDropsTheSpeedAndWakesTheWait(t *testing.T) {
	st := newSetup(t, "", offerEdits...)
	g := st.create(t)
	rec := &recorder{clk: st.clk}
	ok(t, g.Observe(rec))
	ok(t, g.Join())
	ch := waitFor(t, g, 60*time.Second, nil)
	ok(t, g.SetSpeed(speed(t, "10000")))
	st.clk.Advance(time.Second)
	r := waited(t, g, ch)
	if r.Reason != WaitOffer || r.Tick != 3601 || r.Target != "1" || !hasNotice(r.Notices, sim.NoticeOfferReceived) {
		t.Fatalf("the wait: %+v", r)
	}
	if got := rec.reasons(); !slices.Equal(got, []Reason{ReasonJoin, ReasonPlayer, ReasonOffer}) {
		t.Fatalf("the changes: %v", got)
	}
	if d, err := g.State(view.Player); err != nil || len(d.HeldBy) != 0 {
		t.Fatalf("held by %v after an offer's drop (%v)", d.HeldBy, err)
	}
	since := int64(3000)
	if r := wait(t, g, 0, &since); r.Reason != WaitOffer {
		t.Fatalf("a wait from before the opening: %+v", r)
	}
	ok(t, g.SetSpeed(speed(t, "10000")))
	st.clk.Advance(time.Second)
	if in := info(t, g); in.Target != "10000" || in.Tick != 13601 {
		t.Fatalf("after the drop, back to x10,000: %+v", in)
	}
}

// An alert firing on the tick an offer opens gives one drop, reason alert,
// held until acknowledged; a wait over that tick returns alert, its notices
// including the offer_received.
//
// @test-link [[rule_offer_drops_speed_to_x1]]
// @test-link [[rule_offer_wakes_the_wait]]
func TestAlertOnAnOffersTick(t *testing.T) {
	st := newSetup(t, "", offerEdits...)
	g := st.create(t)
	rec := &recorder{clk: st.clk}
	ok(t, g.Observe(rec))
	ok(t, g.Join())
	ok(t, g.SetSpeed(speed(t, "1000")))
	st.clk.Advance(3 * time.Second)
	ok(t, g.SetSpeed(speed(t, "100")))
	st.clk.Advance(6 * time.Second)
	ok(t, g.SetSpeed(speed(t, "1")))
	if in := info(t, g); in.Tick != 3600 {
		t.Fatalf("not at the offer's tick: %+v", in)
	}
	since := int64(3600)
	at, err := g.AlertSet("few", "customers<100")
	ok(t, err)
	ok(t, g.SetSpeed(speed(t, "10000")))
	st.clk.Advance(time.Second)
	r := wait(t, g, 0, &since)
	if at != 3600 || r.Reason != WaitAlert || r.Tick != 3601 || !hasNotice(r.Notices, sim.NoticeOfferReceived) {
		t.Fatalf("the alert set at %d; the wait: %+v", at, r)
	}
	got := rec.reasons()
	if got[len(got)-1] != ReasonAlert || slices.Contains(got, ReasonOffer) {
		t.Fatalf("the changes: %v", got)
	}
	refused(t, g.SetSpeed(speed(t, "10")), CodeSpeedHeld)
}
