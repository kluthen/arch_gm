package sim

import (
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// withSpares puts two 4 TB disks and a power supply on the office's shelf.
var withSpares = []string{
	"        - {id: line1, model: isp-pro}\n",
	"        - {id: line1, model: isp-pro}\n      spares: {hdd-4tb-nas: 2, psu-550w: 1}\n",
}

// The fixture's three days of a disk's lead time, in ticks.
const diskLead int64 = 3 * 86400

func modelParams(model string, more registry.Block) registry.Block {
	p := registry.Block{registry.ParamModel: {Type: registry.Identifier, Text: model}}
	for k, v := range more {
		p[k] = v
	}
	return p
}

func by(doer string) registry.Block {
	return registry.Block{registry.ParamBy: {Type: registry.Enum, Text: doer}}
}

func orderPart(site, model string, count int64) Action {
	return Action{Kind: "order_part", Target: site,
		Params: modelParams(model, registry.Block{registry.ParamCount: {Type: registry.Integer, Int: count}})}
}

func swapPart(part, model, doer string) Action {
	return Action{Kind: "swap_part", Target: part, Params: modelParams(model, by(doer))}
}

func installPart(target, model, doer string) Action {
	p := modelParams(model, nil)
	if doer != "" {
		p = modelParams(model, by(doer))
	}
	return Action{Kind: "install_part", Target: target, Params: p}
}

// An order of two disks at 110.00 with a 3-day lead time books 220.00 at
// once and adds two spares three days later with parts_delivered; its
// parts count against the limit from the order on; a game restored with the
// order in transit delivers it at the same tick.
//
// @test-link [[rule_order_part_action]]
// @test-link [[specification_spares_and_orders_state]]
// @test-link [[rule_hardware_notice_kinds]]
func TestOrderDeliversAfterItsLeadTime(t *testing.T) {
	g := newHardwareGame(t, Options{WithoutFailureDraws: true})
	g.Queue(orderPart("office", "hdd-4tb-nas", 2))
	step(t, g, 1)
	var bought []ledger.Entry
	for _, e := range entriesAt(g, 0) {
		if e.Kind == ledger.KindHardwarePurchase {
			bought = append(bought, e)
		}
	}
	if len(bought) != 1 || bought[0].Amount != -220*money.MicrosPerUnit || bought[0].Subject != "hdd-4tb-nas" {
		t.Fatalf("purchases %+v, want one of 220.00", bought)
	}
	if g.Stock(0, "hdd-4tb-nas") != 2 || g.Spares(0, "hdd-4tb-nas") != 0 {
		t.Fatalf("stock %d, spares %d", g.Stock(0, "hdd-4tb-nas"), g.Spares(0, "hdd-4tb-nas"))
	}
	r := roundTrip(t, g)
	runTo(t, r, diskLead)
	if r.Spares(0, "hdd-4tb-nas") != 0 {
		t.Fatal("delivered before its lead time")
	}
	r.TakeNotices()
	step(t, r, 1)
	got := noticesOf(r.TakeNotices(), NoticePartsDelivered)
	if len(got) != 1 || got[0].Tick != diskLead || field(got[0], "site") != "office" || field(got[0], "count") != "2" ||
		field(got[0], "model") != "hdd-4tb-nas" || field(got[0], "model_label") != "4 TB NAS hard drive" {
		t.Fatalf("parts_delivered %+v", got)
	}
	if r.Spares(0, "hdd-4tb-nas") != 2 || r.Stock(0, "hdd-4tb-nas") != 2 {
		t.Errorf("after the delivery: spares %d, stock %d", r.Spares(0, "hdd-4tb-nas"), r.Stock(0, "hdd-4tb-nas"))
	}
	roundTrip(t, r)
}

// A swap by each doer applies at the instant MS §9.2 gives and books its
// cost: the remote hands and the contractor at once at theirs, the player
// on site at once for nothing, the player from afar on arrival, the trip
// booked, staying on site after. The spare leaves the shelf; the disk is a
// new generation installed then, its array degraded until a rebuild.
//
// @test-link [[rule_swap_part_action]]
// @test-link [[rule_who_acts_on_a_repair]]
// @test-link [[api_hardware_action_entries]]
// @test-link [[rule_hardware_notice_kinds]]
func TestSwapByEachDoer(t *testing.T) {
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
		g := newHardwareGame(t, Options{WithoutFailureDraws: true}, edits(withSpares, c.edits)...)
		g.Queue(swapPart("d1", "hdd-4tb-nas", c.by))
		if g.Spares(0, "hdd-4tb-nas") != 1 {
			t.Errorf("by %s: the accepted swap holds no spare", c.by)
		}
		step(t, g, officeTravel+1)
		if got := hardwareEntries(g); !slices.Equal(got, c.ledger) {
			t.Errorf("by %s, %v: ledger %+v, want %+v", c.by, c.edits, got, c.ledger)
		}
		d1 := g.Parts()[partD1]
		if d1.Generation != 1 || d1.Installed != c.at || g.hardware.Orders().SpareCount(0, 0) != 1 {
			t.Errorf("by %s: d1 %+v, spares %d", c.by, d1, g.hardware.Orders().SpareCount(0, 0))
		}
		if s := g.ArrayState(boxApp); s != ArrayDegraded {
			t.Errorf("by %s: the array %s, want degraded", c.by, s)
		}
		n := noticesOf(g.TakeNotices(), NoticePartSwapped)
		if len(n) != 1 || n[0].Tick != c.at || field(n[0], "by") != c.by || field(n[0], "part") != "d1" ||
			field(n[0], "part_label") != "Disk d1 of App server" || field(n[0], "box") != "app" ||
			field(n[0], "model_label") != "4 TB NAS hard drive" {
			t.Errorf("by %s: part_swapped %+v", c.by, n)
		}
		if c.by == registry.DoerSelf && g.PlayerSite() != 0 {
			t.Errorf("by self, %v: on site %d", c.edits, g.PlayerSite())
		}
	}
}

