package sim

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/sim/market"
)

// The test pushes start at 2027-01-04T01:00:00Z, an hour after the start.
const pushTick = 3600

// pushAt is an events item: a marketing push on bakeries at instant with
// the given parameters.
func pushAt(id, instant, params string) string {
	return fmt.Sprintf("  - {id: %s, kind: marketing_push, target: bakeries, timing: {at: %q}, params: {%s}, expect: felt}\n", id, instant, params)
}

// A push of 600 prospects over two hours, 5 a minute, visiting for 10
// minutes: 50 visitors at a time, 1 core of server time on top of the
// customers' 0.2. A one-core vm-1 saturates under it; a two-core vm-2 holds.
func pushSpec(params string) spec {
	s := defaults()
	s.perMonth = "0"
	s.events = pushAt("launch", "2027-01-04T01:00:00Z", `prospects: 600, duration: "2h"`+params)
	return s
}

// playPush plays a pushSpec game to the push's last visitor, the server
// resized to vm-2 first when big.
func playPush(t *testing.T, s spec, big bool) *Game {
	t.Helper()
	g := newGame(t, s, Options{})
	if big {
		g.Queue(resize("app", "vm-2"))
	}
	stepTo(t, g, pushTick+2*3600+10*60+60)
	return g
}

// The same push converts fewer prospects on a server sized for normal
// days than on a bigger one: on the bigger, nearly every prospect who
// would sign up does (conversion 0.1 of 600), and the rest count as not
// won.
//
// @test-link [[rule_push_conversion_by_service_quality]]
// @test-link [[req_marketing_pushes]]
// @test-link [[specification_marketing_push_state]]
func TestPushConvertsByTheServiceItMet(t *testing.T) {
	// conversion 0.02: at most 12 sign-ups, whose own load leaves vm-2
	// holding.
	small := playPush(t, pushSpec(", conversion: 0.02"), false)
	big := playPush(t, pushSpec(", conversion: 0.02"), true)
	ws, wb := market.SeamOf(&small.market).Seg(0).WonPush(), market.SeamOf(&big.market).Seg(0).WonPush()
	t.Logf("won from the push: %d on vm-1, %d on vm-2", ws, wb)
	if ws >= wb {
		t.Fatalf("won from the push: %d on vm-1, %d on vm-2; want fewer on vm-1", ws, wb)
	}
	if wb < 11 || wb > 12 {
		t.Errorf("won on vm-2 %d, want about 12", wb)
	}
	for _, g := range []*Game{small, big} {
		s := market.SeamOf(&g.market).Seg(0)
		won := float64(s.WonPush())
		if math.Abs(won+s.State().NotWon-12) > 1 || s.State().Won != s.WonPush() || s.State().Customers != 10+s.WonPush()-s.State().LostUnhappy-s.State().LostOther {
			t.Errorf("won %d, not won %v, of 12 who would sign up; Won %d, customers %d", s.WonPush(), s.State().NotWon, s.State().Won, s.State().Customers)
		}
		if market.SeamOf(&g.market).PushCount() != 0 {
			t.Errorf("%d pushes still running after the last visit", market.SeamOf(&g.market).PushCount())
		}
	}
}

// A push whose prospects all arrive while the server is down converts
// nobody, and leaves the segment's satisfaction, its minute integrals and
// its bad-service minutes as the same outage without the push does: the
// visitors are not customers.
//
// @test-link [[rule_push_visitors_are_not_customers]]
// @test-link [[rule_push_conversion_by_service_quality]]
func TestPushVisitorsAreNotCustomers(t *testing.T) {
	outage := crashAt("outage", "app", "2027-01-04T00:30:00Z", "4h")
	with, without := pushSpec(""), pushSpec("")
	with.events += outage
	without.events = outage
	gw, go_ := newGame(t, with, Options{}), newGame(t, without, Options{})
	for n := int64(0); n < 6*3600; n += 60 {
		step(t, gw, 60)
		step(t, go_, 60)
		a, b := market.SeamOf(&gw.market).Seg(0), market.SeamOf(&go_.market).Seg(0)
		if a.State().Satisfaction != b.State().Satisfaction || a.BadMinutes() != b.BadMinutes() || a.State().Customers != b.State().Customers {
			t.Fatalf("tick %d: satisfaction %v, bad minutes %v, customers %d with the push; %v, %v, %d without",
				gw.Tick(), a.State().Satisfaction, a.BadMinutes(), a.State().Customers, b.State().Satisfaction, b.BadMinutes(), b.State().Customers)
		}
	}
	s := market.SeamOf(&gw.market).Seg(0)
	if s.WonPush() != 0 || math.Abs(s.State().NotWon-60) > 1e-6 {
		t.Errorf("during the outage %d won, %v not won; want 0 and 60", s.WonPush(), s.State().NotWon)
	}

	// On a server that holds, the customers' own integrals leave the
	// visitors out: the minute's E_s is the customers' arrivals alone.
	g := newGame(t, pushSpec(""), Options{})
	g.Queue(resize("app", "vm-2"))
	stepTo(t, g, pushTick+30*60+30)
	j := market.SeamOf(&g.market).Seg(0).Journey(0)
	want := 30 * float64(market.SeamOf(&g.market).Seg(0).State().Customers) * 0.5 // 30 ticks of the minute at 0.5 a second each
	if math.Abs(j.E()-want) > 1e-9 || market.SeamOf(&g.market).Push(0).E() < 30*50*0.5-1e-6 {
		t.Errorf("mid-minute E_s %v, want %v; the push's E_p %v", j.E(), want, market.SeamOf(&g.market).Push(0).E())
	}
}

