package sim

import (
	"fmt"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/rng"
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
								g.hw.parts[part(t, g, id)].failed = true
							}
							g.hw.sites[1].power = power
							if out {
								g.hw.sites[1].outageEnd = g.tick + 600
							}
							gearOn := power == powerOn || power == powerBattery && kind == "office"
							wantInternal := sw.none || sw.works && gearOn
							wantOnline := wantInternal && ln.works && gearOn && !out
							if g.internal(1) != wantInternal || g.online(1) != wantOnline {
								t.Errorf("internal %v, online %v; want %v, %v", g.internal(1), g.online(1), wantInternal, wantOnline)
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
	if o := g.outs[0]; !o.Exposure || o.ErrorRate != 0 || !o.Boxes[0].Serves {
		t.Fatalf("with the line: exposure %v, error rate %v, server serves %v; want traffic, no error", o.Exposure, o.ErrorRate, o.Boxes[0].Serves)
	}
	fail(t, g, "line1")
	if g.BoxState(boxApp) != registry.BoxUp || g.BoxCause(boxApp) != causeUnreachable {
		t.Fatalf("line failed: server %v, cause %q; want up, unreachable", g.BoxState(boxApp), g.BoxCause(boxApp))
	}
	step(t, g, 1)
	if o := g.outs[0]; !o.Exposure || o.Apdex != 0 || o.ErrorRate != 1 || o.Boxes[0].Serves || o.Boxes[0].Admitted != 0 {
		t.Fatalf("line failed: apdex %v, error rate %v, server serves %v, admits %v; want 0, 1, no, 0", o.Apdex, o.ErrorRate, o.Boxes[0].Serves, o.Boxes[0].Admitted)
	}
	eventGame(g).RestorePart(part(t, g, "line1"))
	step(t, g, 1)
	if o := g.outs[0]; o.ErrorRate != 0 || !o.Boxes[0].Serves || g.BoxCause(boxApp) != "" {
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
	g.hw.parts[part(t, g, "line1")].at = 1
	g.planHardware()
	step(t, g, 10*3600)
	if o := g.outs[0]; !o.Exposure || o.ErrorRate != 1 || o.Boxes[0].Serves || g.BoxCause(boxApp) != causeUnreachable {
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
	if g.serves(boxApp) || !g.serves(boxDB) || g.BoxCause(boxDB) != "" {
		t.Fatalf("line failed: server serves %v, database %v (cause %q); want no, yes", g.serves(boxApp), g.serves(boxDB), g.BoxCause(boxDB))
	}
	fail(t, g, "sw1")
	if g.serves(boxDB) || g.BoxCause(boxDB) != causeUnreachable {
		t.Errorf("switch failed: database serves %v, cause %q; want no, unreachable", g.serves(boxDB), g.BoxCause(boxDB))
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
		if !g.serves(boxApp) || !g.serves(boxDB) {
			t.Fatalf("both online: server %v, database %v; want both serving", g.serves(boxApp), g.serves(boxDB))
		}
		fail(t, g, c.line)
		if g.serves(boxApp) != c.server || g.serves(boxDB) != c.store {
			t.Errorf("%s failed: server serves %v, database %v; want %v, %v", c.line, g.serves(boxApp), g.serves(boxDB), c.server, c.store)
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
	if !g.serves(boxDB) || g.BoxCause(boxDB) != "" || !g.PlayerReaches(boxDB) {
		t.Errorf("office offline: cloud database serves %v, cause %q, player reaches %v; want yes, none, yes",
			g.serves(boxDB), g.BoxCause(boxDB), g.PlayerReaches(boxDB))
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
	if !g.in.Boxes[g.inBox[boxDB]].Serves || g.in.Boxes[g.inBox[boxApp]].Serves || g.boxMinute[boxDB].Up != 1 {
		t.Errorf("office offline: database serves %v, server %v, database up ticks %d; want yes, no, 1",
			g.in.Boxes[g.inBox[boxDB]].Serves, g.in.Boxes[g.inBox[boxApp]].Serves, g.boxMinute[boxDB].Up)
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
	if g.hw.sites[0].outageEnd != start+1800 || g.hwNext != start+1800 {
		t.Fatalf("outage: ends %d, next %d; want %d", g.hw.sites[0].outageEnd, g.hwNext, start+1800)
	}
	if g.BoxState(boxApp) != registry.BoxUp || g.serves(boxApp) || !g.serves(boxDB) || g.BoxCause(boxApp) != causeUnreachable {
		t.Fatalf("during: server %v serving %v (cause %q), database serving %v; want up, unreachable, database serving",
			g.BoxState(boxApp), g.serves(boxApp), g.BoxCause(boxApp), g.serves(boxDB))
	}
	if outage(g, 0, 10*time.Minute) || g.hw.sites[0].outageEnd != start+1800 {
		t.Errorf("a shorter outage during: effect, or end moved to %d", g.hw.sites[0].outageEnd)
	}
	step(t, g, 600)
	if !outage(g, 0, 40*time.Minute) || g.hw.sites[0].outageEnd != start+600+2400 {
		t.Fatalf("a later outage during: end %d, want %d", g.hw.sites[0].outageEnd, start+600+2400)
	}
	step(t, g, 2400)
	if g.serves(boxApp) {
		t.Fatal("at the end, before its instant applies: the server serves")
	}
	step(t, g, 1)
	if s := g.hw.sites[0]; s.outageEnd != -1 || !g.serves(boxApp) || g.BoxCause(boxApp) != "" {
		t.Errorf("after: outage end %d, server serving %v, cause %q; want none, serving, none", s.outageEnd, g.serves(boxApp), g.BoxCause(boxApp))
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
	e.origin = pushOrigin{kind: originEvent, index: 0, sub: 2}
	start := g.tick
	if !e.StartOutage(0, registry.DurationRange{From: 10 * time.Minute, To: 2 * time.Hour}) {
		t.Fatal("no effect")
	}
	want := rng.New(uint64(g.sc.Seed), "power:"+OccurrenceID(g.events[0].id, 3)).Between(600, 7200)
	if d := g.hw.sites[0].outageEnd - start; d != want || d < 600 || d > 7200 {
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
		if !up || g.serves(boxApp) != (kind == "office") || !g.serves(boxDB) {
			t.Errorf("%s on battery: both up %v, server serves %v, database %v; want up, server serving only on an office, database serving",
				kind, up, g.serves(boxApp), g.serves(boxDB))
		}
		step(t, g, 1801)
		if !g.serves(boxApp) {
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