// Swapping the only failed power supply of a down box boots it.
//
// @test-link [[rule_swap_part_action]]
func TestPowerSupplySwapBootsTheBox(t *testing.T) {
	g := newHardwareGame(t, Options{WithoutFailureDraws: true}, edits(withSpares, playerOn("office"))...)
	fail(t, g, "p1")
	if g.BoxState(boxApp) != registry.BoxDown {
		t.Fatalf("the app server %v with its power supply failed", g.BoxState(boxApp))
	}
	g.Queue(swapPart("p1", "psu-550w", registry.DoerSelf))
	step(t, g, 1)
	if g.BoxState(boxApp) != registry.BoxRestarting {
		t.Errorf("after the swap: %v, want restarting", g.BoxState(boxApp))
	}
}

// install_part puts a spare power supply into the box's free bay, as
// part-1, and the box then serves when either fails alone; a spare switch
// goes on the site as part-2. The places taken, nothing more fits.
//
// @test-link [[rule_install_part_action]]
// @test-link [[specification_spares_and_orders_state]]
func TestInstallSpares(t *testing.T) {
	spares := []string{
		"        - {id: line1, model: isp-pro}\n",
		"        - {id: line1, model: isp-pro}\n      spares: {psu-550w: 1, switch-8p: 2}\n",
	}
	g := newHardwareGame(t, Options{WithoutFailureDraws: true}, edits(withNetworkModels, spares, playerOn("office"))...)
	if g.Free(registry.TargetBox, boxApp, kindPSU) != 1 || g.Free(registry.TargetSite, 0, kindSwitch) != 2 {
		t.Fatalf("free: %d bays, %d switch places", g.Free(registry.TargetBox, boxApp, kindPSU), g.Free(registry.TargetSite, 0, kindSwitch))
	}
	g.Queue(installPart("app", "psu-550w", registry.DoerSelf))
	g.Queue(installPart("office", "switch-8p", registry.DoerSelf))
	step(t, g, 1)
	parts := g.Parts()
	if len(parts) != 6 || parts[4].ID != "part-1" || parts[4].Kind != kindPSU || parts[5].ID != "part-2" || parts[5].Kind != kindSwitch {
		t.Fatalf("parts %+v", parts[4:])
	}
	n := noticesOf(g.TakeNotices(), NoticePartInstalled)
	if len(n) != 2 || field(n[0], "part_label") != "Power supply part-1 of App server" || field(n[0], "box") != "app" ||
		field(n[1], "part_label") != "Switch part-2 at The office" || field(n[1], "site") != "office" {
		t.Errorf("part_installed %+v", n)
	}
	if g.Free(registry.TargetBox, boxApp, kindPSU) != 0 || g.Free(registry.TargetSite, 0, kindSwitch) != 1 {
		t.Errorf("free after: %d bays, %d switch places", g.Free(registry.TargetBox, boxApp, kindPSU), g.Free(registry.TargetSite, 0, kindSwitch))
	}
	fail(t, g, "p1")
	if g.BoxState(boxApp) != registry.BoxUp {
		t.Errorf("p1 failed with a second power supply: %v", g.BoxState(boxApp))
	}
	roundTrip(t, g)
}