// A push's copies of its segment's journeys are trees of the flow's plan
// while it runs, laid out after the segment's own; once its last visitor
// left they are taken out, and taking one out again is a bug that fails
// loud.
//
// @test-link [[specification_sim_traffic_plan]]
func TestAPushsTreesAreRemovedOnce(t *testing.T) {
	g := newGame(t, pushSpec(""), Options{})
	stepTo(t, g, pushTick+60)
	if market.SeamOf(&g.market).PushCount() != 1 {
		t.Fatalf("%d pushes running, want 1", market.SeamOf(&g.market).PushCount())
	}
	h, own := market.SeamOf(&g.market).Push(0).Tree(0), market.SeamOf(&g.market).Seg(0).Journey(0).Tree()
	if g.place(own) != 0 || g.place(h) != 1 || g.traffic.Result(h).Arrivals <= 0 {
		t.Fatalf("the push running: the journey at %d, its copy at %d; want 0 and 1, the copy loaded", g.place(own), g.place(h))
	}
	stepTo(t, g, pushTick+2*3600+10*60+60)
	if market.SeamOf(&g.market).PushCount() != 0 || g.traffic.Result(h) != nil || g.place(own) != 0 {
		t.Fatalf("the push over: %d running, its copy laid out %v, the journey at %d", market.SeamOf(&g.market).PushCount(), g.traffic.Result(h) != nil, g.place(own))
	}
	defer func() {
		if recover() == nil {
			t.Error("removing a tree already removed did not fail")
		}
	}()
	g.traffic.Remove(h)
}

// A push announced none emits no announcement, and its sign-ups still
// come as customers_won from the push, with their source; at_start gives
// marketing_push_started at its tick with the last arrival's instant, and
// ahead gives marketing_push_announced ahead before it, at tick 0 when
// that is before the game's start.
//
// @test-link [[rule_push_announcement]]
// @test-link [[rule_notice_kinds]]
func TestPushAnnouncements(t *testing.T) {
	announced := func(g *Game) (out []Notice) {
		for _, n := range g.TakeNotices() {
			if n.Kind == NoticeMarketingPushAnnounced || n.Kind == NoticeMarketingPushStarted {
				out = append(out, n)
			}
		}
		return out
	}

	g := newGame(t, pushSpec(""), Options{})
	g.Queue(resize("app", "vm-2"))
	step(t, g, pushTick+20*60)
	ns := g.TakeNotices()
	if got := noticesOf(ns, NoticeMarketingPushAnnounced); len(got) != 0 {
		t.Errorf("announce none: %+v", got)
	}
	if got := noticesOf(ns, NoticeMarketingPushStarted); len(got) != 0 {
		t.Errorf("announce none: %+v", got)
	}
	won := noticesOf(ns, NoticeCustomersWon)
	if len(won) == 0 {
		t.Fatal("no customers_won from a push announced none")
	}
	if n := won[0]; field(n, "source") != "push" || field(n, "segment") != "bakeries" || n.Text != market.CustomersText(mustInt(t, field(n, "count")))+" subscribed, from the marketing push." {
		t.Errorf("customers_won %+v", n)
	}

	g = newGame(t, pushSpec(`, announce: at_start`), Options{})
	step(t, g, pushTick+1)
	got := announced(g)
	if len(got) != 1 || got[0].Kind != NoticeMarketingPushStarted || got[0].Tick != pushTick || got[0].Severity != Info ||
		!reflect.DeepEqual(got[0].Fields, []Field{{Name: "segment", Value: "bakeries"}, {Name: "ends", Value: "2027-01-04T03:00:00Z"}}) {
		t.Errorf("at_start: %+v", got)
	}

	s := pushSpec(`, announce: ahead, ahead: "2h"`)
	s.events = pushAt("launch", "2027-01-04T05:00:00Z", `prospects: 600, duration: "2h", announce: ahead, ahead: "2h"`) +
		pushAt("early", "2027-01-04T01:00:00Z", `prospects: 600, duration: "2h", announce: ahead, ahead: "1d"`)
	g = newGame(t, s, Options{})
	step(t, g, 6*3600)
	got = announced(g)
	if len(got) != 2 || got[0].Tick != 0 || field(got[0], "starts") != "2027-01-04T01:00:00Z" ||
		got[1].Tick != 3*3600 || field(got[1], "starts") != "2027-01-04T05:00:00Z" || got[1].Kind != NoticeMarketingPushAnnounced {
		t.Errorf("ahead: %+v", got)
	}

	// Left out, a push is not announced.
	g = newGame(t, s, Options{Without: []int{0, 1}})
	step(t, g, 6*3600)
	if got := announced(g); len(got) != 0 || market.SeamOf(&g.market).PushCount() != 0 {
		t.Errorf("left out: %+v", got)
	}
}

