package session

import (
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/avail"
	"github.com/kluthen/arch_gm/internal/view"
)

// withOffer is few-days's edits for a game with one offer opening at
// 01:00, answered within an hour, and both answers available.
var withOffer = []string{
	"actions: [restart, resize]", "actions: [restart, resize, accept_offer, decline_offer]",
	"events:\n", `events:
  - id: big-deal
    kind: opportunity
    timing: {at: "2027-01-04T01:00:00Z"}
    params: {category: business, title: "Hartley Group wants a pilot", offer: "A pilot.", answer_within: "1h", effects: [{kind: unlock_actions, actions: [restart]}]}
    expect: offered
`,
}

// The listing offers accept_offer and decline_offer on an open offer, with
// target_kind offer, after the box entries, which carry target_kind box;
// an answer and a box action in one tick are both accepted, a second
// answer to the same offer is already_pending; once the offer is closed,
// neither is listed and an answer is action_unavailable.
//
// @test-link [[rule_offer_answer_actions]]
// @test-link [[rule_listing_target_kind]]
// @test-link [[specification_offer_answer_actions]]
// @test-link [[rule_offer_accept_decline_lapse]]
func TestOfferAnswers(t *testing.T) {
	s := newSession(t, fewDays, withOffer...)
	l := s.Actions(view.Player)
	for _, a := range l.Actions {
		if a.TargetKind != avail.TargetBox {
			t.Fatalf("before the offer: %+v", a)
		}
	}
	if l.MoreLocked {
		t.Fatal("more_locked with every action available")
	}
	step(t, s, 3601)
	l = s.Actions(view.Player)
	n := len(l.Actions)
	if n < 2 {
		t.Fatalf("listing %+v", l)
	}
	acc, dec := l.Actions[n-2], l.Actions[n-1]
	if acc.Kind != "accept_offer" || acc.Target != "big-deal" || acc.TargetKind != avail.TargetOffer ||
		acc.Label != "Accept offer: Hartley Group wants a pilot" || len(acc.Params) != 0 ||
		dec.Kind != "decline_offer" || dec.Target != "big-deal" || dec.TargetKind != avail.TargetOffer ||
		dec.Label != "Decline offer: Hartley Group wants a pilot" {
		t.Fatalf("offer entries %+v %+v", acc, dec)
	}
	if _, err := s.Act("decline_offer", "big-deal", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Act("restart", "app", nil); err != nil {
		t.Fatalf("a box action beside an answer: %v", err)
	}
	before := saved(t, s)
	_, err := s.Act("accept_offer", "big-deal", nil)
	refused(t, s, before, err, CodeAlreadyPending)
	step(t, s, 1)
	if o := s.Offers(); len(o) != 1 || o[0].Status.String() != "declined" {
		t.Fatalf("offers %+v", o)
	}
	for _, a := range s.Actions(view.Player).Actions {
		if a.TargetKind == avail.TargetOffer {
			t.Fatalf("a closed offer listed: %+v", a)
		}
	}
	before = saved(t, s)
	_, err = s.Act("accept_offer", "big-deal", nil)
	refused(t, s, before, err, CodeActionUnavailable)
	log := s.ActionLog(0)
	if len(log) != 2 || log[0].Kind != "decline_offer" || log[0].Target != "big-deal" || log[1].Kind != "restart" {
		t.Fatalf("action log %+v", log)
	}
}

// A lapsed offer cannot be answered; a save with an answered offer replays
// to the same state.
//
// @test-link [[rule_offer_accept_decline_lapse]]
// @test-link [[specification_offer_state]]
func TestOfferLapseAndReplay(t *testing.T) {
	s := newSession(t, fewDays, withOffer...)
	step(t, s, 3601)
	if _, err := s.Act("accept_offer", "big-deal", nil); err != nil {
		t.Fatal(err)
	}
	step(t, s, 60)
	r := newSession(t, fewDays, withOffer...)
	step(t, r, 2*3600+1)
	if o := r.Offers(); len(o) != 1 || o[0].Status.String() != "lapsed" {
		t.Fatalf("offers %+v", o)
	}
	before := saved(t, r)
	_, err := r.Act("accept_offer", "big-deal", nil)
	refused(t, r, before, err, CodeActionUnavailable)

	loaded, err := Load(s.set, s.Save(), LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if loaded.g.Hash() != s.g.Hash() || !strings.Contains(loaded.Offers()[0].Status.String(), "accepted") {
		t.Fatalf("replayed: %+v", loaded.Offers())
	}
}
