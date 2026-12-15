package sim

import (
	"fmt"
	"slices"
	"testing"
)

// The same-tick order (MS v0.5.1 §4, item 3): crafted collisions of
// entries due on one tick, each named as applyDue dispatches it, in the
// order the queue applies them. Written against the code of v0.5.0, it
// pins that order through the release's refactor; describe is the one
// place that reads an entry's fields.
//
// @test-link [[rule_tick_processing_order]]
// @test-link [[specification_hardware_instants_queue]]
// @test-link [[rule_hardware_instants_order_in_a_tick]]
// @test-link [[specification_contract_renewal_step]]
// @test-link [[specification_daily_batch_queue_entry]]
// @test-link [[rule_push_announcement]]
func TestSameTickOrder(t *testing.T) {
	cases := []struct {
		name string
		// game builds the game and crafts its state; the entries due at
		// the tick it returns are compared with want.
		game func(t *testing.T) (*Game, int64)
		want []string
	}{
		{
			// A box's completion and hardware instants: the boxes' own
			// completions in box order, then the hardware's by kind rank
			// (power before failures), then in the part list's order.
			name: "completions with hardware instants",
			game: func(t *testing.T) (*Game, int64) {
				g := newHardwareGame(t, Options{WithoutFailureDraws: true})
				const at = 700
				g.fleet.boxes[1].pending, g.fleet.boxes[0].pending = at, at
				g.hardware.hw.parts[partP1].pending, g.hardware.hw.parts[partD1].pending = at, at
				g.hardware.hw.sites[0].cutEnd = at
				g.hardware.plan(g)
				return g, at
			},
			want: []string{
				"completion app", "completion db",
				"hardware power site 0",
				"hardware failure d1", "hardware failure p1",
			},
		},
		{
			// A box's completion with an instant of every hardware kind:
			// the completion first, then the hardware by kind rank, so
			// that each pair of hardware kinds is ordered: power, ticket,
			// delivery, arrival, rebuild, failure.
			name: "a completion with every hardware kind",
			game: func(t *testing.T) (*Game, int64) {
				g := newHardwareGame(t, Options{WithoutFailureDraws: true})
				const at = 700
				app := boxIndex(t, g, "app")
				g.fleet.boxes[app].pending = at
				g.hardware.hw.sites[0].cutEnd = at
				g.hardware.hw.tickets = append(g.hardware.hw.tickets, hwTicket{part: partP1, expected: at, status: ticketOpen, knownAt: -1, closed: -1})
				g.hardware.hw.orders = append(g.hardware.hw.orders, order{count: 1, at: at})
				g.hardware.hw.trip = &trip{arrive: at}
				*g.hardware.work(app) = hwWork{kind: workRebuild, end: at}
				g.hardware.hw.parts[partD2].pending = at
				g.hardware.plan(g)
				return g, at
			},
			want: []string{
				"completion app",
				"hardware power site 0", "hardware ticket ticket-1", "hardware delivery 0",
				"hardware arrival 0", "hardware rebuild app", "hardware failure d2",
			},
		},
		{
			// An event, an announcement and an offer's delayed push on one
			// tick: the events' class in the events' file order, an
			// accepted offer's push after every event.
			name: "event, announcement and offer push",
			game: func(t *testing.T) (*Game, int64) {
				g := newGame(t, collisionEvents(), Options{})
				stepTo(t, g, 1800)
				g.Queue(answer("accept_offer", "deal"))
				stepTo(t, g, 3600)
				return g, 3600
			},
			want: []string{
				"event c", "announcement launch", "event early", "offer push deal effect 0",
			},
		},
		{
			// A push at the game's start announced ahead is announced at
			// tick 0, the tick it fires: the announcement first. The
			// opening has applied both; the push is set back to not fired
			// to read the entries it had.
			name: "an event and its own announcement",
			game: func(t *testing.T) (*Game, int64) {
				g := newGame(t, collisionEvents(), Options{})
				dawn := eventIndex(t, g, "dawn")
				if g.events[dawn].tick != 0 || g.events[dawn].outcome == EventNotFired {
					t.Fatalf("dawn at tick %d, outcome %v: want fired at tick 0", g.events[dawn].tick, g.events[dawn].outcome)
				}
				g.events[dawn].outcome = EventNotFired
				return g, 0
			},
			want: []string{"announcement dawn", "event dawn"},
		},
		{
			// The contract step with the daily batch on a 1st, then the
			// player's actions in the order they were queued.
			name: "contract step with the daily batch",
			game: func(t *testing.T) (*Game, int64) {
				s := contractDefaults()
				s.accounts = `        - {id: elm, label: "Elm Partners", users: 120, contract_value: "12000.00", term_months: 1,
           started: "2027-01-01T00:00:00Z", invoicing: monthly}
`
				_, g := loadContract(t, s)
				if !g.books.dayCash {
					t.Fatal("the contract game has no daily batch")
				}
				first := tickOf(t, g, "2027-02-01T00:00:00Z")
				runTo(t, g, first)
				g.Queue(restart("db"))
				g.Queue(restart("app"))
				return g, first
			},
			want: []string{"contract step", "daily batch", "action restart db", "action restart app"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g, at := c.game(t)
			var got []string
			for _, e := range g.due(at) {
				got = append(got, describe(g, e))
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("due at tick %d:\n got %q\nwant %q", at, got, c.want)
			}
		})
	}
}