func mustInt(t *testing.T, s string) int64 {
	t.Helper()
	var n int64
	if _, err := fmt.Sscan(s, &n); err != nil {
		t.Fatal(err)
	}
	return n
}

// In a scenario that can start a push, customers won by acquisition give
// their source; without one, customers_won is v0.1's exactly.
//
// @test-link [[rule_notice_kinds]]
func TestCustomersWonSource(t *testing.T) {
	for _, c := range []struct {
		events string
		want   []Field
	}{
		{"", []Field{{Name: "segment", Value: "bakeries"}, {Name: "count", Value: "1"}}},
		{pushAt("late", "2027-02-10T00:00:00Z", `prospects: 1, duration: "1h"`),
			[]Field{{Name: "segment", Value: "bakeries"}, {Name: "count", Value: "1"}, {Name: "source", Value: "acquisition"}}},
	} {
		s := defaults()
		s.perMonth = "30"
		s.events = c.events
		g := newGame(t, s, Options{})
		step(t, g, 2*86400)
		won := noticesOf(g.TakeNotices(), NoticeCustomersWon)
		if len(won) == 0 || !reflect.DeepEqual(won[0].Fields, c.want) || won[0].Text != "1 customer subscribed." {
			t.Errorf("events %q: %+v, want fields %v", c.events, won, c.want)
		}
	}
}

// A game restored in the middle of a push plays on as the original: the
// running push, its accumulator and integrals are in the state, its
// parameters read back from its event.
//
// @test-link [[specification_marketing_push_state]]
// @test-link [[specification_state_encoding]]
func TestRestoreDuringAPush(t *testing.T) {
	if i := slices.Index(optionalSections, pushesSection); i != slices.Index(optionalSections, accountsSection)+1 {
		t.Errorf("the pushes' section at %d of %d, not right after the accounts'", i, len(optionalSections))
	}
	g := newGame(t, pushSpec(""), Options{})
	stepTo(t, g, pushTick+40*60+17)
	if market.SeamOf(&g.market).PushCount() != 1 {
		t.Fatalf("%d pushes running", market.SeamOf(&g.market).PushCount())
	}
	g.TakeNotices()
	r, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	sameGame(t, r, g)
	for _, n := range []int64{1, 43, 3 * 3600} {
		stepTo(t, g, g.Tick()+n)
		stepTo(t, r, r.Tick()+n)
		sameGame(t, r, g)
	}
	if !reflect.DeepEqual(r.TakeNotices(), g.TakeNotices()) {
		t.Error("the notices differ")
	}
	if market.SeamOf(&g.market).Seg(0).WonPush() == 0 {
		t.Error("the push won nobody")
	}

	// A state whose push no event starts is refused.
	bad := newGame(t, pushSpec(""), Options{})
	stepTo(t, bad, pushTick+60)
	market.SeamOf(&bad.market).Push(0).ForceOriginIndex(5)
	if _, err := Restore(bad.sc, bad.set, bad.Encode(), bad.EncodeOutputs()); err == nil {
		t.Error("a push from no event restored")
	}
}
