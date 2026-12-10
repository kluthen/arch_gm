package sim

import (
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// The office's travel in hardwareFixture: 40 minutes, 6.00.
const (
	officeTravel int64 = 2400
	officeCost         = 6 * money.MicrosPerUnit
)

// withHands gives the office remote hands at 60.00 and a contractor at
// 90.00.
var withHands = []string{
	"      travel: {time: 40m, cost: \"6.00\"}\n",
	"      travel: {time: 40m, cost: \"6.00\"}\n      remote_hands: {cost: \"60.00\"}\n      contractor: {cost: \"90.00\"}\n",
}

// handsAction is a hardware action needing hands on a part, standing in
// for a swap: it records the tick and the part it is applied on.
type handsAction struct{ applied *[]handsApplied }

type handsApplied struct {
	tick int64
	part int
}

func (handsAction) Available(bool) bool { return false }
func (handsAction) Apply(registry.Game, int, registry.Block) {
	panic("a hardware action applied to a box")
}
func (handsAction) Targets() []registry.TargetKind { return []registry.TargetKind{registry.TargetPart} }
func (handsAction) AvailableOn(registry.HardwareView, registry.TargetKind, int) bool {
	return true
}
func (h handsAction) ApplyOn(g registry.Game, _ registry.TargetKind, part int, _ registry.Block) {
	*h.applied = append(*h.applied, handsApplied{g.Tick(), part})
}

// handsGame is a hardwareFixture game whose set also holds handsAction, as
// hands, with the records of its applications.
func handsGame(t *testing.T, edits ...string) (*Game, *[]handsApplied) {
	t.Helper()
	s, set := loadHardware(t, edits...)
	applied := &[]handsApplied{}
	err := set.Actions.Register(registry.Entry[registry.Action]{
		Name: "hands",
		Params: registry.Spec{{Name: registry.ParamBy, Type: registry.Enum, Doc: "Who.",
			Values: []string{registry.DoerSelf, registry.DoerRemoteHands, registry.DoerContractor}}},
		Impl: handsAction{applied: applied},
	})
	if err != nil {
		t.Fatal(err)
	}
	g, err := New(s, set, Options{})
	if err != nil {
		t.Fatal(err)
	}
	return g, applied
}

func hands(part, by string) Action {
	return Action{Kind: "hands", Target: part, Params: registry.Block{registry.ParamBy: {Type: registry.Enum, Text: by}}}
}

func goOnSite(site string) Action {
	return Action{Kind: "go_on_site", Target: site, Params: registry.Block{}}
}

// hardwareEntries are the ledger's trips and interventions, each its tick,
// kind, subject and amount.
func hardwareEntries(g *Game) []ledger.Entry {
	var out []ledger.Entry
	for _, e := range g.LedgerEntries(0) {
		switch e.Kind {
		case ledger.KindTravel, ledger.KindRemoteHandsFee, ledger.KindContractorFee:
			out = append(out, ledger.Entry{Tick: e.Tick, Kind: e.Kind, Subject: e.Subject, Amount: e.Amount})
		}
	}
	return out
}

// arrivals are the arrived_on_site notices taken, as their ticks.
func arrivals(g *Game) []int64 {
	var out []int64
	for _, n := range g.TakeNotices() {
		if n.Kind == NoticeArrivedOnSite {
			out = append(out, n.Tick)
		}
	}
	return out
}

// A go_on_site books its travel cost at the accepting tick and puts the
// player on the site its travel time later, with arrived_on_site, the
// player elsewhere in between; the player then stays there.
//
// @test-link [[rule_go_on_site_action]]
// @test-link [[rule_player_location]]
// @test-link [[specification_player_location_state]]
func TestGoOnSiteTravelsThenArrives(t *testing.T) {
	g := newHardwareGame(t, Options{})
	if g.PlayerSite() != outside || g.LastArrival() != -1 {
		t.Fatalf("at the start: on site %d, last arrival %d", g.PlayerSite(), g.LastArrival())
	}
	g.Queue(goOnSite("office"))
	if dest, travelling := g.Trip(); !travelling || dest != 0 {
		t.Fatalf("an accepted go_on_site: travelling %v to %d", travelling, dest)
	}
	step(t, g, 1)
	want := []ledger.Entry{{Tick: 0, Kind: ledger.KindTravel, Subject: "office", Amount: -officeCost}}
	if got := hardwareEntries(g); !slices.Equal(got, want) {
		t.Errorf("ledger %+v, want %+v", got, want)
	}
	step(t, g, officeTravel-1)
	if g.PlayerSite() != outside || len(arrivals(g)) != 0 {
		t.Fatalf("at tick %d: on site %d", g.Tick(), g.PlayerSite())
	}
	step(t, g, 1)
	if got := arrivals(g); !slices.Equal(got, []int64{officeTravel}) {
		t.Errorf("arrivals %v, want [%d]", got, officeTravel)
	}
	if _, travelling := g.Trip(); travelling || g.PlayerSite() != 0 || g.LastArrival() != officeTravel {
		t.Errorf("after the trip: travelling %v, on site %d, last arrival %d", travelling, g.PlayerSite(), g.LastArrival())
	}
	if !g.ArrivedSince(officeTravel) || g.ArrivedSince(officeTravel+1) {
		t.Errorf("arrived since %d: %v; since %d: %v", officeTravel, g.ArrivedSince(officeTravel),
			officeTravel+1, g.ArrivedSince(officeTravel+1))
	}
	step(t, g, 3600)
	if g.PlayerSite() != 0 {
		t.Errorf("an hour later, on site %d", g.PlayerSite())
	}
}

// The doers come in the owner's order, the default first, each with its
// delay and cost: the player on site, the remote hands, the player from
// afar, the contractor; while travelling, the player only toward the
// trip's destination, its delay the travel left and its cost 0.00.
//
// @test-link [[rule_who_acts_on_a_repair]]
// @test-link [[api_hardware_listing_options]]
func TestDoers(t *testing.T) {
	self := func(delay int64, cost money.Amount) Doer {
		return Doer{ID: registry.DoerSelf, Delay: delay, Cost: cost}
	}
	rh := Doer{ID: registry.DoerRemoteHands, Cost: 60 * money.MicrosPerUnit}
	co := Doer{ID: registry.DoerContractor, Cost: 90 * money.MicrosPerUnit}

	g := newHardwareGame(t, Options{}, edits(withHands, withAnnex)...)
	if got, want := g.Doers(0), []Doer{rh, self(officeTravel, officeCost), co}; !slices.Equal(got, want) {
		t.Errorf("elsewhere: %+v, want %+v", got, want)
	}
	if got, want := g.Doers(1), []Doer{self(3600, 8*money.MicrosPerUnit)}; !slices.Equal(got, want) {
		t.Errorf("elsewhere, the annex: %+v, want %+v", got, want)
	}
	on := newHardwareGame(t, Options{}, edits(withHands, playerOn("office"))...)
	if got, want := on.Doers(0), []Doer{self(0, 0), rh, co}; !slices.Equal(got, want) {
		t.Errorf("on site: %+v, want %+v", got, want)
	}

	g.Queue(goOnSite("annex"))
	if got, want := g.Doers(0), []Doer{rh, co}; !slices.Equal(got, want) {
		t.Errorf("a trip to the annex accepted, the office: %+v, want %+v", got, want)
	}
	if got, want := g.Doers(1), []Doer{self(3600, 0)}; !slices.Equal(got, want) {
		t.Errorf("a trip to the annex accepted, the annex: %+v, want %+v", got, want)
	}
	step(t, g, 1000)
	if got, want := g.Doers(1), []Doer{self(2600, 0)}; !slices.Equal(got, want) {
		t.Errorf("on the way to the annex: %+v, want %+v", got, want)
	}
	bare := newHardwareGame(t, Options{}, withAnnex...)
	bare.Queue(goOnSite("annex"))
	if got := bare.Doers(0); len(got) != 0 {
		t.Errorf("travelling elsewhere, no hands: %+v, want none", got)
	}
}

// A repair needing hands applies at once by the remote hands, the
// contractor or the player on site, booking the first two's cost; by the
// player from afar it books the trip at the accepting tick, applies at the
// arrival tick after arrived_on_site, and leaves the player on the site.
//
// @test-link [[rule_who_acts_on_a_repair]]
// @test-link [[api_hardware_action_entries]]
// @test-link [[specification_player_location_state]]
func TestEachDoerAppliesAtItsInstant(t *testing.T) {
	for _, c := range []struct {
		by     string
		edits  []string
		ledger []ledger.Entry
		at     int64
	}{
		{registry.DoerRemoteHands, withHands,
			[]ledger.Entry{{Tick: 0, Kind: ledger.KindRemoteHandsFee, Subject: "office", Amount: -60 * money.MicrosPerUnit}}, 0},
		{registry.DoerContractor, withHands,
			[]ledger.Entry{{Tick: 0, Kind: ledger.KindContractorFee, Subject: "office", Amount: -90 * money.MicrosPerUnit}}, 0},
		{registry.DoerSelf, playerOn("office"), nil, 0},
		{registry.DoerSelf, nil, []ledger.Entry{{Tick: 0, Kind: ledger.KindTravel, Subject: "office", Amount: -officeCost}}, officeTravel},
	} {
		g, applied := handsGame(t, c.edits...)
		g.Queue(hands("d1", c.by))
		step(t, g, officeTravel+1)
		if got := hardwareEntries(g); !slices.Equal(got, c.ledger) {
			t.Errorf("by %s, %v: ledger %+v, want %+v", c.by, c.edits, got, c.ledger)
		}
		if want := []handsApplied{{c.at, partD1}}; !slices.Equal(*applied, want) {
			t.Errorf("by %s, %v: applied %+v, want %+v", c.by, c.edits, *applied, want)
		}
		if g.PlayerSite() != 0 && c.by == registry.DoerSelf {
			t.Errorf("by self, %v: on site %d", c.edits, g.PlayerSite())
		}
	}
}

// Actions by the player from afar join one trip, applying on arrival in
// acceptance order after arrived_on_site, and a game restored mid-trip
// arrives at the same tick and applies the same.
//
// @test-link [[specification_player_location_state]]
// @test-link [[specification_hardware_state_section]]
func TestTripRestoresWithItsThen(t *testing.T) {
	g, applied := handsGame(t)
	g.Queue(goOnSite("office"))
	g.Queue(hands("d2", registry.DoerSelf))
	step(t, g, 100)
	g.Queue(hands("d1", registry.DoerSelf))
	step(t, g, 1)
	if len(hardwareEntries(g)) != 1 {
		t.Fatalf("one trip booked: %+v", hardwareEntries(g))
	}
	r := roundTrip(t, g)
	step(t, r, officeTravel-101)
	if len(*applied) != 0 {
		t.Fatalf("applied before the arrival: %+v", *applied)
	}
	step(t, r, 1)
	want := []handsApplied{{officeTravel, partD2}, {officeTravel, partD1}}
	if !slices.Equal(*applied, want) {
		t.Errorf("applied %+v, want %+v", *applied, want)
	}
	if got := arrivals(r); !slices.Equal(got, []int64{officeTravel}) {
		t.Errorf("arrivals %v", got)
	}
	roundTrip(t, r)
}

// The player's reach reads the location: with the office's only line
// failed, the app server is out of reach from elsewhere and in reach once
// the player has arrived.
//
// @test-link [[specification_site_reachability]]
// @test-link [[rule_player_reaches_site_box]]
func TestReachFollowsTheLocation(t *testing.T) {
	g := newHardwareGame(t, Options{})
	eventGame(g).FailPart(partLine1)
	if g.PlayerReaches(boxApp) {
		t.Fatal("the office's line failed: the app server reached from elsewhere")
	}
	g.Queue(goOnSite("office"))
	step(t, g, officeTravel+1)
	if !g.PlayerReaches(boxApp) {
		t.Error("on site: the app server not reached")
	}
}