// collisionEvents is a game whose events collide at 01:00 (tick 3600):
// the crash c; the announcement of launch, two hours ahead of its 03:00;
// the push early; and the push the offer deal, opened at 00:29:59 and
// accepted at 00:30, starts after its 30-minute delay. The push dawn, at
// the start announced an hour ahead, is announced and fires at tick 0.
func collisionEvents() spec {
	s := defaults()
	s.actions = "restart, resize, accept_offer, decline_offer"
	s.events = crashAt("c", "app", "2027-01-04T01:00:00Z", "25m") +
		pushAt("launch", "2027-01-04T03:00:00Z", `prospects: 600, duration: "2h", announce: ahead, ahead: "2h"`) +
		pushAt("early", "2027-01-04T01:00:00Z", `prospects: 600, duration: "2h"`) +
		"  - {id: deal, kind: opportunity, timing: {at: \"2027-01-04T00:29:59Z\"}, params: {category: tech, " +
		"title: \"Deal\", offer: \"A deal.\", answer_within: \"1d\", effects: [{kind: start_push, segment: bakeries, " +
		"prospects: 100, duration: \"1h\", delay: \"30m\"}]}, expect: offered}\n" +
		pushAt("dawn", "2027-01-04T00:00:00Z", `prospects: 600, duration: "2h", announce: ahead, ahead: "1h"`)
	return s
}

func eventIndex(t *testing.T, g *Game, id string) int {
	t.Helper()
	for i := range g.events {
		if g.events[i].id == id {
			return i
		}
	}
	t.Fatalf("no event %q", id)
	return -1
}

// hardwareRanks name the hardware instants' kinds.
var hardwareRanks = map[entryKind]string{
	entryPower: "power", entryTicket: "ticket", entryDelivery: "delivery",
	entryArrival: "arrival", entryRebuild: "rebuild", entryFailure: "failure",
}

// describe names a queue entry as applyDue dispatches it: what applies,
// and on what.
func describe(g *Game, e entry) string {
	switch e.class() {
	case classBilling:
		switch {
		case e.kind == entryContract:
			return "contract step"
		case g.books.dayCash:
			return "daily batch"
		}
		return "billing"
	case classCompletion:
		if e.kind == entryCompletion {
			return "completion " + g.fleet.boxes[e.seq].id
		}
		on := fmt.Sprint(e.seq)
		switch e.kind {
		case entryFailure:
			on = g.hardware.hw.parts[e.seq].id
		case entryPower:
			on = "site " + on
		case entryTicket:
			on = ticketID(int(e.seq))
		case entryRebuild:
			on = g.fleet.boxes[e.seq].id
		}
		return "hardware " + hardwareRanks[e.kind] + " " + on
	case classEvent:
		switch e.kind {
		case entryOfferPush:
			k := int(e.seq)
			return fmt.Sprintf("offer push %s effect %d", g.events[g.market.offers[k].event].id, e.gen)
		case entryAnnouncement:
			return "announcement " + g.events[e.seq].id
		}
		return "event " + g.events[e.seq].id
	case classAction:
		a := g.actions[e.seq]
		if a.route == routeAlert {
			return "alert " + a.alertAction.Kind + " " + a.alertAction.Rule
		}
		return "action " + a.Kind + " " + a.Target
	}
	return fmt.Sprintf("unknown entry %+v", e)
}