// A part installed in play takes part-<n>, the smallest n no box, segment,
// part or site has.
//
// @test-link [[rule_install_part_action]]
// @test-link [[specification_spares_and_orders_state]]
func TestNewPartIDSkipsTakenIDs(t *testing.T) {
	g := newHardwareGame(t, Options{}, "{id: line1, model: isp-pro}", "{id: part-1, model: isp-pro}",
		"    - id: bakeries\n", "    - id: part-2\n", "{from: bakeries, to: app}", "{from: part-2, to: app}")
	if id := g.hardware.Orders().NewPartID(); id != "part-3" {
		t.Errorf("new part id %s, want part-3", id)
	}
}

// A line subscribed in play is installed by its provider after its lead
// time, as part-<n>, with line_installed; it pays the shop's price on the
// day it was subscribed, a catalogue_change after leaving it as it is and
// one before giving the new price; its first service_fee is on the first
// 1st after its installation, none before, and its upcoming row starts on
// that 1st.
//
// @test-link [[rule_install_part_action]]
// @test-link [[rule_hardware_ledger_entry_kinds]]
// @test-link [[specification_spares_and_orders_state]]
// @test-link [[rule_cash_timing_in_view]]
func TestLineSubscribedPaysFromTheFirstAfterItsInstallation(t *testing.T) {
	g := newHardwareGame(t, Options{WithoutFailureDraws: true}, edits(withAnnex, []string{
		`end:   "2027-02-15T00:00:00Z"`, `end:   "2027-03-15T00:00:00Z"`,
		fixtureEvents, `events:
  - id: price-rise
    kind: catalogue_change
    timing: {at: "2027-01-20T00:00:00Z"}
    params: {model: isp-pro, price: "55.00"}
    expect: unnoticed
`})...)
	jan10, jan25 := tickOf(t, g, "2027-01-10T00:00:00Z"), tickOf(t, g, "2027-01-25T00:00:00Z")
	feb1, mar1 := tickOf(t, g, "2027-02-01T00:00:00Z"), tickOf(t, g, "2027-03-01T00:00:00Z")
	const lead = 10 * 86400
	runTo(t, g, jan10)
	g.Queue(installPart("office", "isp-pro", ""))
	step(t, g, 1)
	if got := hardwareEntries(g); len(got) != 0 {
		t.Errorf("a subscription booked %+v", got)
	}
	runTo(t, g, jan25)
	g.Queue(installPart("annex", "isp-pro", ""))
	step(t, g, 1)
	if n := len(g.Parts()); n != 6 {
		t.Fatalf("%d parts, want the office's new line installed", n)
	}
	installed := g.Parts()[5]
	if installed.ID != "part-1" || installed.Installed != jan10+lead {
		t.Errorf("the office's new line %+v", installed)
	}
	at := func(tick int64, subject, label string, units int64) ledger.Upcoming {
		return ledger.Upcoming{Tick: tick, Kind: ledger.KindServiceFee, Subject: subject, Label: label, Amount: -money.Amount(units) * money.MicrosPerUnit}
	}
	office, annex := "Pro internet line, The office", "Pro internet line, The annex"
	want := []ledger.Upcoming{at(feb1, "line1", office, 70), at(feb1, "line2", annex, 70), at(feb1, "part-1", office, 70)}
	if rows := serviceFeeRows(g); !slices.Equal(rows, want) {
		t.Errorf("upcoming on 01-25:\n got %+v\nwant %+v", rows, want)
	}
	g.TakeNotices()
	runTo(t, g, jan25+lead+1)
	n := noticesOf(g.TakeNotices(), NoticeLineInstalled)
	if len(n) != 1 || n[0].Tick != jan25+lead || field(n[0], "part") != "part-2" || field(n[0], "site") != "annex" ||
		field(n[0], "part_label") != "Internet line part-2 at The annex" {
		t.Errorf("line_installed %+v", n)
	}
	r := roundTrip(t, g)
	want = []ledger.Upcoming{at(mar1, "line1", office, 70), at(mar1, "line2", annex, 70), at(mar1, "part-1", office, 70),
		at(mar1, "part-2", annex, 55)}
	runTo(t, r, feb1+10*86400)
	if rows := serviceFeeRows(r); !slices.Equal(rows, want) {
		t.Errorf("upcoming on 02-11:\n got %+v\nwant %+v", rows, want)
	}
	runTo(t, r, mar1+1)
	fees := func(tick int64) []string {
		var out []string
		for _, e := range entriesAt(r, tick) {
			if e.Kind == ledger.KindServiceFee {
				out = append(out, e.Subject+" "+e.Description+" "+(-e.Amount).Display())
			}
		}
		return out
	}
	if got, want := fees(feb1), []string{"line1 " + office + " 70.00", "line2 " + annex + " 70.00", "part-1 " + office + " 70.00"}; !slices.Equal(got, want) {
		t.Errorf("fees on 02-01 %v, want %v", got, want)
	}
	if got, want := fees(mar1), []string{"line1 " + office + " 70.00", "line2 " + annex + " 70.00", "part-1 " + office + " 70.00",
		"part-2 " + annex + " 55.00"}; !slices.Equal(got, want) {
		t.Errorf("fees on 03-01 %v, want %v", got, want)
	}
}

