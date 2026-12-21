package sim

import (
	"fmt"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/rng"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// The boxes of hardwareFixture: the app server on the office, called by
// the segment, and the database it calls, in the cloud.
const (
	boxApp = 0
	boxDB  = 1
)

// officeParts is the text of the office's parts in hardwareFixture.
const officeParts = "      parts:\n        - {id: line1, model: isp-pro}\n"

// withNetworkModels makes a switch and a UPS available to hardwareFixture's
// sites.
var withNetworkModels = []string{
	"    - {use: isp-pro}\n", "    - {use: isp-pro}\n    - {use: switch-8p}\n    - {use: ups-1500va}\n",
}

// officeWith gives the office the parts listed, ids and models in pairs,
// in place of its line.
func officeWith(parts ...string) []string {
	text := ""
	if len(parts) > 0 {
		text = "      parts:\n"
		for k := 0; k+1 < len(parts); k += 2 {
			text += "        - {id: " + parts[k] + ", model: " + parts[k+1] + "}\n"
		}
	}
	return edits(withNetworkModels, []string{officeParts, text})
}

// annexWith adds a second site, the annex, of the kind, with the parts
// listed, ids and models in pairs.
func annexWith(kind string, parts ...string) []string {
	text := "    - id: annex\n      kind: " + kind + "\n      label: \"The annex\"\n      utc_offset: \"+01:00\"\n" +
		"      travel: {time: 1h, cost: \"8.00\"}\n"
	if len(parts) > 0 {
		text += "      parts:\n"
		for k := 0; k+1 < len(parts); k += 2 {
			text += "        - {id: " + parts[k] + ", model: " + parts[k+1] + "}\n"
		}
	}
	return []string{"\narchitecture:\n", text + "\narchitecture:\n"}
}

// withAnnex adds a second office, the annex, with its own line, line2.
var withAnnex = annexWith("office", "line2", "isp-pro")

// dbOn puts the database on a site, with its own disk and power supply.
func dbOn(site string) []string {
	return []string{
		"    - {id: db,  kind: database, label: \"Database\",   size: db-1}\n",
		`    - id: db
      kind: database
      label: "Database"
      size: db-1
      site: ` + site + `
      hardware:
        array:
          level: single
          disks:
            - {id: d3, model: hdd-4tb-nas}
        psus: [{id: p2, model: psu-550w}]
`,
	}
}

// playerOn puts the player on a site.
func playerOn(site string) []string {
	return []string{"hardware:\n  models:\n", "hardware:\n  player_at: " + site + "\n  models:\n"}
}

func edits(groups ...[]string) []string {
	var out []string
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}

// fail fails the part of that id through the registry surface.
func fail(t *testing.T, g *Game, id string) {
	t.Helper()
	if !eventGame(g).FailPart(part(t, g, id)) {
		t.Fatalf("part %s: already failed", id)
	}
}

// outage starts a network outage at site k for d through the registry
// surface.
func outage(g *Game, k int, d time.Duration) bool {
	return eventGame(g).StartOutage(k, registry.DurationRange{From: d, To: d})
}

// internal(S) and online(S) over every combination of the site's kind,
// its power, its switches, its lines and an outage, on the annex, which no
// request crosses (a site they cross is refused without a line): a switch
// or a line
// works when it has not failed and is powered, an office's on battery
// too, a shared site's landlord gear only on mains power; internal(S)
// holds with no switch or a working one; online(S) with internal(S), a
// working line and no outage.
//
// @test-link [[specification_site_reachability]]
// @test-link [[rule_site_box_serves_when_reachable]]
// @test-link [[rule_site_power_and_ups]]
func TestInternalAndOnlineOverEveryCombination(t *testing.T) {
	// A site's gear: its parts, and which of them fail.
	type gear struct {
		name  string
		parts []string
		fails []string
		works bool // one of them works when powered
		none  bool
	}
	switches := []gear{
		{name: "no switch", none: true},
		{name: "a switch", parts: []string{"sw1", "switch-8p"}, works: true},
		{name: "a failed switch", parts: []string{"sw1", "switch-8p"}, fails: []string{"sw1"}},
		{name: "two switches, one failed", parts: []string{"sw1", "switch-8p", "sw2", "switch-8p"}, fails: []string{"sw1"}, works: true},
		{name: "two failed switches", parts: []string{"sw1", "switch-8p", "sw2", "switch-8p"}, fails: []string{"sw1", "sw2"}},
	}
	lines := []gear{
		{name: "no line", none: true},
		{name: "a line", parts: []string{"line2", "isp-pro"}, works: true},
		{name: "a failed line", parts: []string{"line2", "isp-pro"}, fails: []string{"line2"}},
		{name: "two lines, one failed", parts: []string{"line2", "isp-pro", "line3", "isp-pro"}, fails: []string{"line2"}, works: true},
	}
	for _, kind := range []string{"office", "shared"} {
		for _, sw := range switches {
			for _, ln := range lines {
				for _, power := range []powerState{powerOn, powerBattery, powerOff} {
					for _, out := range []bool{false, true} {
						name := fmt.Sprintf("%s, %s, %s, power %d, outage %v", kind, sw.name, ln.name, power, out)
						t.Run(name, func(t *testing.T) {
							parts := append(append([]string{}, sw.parts...), ln.parts...)
							g := newHardwareGame(t, Options{WithoutFailureDraws: true}, edits(withNetworkModels, annexWith(kind, parts...))...)
							for _, id := range append(append([]string{}, sw.fails...), ln.fails...) {
								g.forcePartFailed(part(t, g, id), true)
							}
							g.forceSitePower(1, power)
							if out {
								g.forceSiteOutageEnd(1, g.tick+600)
							}
							gearOn := power == powerOn || power == powerBattery && kind == "office"
							wantInternal := sw.none || sw.works && gearOn
							wantOnline := wantInternal && ln.works && gearOn && !out
							if g.hardware.Reach().Internal(1) != wantInternal || g.hardware.Reach().Online(1) != wantOnline {
								t.Errorf("internal %v, online %v; want %v, %v", g.hardware.Reach().Internal(1), g.hardware.Reach().Online(1), wantInternal, wantOnline)
							}
						})
					}
				}
			}
		}
	}
}

// With the office's only line failed, the segments no longer reach the
// server: it fails every request, its cause unreachable, through the flow
// unchanged; once the line is restored it serves again.
//
// @test-link [[rule_site_box_serves_when_reachable]]
// @test-link [[rule_down_box_fails_every_request]]
// @test-link [[specification_site_reachability]]
// @test-link [[specification_box_cause]]
// @test-link [[rule_omniscient_box_cause]]
func TestAFailedLineFailsEveryRequestOfTheSegments(t *testing.T) {
	g := newHardwareGame(t, Options{WithoutFailureDraws: true})
	step(t, g, 10*3600) // 11:00 local, Monday
	if o := g.traffic.Outputs()[0]; !o.Exposure || o.ErrorRate != 0 || !o.Boxes[0].Serves {
		t.Fatalf("with the line: exposure %v, error rate %v, server serves %v; want traffic, no error", o.Exposure, o.ErrorRate, o.Boxes[0].Serves)
	}
	fail(t, g, "line1")
	if g.BoxState(boxApp) != registry.BoxUp || g.BoxCause(boxApp) != causeUnreachable {
		t.Fatalf("line failed: server %v, cause %q; want up, unreachable", g.BoxState(boxApp), g.BoxCause(boxApp))
	}
	step(t, g, 1)
	if o := g.traffic.Outputs()[0]; !o.Exposure || o.Apdex != 0 || o.ErrorRate != 1 || o.Boxes[0].Serves || o.Boxes[0].Admitted != 0 {
		t.Fatalf("line failed: apdex %v, error rate %v, server serves %v, admits %v; want 0, 1, no, 0", o.Apdex, o.ErrorRate, o.Boxes[0].Serves, o.Boxes[0].Admitted)
	}
	eventGame(g).RestorePart(part(t, g, "line1"))
	step(t, g, 1)
	if o := g.traffic.Outputs()[0]; o.ErrorRate != 0 || !o.Boxes[0].Serves || g.BoxCause(boxApp) != "" {
		t.Errorf("line restored: error rate %v, serves %v, cause %q; want 0, yes, none", o.ErrorRate, o.Boxes[0].Serves, g.BoxCause(boxApp))
	}
}

// A site with no line at all fails every request of a segment reaching
// it. The loader refuses such a scenario, so the office loses its line in
// the state: moved to the annex.
//
// @test-link [[rule_site_box_serves_when_reachable]]
// @test-link [[rule_down_box_fails_every_request]]
func TestASiteWithNoLineFailsEveryRequest(t *testing.T) {
	g := newHardwareGame(t, Options{WithoutFailureDraws: true}, withAnnex...)
	g.forcePartAt(part(t, g, "line1"), 1)
	g.afterSite(0)
	step(t, g, 10*3600)
	if o := g.traffic.Outputs()[0]; !o.Exposure || o.ErrorRate != 1 || o.Boxes[0].Serves || g.BoxCause(boxApp) != causeUnreachable {
		t.Errorf("no line: error rate %v, serves %v, cause %q; want 1, no, unreachable", o.ErrorRate, o.Boxes[0].Serves, g.BoxCause(boxApp))
	}
}

// A box on the same site as its caller needs internal(S) only: with the
// office's line failed the database beside the server still serves it;
// with its only switch failed, it does not.
//
// @test-link [[rule_site_box_serves_when_reachable]]
// @test-link [[specification_site_reachability]]
// @test-link [[specification_box_cause]]
func TestABoxOnTheSameSiteNeedsInternal(t *testing.T) {
	g := powerGame(t, edits(officeWith("line1", "isp-pro", "sw1", "switch-8p"), dbOn("office"))...)
	fail(t, g, "line1")
	if g.boxlife.Serves(boxApp) || !g.boxlife.Serves(boxDB) || g.BoxCause(boxDB) != "" {
		t.Fatalf("line failed: server serves %v, database %v (cause %q); want no, yes", g.boxlife.Serves(boxApp), g.boxlife.Serves(boxDB), g.BoxCause(boxDB))
	}
	fail(t, g, "sw1")
	if g.boxlife.Serves(boxDB) || g.BoxCause(boxDB) != causeUnreachable {
		t.Errorf("switch failed: database serves %v, cause %q; want no, unreachable", g.boxlife.Serves(boxDB), g.BoxCause(boxDB))
	}
}

// A box on another site needs its own site online, only the callee's site
// checked: the database on the annex fails when the annex's line does,
// and still serves with the office's failed, the server before it then
// unreached itself.
//
// @test-link [[rule_site_box_serves_when_reachable]]
// @test-link [[specification_site_reachability]]
func TestABoxOnAnotherSiteNeedsItsOwnSiteOnline(t *testing.T) {
	for _, c := range []struct {
		line          string
		server, store bool
	}{{"line1", false, true}, {"line2", true, false}} {
		g := powerGame(t, edits(withAnnex, dbOn("annex"))...)
		if !g.boxlife.Serves(boxApp) || !g.boxlife.Serves(boxDB) {
			t.Fatalf("both online: server %v, database %v; want both serving", g.boxlife.Serves(boxApp), g.boxlife.Serves(boxDB))
		}
		fail(t, g, c.line)
		if g.boxlife.Serves(boxApp) != c.server || g.boxlife.Serves(boxDB) != c.store {
			t.Errorf("%s failed: server serves %v, database %v; want %v, %v", c.line, g.boxlife.Serves(boxApp), g.boxlife.Serves(boxDB), c.server, c.store)
		}
		if !c.store && g.BoxCause(boxDB) != causeUnreachable {
			t.Errorf("%s failed: database cause %q, want unreachable", c.line, g.BoxCause(boxDB))
		}
	}
}

// A cloud box serves whenever it is up: called by a site box on a site cut
// off, it keeps serving, has no cause, being no site box, and the player
// reaches it.
//
// @test-link [[rule_site_box_serves_when_reachable]]
// @test-link [[specification_site_reachability]]
// @test-link [[specification_box_cause]]
func TestACloudBoxCalledFromASite(t *testing.T) {
	g := powerGame(t)
	fail(t, g, "line1")
	if !g.boxlife.Serves(boxDB) || g.BoxCause(boxDB) != "" || !g.PlayerReaches(boxDB) {
		t.Errorf("office offline: cloud database serves %v, cause %q, player reaches %v; want yes, none, yes",
			g.boxlife.Serves(boxDB), g.BoxCause(boxDB), g.PlayerReaches(boxDB))
	}
}

// A cloud box called by a box on a site cut off keeps serving: the flow
// is given it serving, and its minute counts its ticks up. (The engine's
// topology has every journey start at the server, so the database has no
// other caller whose journeys it could keep serving.)
//
// @test-link [[rule_site_box_serves_when_reachable]]
// @test-link [[specification_site_reachability]]
// @test-link [[entity_flow_minute_integrals]]
func TestACloudBoxKeepsServingWhenItsCallerIsCutOff(t *testing.T) {
	g := powerGame(t)
	fail(t, g, "line1")
	step(t, g, 1)
	if !g.traffic.Input().Boxes[g.traffic.BoxIndex(boxDB)].Serves || g.traffic.Input().Boxes[g.traffic.BoxIndex(boxApp)].Serves || g.fleet.BoxMinute(boxDB).Up != 1 {
		t.Errorf("office offline: database serves %v, server %v, database up ticks %d; want yes, no, 1",
			g.traffic.Input().Boxes[g.traffic.BoxIndex(boxDB)].Serves, g.traffic.Input().Boxes[g.traffic.BoxIndex(boxApp)].Serves, g.fleet.BoxMinute(boxDB).Up)
	}
}

// A network outage leaves the site's boxes running and unreachable from
// outside until it ends, a box beside them still reaching them; an
// outage during an outage moves the end only when later.
//
// @test-link [[rule_network_outage_event]]
// @test-link [[specification_site_power_state]]
// @test-link [[rule_box_changes_unannounced]]
func TestANetworkOutage(t *testing.T) {
	g := powerGame(t, dbOn("office")...)
	start := g.tick
	g.TakeNotices()
	if !outage(g, 0, 30*time.Minute) {
		t.Fatal("an outage with none in progress: no effect")
	}
	if siteNowOf(g, 0).outageEnd != start+1800 || g.hardware.Next() != start+1800 {
		t.Fatalf("outage: ends %d, next %d; want %d", siteNowOf(g, 0).outageEnd, g.hardware.Next(), start+1800)
	}
	if g.BoxState(boxApp) != registry.BoxUp || g.boxlife.Serves(boxApp) || !g.boxlife.Serves(boxDB) || g.BoxCause(boxApp) != causeUnreachable {
		t.Fatalf("during: server %v serving %v (cause %q), database serving %v; want up, unreachable, database serving",
			g.BoxState(boxApp), g.boxlife.Serves(boxApp), g.BoxCause(boxApp), g.boxlife.Serves(boxDB))
	}
	if outage(g, 0, 10*time.Minute) || siteNowOf(g, 0).outageEnd != start+1800 {
		t.Errorf("a shorter outage during: effect, or end moved to %d", siteNowOf(g, 0).outageEnd)
	}
	step(t, g, 600)
	if !outage(g, 0, 40*time.Minute) || siteNowOf(g, 0).outageEnd != start+600+2400 {
		t.Fatalf("a later outage during: end %d, want %d", siteNowOf(g, 0).outageEnd, start+600+2400)
	}
	step(t, g, 2400)
	if g.boxlife.Serves(boxApp) {
		t.Fatal("at the end, before its instant applies: the server serves")
	}
	step(t, g, 1)
	if s := siteNowOf(g, 0); s.outageEnd != -1 || !g.boxlife.Serves(boxApp) || g.BoxCause(boxApp) != "" {
		t.Errorf("after: outage end %d, server serving %v, cause %q; want none, serving, none", s.outageEnd, g.boxlife.Serves(boxApp), g.BoxCause(boxApp))
	}
	if n := g.TakeNotices(); len(n) != 0 {
		t.Errorf("notices %+v, want none", n)
	}
}

// An outage's drawn duration is in whole seconds within {from, to}, both
// ends included, on power:<event id>:<n>.
//
// @test-link [[rule_network_outage_event]]
// @test-link [[rule_seeded_random_streams]]
func TestAnOutagesDrawnDuration(t *testing.T) {
	g := powerGame(t)
	e := eventGame(g).(*entryGame)
	e.origin = eventOrigin{index: 0, sub: 2}
	start := g.tick
	if !e.StartOutage(0, registry.DurationRange{From: 10 * time.Minute, To: 2 * time.Hour}) {
		t.Fatal("no effect")
	}
	want := rng.New(uint64(g.sc.Seed), "power:"+OccurrenceID(g.schedule.events[0].id, 3)).Between(600, 7200)
	if d := siteNowOf(g, 0).outageEnd - start; d != want || d < 600 || d > 7200 {
		t.Errorf("drawn %d s, want %d in [600, 7200]", d, want)
	}
}

// On shared premises on battery the landlord's line is off: the player's
// boxes run but the segments do not reach them; with no switch, a box
// beside them still does. An office on battery stays online.
//
// @test-link [[rule_site_power_and_ups]]
// @test-link [[rule_site_box_serves_when_reachable]]
func TestACutOnSharedPremisesLeavesTheBoxesUnreachable(t *testing.T) {
	for _, kind := range []string{"office", "shared"} {
		ed := edits(withUPS, dbOn("office"))
		if kind == "shared" {
			ed = append(ed, shared...)
		}
		g := powerGame(t, ed...)
		cut(g, 30*time.Minute)
		up := g.BoxState(boxApp) == registry.BoxUp && g.BoxState(boxDB) == registry.BoxUp
		if !up || g.boxlife.Serves(boxApp) != (kind == "office") || !g.boxlife.Serves(boxDB) {
			t.Errorf("%s on battery: both up %v, server serves %v, database %v; want up, server serving only on an office, database serving",
				kind, up, g.boxlife.Serves(boxApp), g.boxlife.Serves(boxDB))
		}
		step(t, g, 1801)
		if !g.boxlife.Serves(boxApp) {
			t.Errorf("%s after the cut: server not serving", kind)
		}
	}
}

// The player reaches a site box on its site with internal(S), elsewhere
// with online(S), on another site T with online(S) and online(T); a cloud
// box always. An unreachable box is told apart only in the omniscient
// cause.
//
// @test-link [[rule_player_reaches_site_box]]
// @test-link [[specification_site_reachability]]
func TestThePlayerReaches(t *testing.T) {
	cases := []struct {
		name  string
		at    []string
		fails []string
		want  bool
	}{
		{"elsewhere, the office online", nil, nil, true},
		{"elsewhere, the office's line failed", nil, []string{"line1"}, false},
		{"on the office, its line failed", playerOn("office"), []string{"line1"}, true},
		{"on the office, its switch failed", playerOn("office"), []string{"sw1"}, false},
		{"on the annex, both online", playerOn("annex"), nil, true},
		{"on the annex, the office's line failed", playerOn("annex"), []string{"line1"}, false},
		{"on the annex, its own line failed", playerOn("annex"), []string{"line2"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := powerGame(t, edits(officeWith("line1", "isp-pro", "sw1", "switch-8p"), withAnnex, c.at)...)
			for _, id := range c.fails {
				fail(t, g, id)
			}
			if g.PlayerReaches(boxApp) != c.want || !g.PlayerReaches(boxDB) {
				t.Errorf("reaches the server %v, the cloud database %v; want %v, true", g.PlayerReaches(boxApp), g.PlayerReaches(boxDB), c.want)
			}
		})
	}
}

// reachPerCall puts the database on the office beside the server, and
// adds a cloud server, web, through which a second segment, the cafes,
// call the same database.
func reachPerCall() []string {
	return edits(dbOn("office"), []string{
		"    - {id: db-1,    for: database",
		"    - {id: vm-1,    for: server,   vcpu: 1, ram_mb: 2048,  disk_gb: 40,   price_per_month: \"15.00\"}\n    - {id: db-1,    for: database",
		"  lines:\n    - {from: bakeries, to: app}\n",
		"    - {id: web, kind: server, label: \"Web server\", size: vm-1}\n  lines:\n    - {from: bakeries, to: app}\n" +
			"    - {from: cafes, to: web}\n    - {from: web, to: db}\n",
		"      acquisition:   {model: steady_rate, per_month: 4}\n",
		"      acquisition:   {model: steady_rate, per_month: 4}\n" + `    - id: cafes
      kind: self_serve
      label: "Cafes"
      initial_customers: 10
      price_per_month: "39.00"
      utc_offset: "+01:00"
      activity:      {model: weekly_table, weekdays: [0,0,0,0,0,0,0,0,0.3,1,1,1,0.8,1,1,1,1,1,0.3,0,0,0,0,0],
                      weekend: [0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]}
      journey:       {model: request_response, requests_per_customer_per_second: 0.5,
                      apdex_t: "500ms", timeout: "30s",
                      steps: [{box: web, cpu_ms: 40}, {box: db, cpu_ms: 4, calls: 3}]}
      satisfaction:  {model: asymmetric_stock}
      churn:         {model: linear_hazard}
      acquisition:   {model: steady_rate, per_month: 4}
`,
		"sizes: {app: [tower-1], db: [db-1]}", "sizes: {app: [tower-1], db: [db-1], web: [vm-1]}",
	})
}

// Reach is per call (MS v0.5 §7.5): with the office's line failed, the
// database on it is still reached by the server beside it and serves, the
// cafes' call to it from the cloud server fails, and the box's other class
// is served; the server, reached from outside only, does not serve.
//
// @test-link [[rule_reach_per_call]]
// @test-link [[rule_site_box_serves_when_reachable]]
func TestReachIsPerCall(t *testing.T) {
	g := powerGame(t, reachPerCall()...)
	web := boxIndex(t, g, "web")
	step(t, g, 10*3600-3600) // 11:00 local, Monday
	bakeries, cafes := g.place(market.SeamOf(&g.market).Seg(0).Journey(0).Tree()), g.place(market.SeamOf(&g.market).Seg(1).Journey(0).Tree())
	if g.traffic.Outputs()[cafes].ErrorRate != 0 || g.traffic.Outputs()[bakeries].ErrorRate != 0 {
		t.Fatalf("online: error rates %v, %v; want 0", g.traffic.Outputs()[bakeries].ErrorRate, g.traffic.Outputs()[cafes].ErrorRate)
	}
	fail(t, g, "line1")
	if !g.boxlife.Serves(boxDB) || g.boxlife.Serves(boxApp) || !g.boxlife.Serves(web) || g.BoxCause(boxDB) != "" {
		t.Fatalf("line failed: database serves %v (cause %q), server %v, web %v; want yes, no, yes",
			g.boxlife.Serves(boxDB), g.BoxCause(boxDB), g.boxlife.Serves(boxApp), g.boxlife.Serves(web))
	}
	step(t, g, 1) // the calls' reach is marked by the next tick's run
	for _, c := range []struct {
		out, k int
		want   bool
	}{{bakeries, 0, true}, {bakeries, 1, false}, {cafes, 0, false}, {cafes, 1, true}} {
		if got := g.traffic.Input().Journeys[c.out].Path[c.k].Unreached; got != c.want {
			t.Errorf("journey %d step %d: unreached %v, want %v", c.out+1, c.k+1, got, c.want)
		}
	}
	if o := g.traffic.Outputs()[cafes]; o.ErrorRate != 1 || o.Boxes[1].Admitted != 0 || !o.Boxes[1].Serves {
		t.Errorf("the cafes' call cut off: error rate %v, admitted %v at a serving database %v; want 1, 0, serving",
			o.ErrorRate, o.Boxes[1].Admitted, o.Boxes[1].Serves)
	}
	eventGame(g).RestorePart(part(t, g, "line1"))
	if !g.boxlife.Serves(boxApp) {
		t.Error("line restored: the server still cut off")
	}
	step(t, g, 1)
	if g.traffic.Input().Journeys[cafes].Path[1].Unreached {
		t.Error("line restored: the cafes' call still unreached at the next tick")
	}
}