// While a swap by the player waits for their arrival, its spare is held
// and the part awaits; an install waiting takes its place.
//
// @test-link [[rule_swap_part_action]]
// @test-link [[specification_player_location_state]]
func TestActionsOnArrivalHoldTheirSpareAndPlace(t *testing.T) {
	g := newHardwareGame(t, Options{WithoutFailureDraws: true}, withSpares...)
	g.Queue(swapPart("d1", "hdd-4tb-nas", registry.DoerSelf))
	g.Queue(installPart("app", "psu-550w", registry.DoerSelf))
	step(t, g, 1)
	if g.Spares(0, "hdd-4tb-nas") != 1 || g.Spares(0, "psu-550w") != 0 || g.hardware.Orders().SpareCount(0, 0) != 2 {
		t.Errorf("spares held: disks %d, power supplies %d", g.Spares(0, "hdd-4tb-nas"), g.Spares(0, "psu-550w"))
	}
	if !g.Awaiting(registry.TargetPart, partD1) || g.Awaiting(registry.TargetPart, partD2) ||
		g.Free(registry.TargetBox, boxApp, kindPSU) != 0 {
		t.Error("the swap and the install not awaiting the arrival")
	}
	r := roundTrip(t, g)
	runTo(t, r, officeTravel+1)
	if r.Parts()[partD1].Generation != 1 || len(r.Parts()) != 5 || r.Awaiting(registry.TargetPart, partD1) {
		t.Errorf("after the arrival: %+v", r.Parts())
	}
}
