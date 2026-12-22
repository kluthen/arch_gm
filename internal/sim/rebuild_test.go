package sim

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/rng"
)

func rebuildArrayOn(box string) Action {
	return Action{Kind: "rebuild_array", Target: box, Params: registry.Block{}}
}

// noDraws leaves the drawn failures out, so only the tests' own fail.
var noDraws = Options{WithoutFailureDraws: true}

// act queues the player's action, applies it in the tick the game is at and gives
// the notices it emitted.
func act(t *testing.T, g *Game, a Action) []Notice {
	t.Helper()
	g.TakeNotices()
	g.Queue(a)
	step(t, g, 1)
	return g.TakeNotices()
}

// only is the one notice of ns, failing the test when there is not one.
func only(t *testing.T, ns []Notice) Notice {
	t.Helper()
	if len(ns) != 1 {
		t.Fatalf("notices %+v, want one", ns)
	}
	return ns[0]
}

// The formula's test: a 4 TB disk of URE class 14 read once gives about
// 27%, the three disks a four-disk RAID 5 reads about 62%; a rebuild onto
// a 4,000 GB disk at 150 MB/s lasts about 7.4 hours.
//
// @test-link [[rule_rebuild_window]]
func TestUREProbabilityAndRebuildTime(t *testing.T) {
	for _, c := range []struct {
		gb   int64
		want float64
	}{{4000, 1 - math.Exp(-0.32)}, {12000, 1 - math.Exp(-0.96)}} {
		if got := ureProbability(c.gb, 14); math.Abs(got-c.want) > 1e-12 {
			t.Errorf("p(%d GB, class 14) = %v, want %v", c.gb, got, c.want)
		}
	}
	if p := ureProbability(4000, 14); math.Round(p*100) != 27 {
		t.Errorf("4 TB at class 14: %.3f, want about 27%%", p)
	}
	if p := ureProbability(12000, 14); math.Round(p*100) != 62 {
		t.Errorf("a 4-disk RAID 5: %.3f, want about 62%%", p)
	}
	if s := rebuildSeconds(4000, 150); s != 26667 || math.Round(float64(s)/360)/10 != 7.4 {
		t.Errorf("4,000 GB at 150 MB/s: %d s, want 26667, about 7.4 h", s)
	}
}

// degradedAndSwapped fails d1 and swaps a new disk in its slot: the array
// waits for a rebuild.
func degradedAndSwapped(t *testing.T, g *Game) {
	t.Helper()
	eg := eventGame(g)
	eg.FailPart(partD1)
	eg.ReplacePart(partD1, "hdd-4tb-nas")
	if g.ArrayState(boxApp) != ArrayDegraded {
		t.Fatalf("swapped: array %s, want degraded", g.ArrayState(boxApp))
	}
}

// A rebuild started from afar on a reachable, powered box: rebuild_started
// with its end, the replacement's capacity over its rate; the array
// rebuilding and the box's action a rebuild to that end, the work in
// progress; one draw on rebuild:app:1 over the one disk a mirror reads.
// With no hit it ends at its end with rebuild_finished and the array ok;
// with a hit the array is lost then, not before, with unreadable_sector.
//
// @test-link [[rule_rebuild_array_action]]
// @test-link [[rule_rebuild_window]]
// @test-link [[rule_hardware_notice_kinds]]
// @test-link [[rule_array_levels_and_states]]
// @test-link [[rule_seeded_random_streams]]
func TestRebuildRunsToItsEnd(t *testing.T) {
	for _, hit := range []bool{false, true} {
		t.Run("hit "+strconv.FormatBool(hit), func(t *testing.T) {
			g := newHardwareGame(t, noDraws)
			step(t, g, 60)
			degradedAndSwapped(t, g)
			n := only(t, act(t, g, rebuildArrayOn("app")))
			end := n.Tick + rebuildSeconds(4000, 150)
			if n.Kind != NoticeRebuildStarted || field(n, "box") != "app" || field(n, "ends") != registry.InstantText(g.clock.Instant(end)) {
				t.Fatalf("started: %+v, want rebuild_started ending at tick %d", n, end)
			}
			w := g.hardware.Work().State(boxApp)
			u := rng.New(uint64(g.sc.Seed), "rebuild:app:1").Float64()
			if w.Rebuilds != 1 || w.Hit != (u < ureProbability(4000, 14)) {
				t.Errorf("the draw: %+v, u %v", w, u)
			}
			g.forceHit(boxApp, hit)
			if a, ok := g.OwnAction(boxApp); !ok || a != (OwnAction{Kind: actionRebuild, UpAt: end, Started: -1}) || !g.OwnWorkInProgress(boxApp) {
				t.Errorf("the box's action %+v %v, want a rebuild to %d", a, ok, end)
			}
			stepTo(t, g, end)
			if g.ArrayState(boxApp) != ArrayRebuilding || g.BoxState(boxApp) != registry.BoxUp || len(g.TakeNotices()) != 0 {
				t.Fatalf("before its end: array %s, box %v", g.ArrayState(boxApp), g.BoxState(boxApp))
			}
			stepTo(t, g, end+1)
			n = only(t, g.TakeNotices())
			if _, ok := g.OwnAction(boxApp); ok || g.OwnWorkInProgress(boxApp) {
				t.Error("the rebuild still in progress after its end")
			}
			if !hit {
				if n.Kind != NoticeRebuildFinished || g.ArrayState(boxApp) != ArrayOK || g.BoxState(boxApp) != registry.BoxUp {
					t.Errorf("at its end: %+v, array %s, box %v; want rebuild_finished, ok, up", n, g.ArrayState(boxApp), g.BoxState(boxApp))
				}
				return
			}
			if n.Kind != NoticeRebuildFailed || field(n, "cause") != causeUnreadableSector || n.Severity != Critical ||
				g.ArrayState(boxApp) != ArrayLost || g.BoxState(boxApp) != registry.BoxDown || g.BoxCause(boxApp) != causeArrayLost {
				t.Errorf("at its end: %+v, array %s, box %v, cause %q; want rebuild_failed unreadable_sector, lost, down, array_lost",
					n, g.ArrayState(boxApp), g.BoxState(boxApp), g.BoxCause(boxApp))
			}
		})
	}
}

// A rebuild lost to an unreadable sector loses the array, so the data
// declared on its box, as a part's failure does: data_lost by array_lost,
// then rebuild_failed, the whole data lost until a restore.
//
// @test-link [[rule_lost_array_loses_declared_data]]
// @test-link [[rule_rebuild_window]]
// @test-link [[specification_sim_site_facts]]
func TestRebuildHitLosesTheDataOnTheArray(t *testing.T) {
	g := dbGame(t)
	db := boxIndex(t, g, "db")
	step(t, g, 60)
	eg := eventGame(g)
	eg.FailPart(part(t, g, "d3"))
	eg.ReplacePart(part(t, g, "d3"), "hdd-4tb-nas")
	act(t, g, rebuildArrayOn("db"))
	a, ok := g.OwnAction(db)
	if !ok || a.Kind != actionRebuild {
		t.Fatalf("the box's action %+v %v, want a rebuild", a, ok)
	}
	g.forceHit(db, true)
	stepTo(t, g, a.UpAt)
	if s := g.LostShare("ledger"); s != 0 || g.ArrayState(db) != ArrayRebuilding {
		t.Fatalf("before its end: lost share %v, array %s", s, g.ArrayState(db))
	}
	g.TakeNotices()
	stepTo(t, g, a.UpAt+1)
	ns := g.TakeNotices()
	i, j := noticeIndex(ns, NoticeDataLost), noticeIndex(ns, NoticeRebuildFailed)
	if i < 0 || j < i || field(ns[i], "data") != "data.ledger" || field(ns[i], "cause") != "array_lost" ||
		field(ns[j], "cause") != causeUnreadableSector {
		t.Errorf("notices %+v; want data_lost of the ledger by array_lost, then rebuild_failed unreadable_sector", ns)
	}
	if s := g.LostShare("ledger"); s != 1 || g.ArrayState(db) != ArrayLost {
		t.Errorf("at its end: lost share %v, array %s; want 1, lost", s, g.ArrayState(db))
	}
}

// A four-disk RAID 5's rebuild reads the three other disks: its draw is
// made against about 62%.
//
// @test-link [[rule_rebuild_window]]
func TestRAID5RebuildReadsEveryOtherDisk(t *testing.T) {
	g := newHardwareGame(t, noDraws, "level: raid1", "level: raid5",
		"            - {id: d2, model: hdd-4tb-nas, installed: \"2025-03-01T00:00:00Z\"}\n",
		"            - {id: d2, model: hdd-4tb-nas, installed: \"2025-03-01T00:00:00Z\"}\n"+
			"            - {id: d3, model: hdd-4tb-nas}\n            - {id: d4, model: hdd-4tb-nas}\n")
	step(t, g, 60)
	degradedAndSwapped(t, g)
	act(t, g, rebuildArrayOn("app"))
	u := rng.New(uint64(g.sc.Seed), "rebuild:app:1").Float64()
	if w := g.hardware.Work().State(boxApp); !w.Rebuilding() || w.Hit != (u < ureProbability(12000, 14)) {
		t.Errorf("the draw: %+v, u %v against %v", w, u, ureProbability(12000, 14))
	}
}

// A member failing mid-rebuild beyond the tolerance loses the array, takes
// the box down and halts the rebuild at once: rebuild_failed with
// member_failed on that tick, no work of the player's left, nothing more at
// the rebuild's scheduled end.
//
// @test-link [[rule_rebuild_window]]
// @test-link [[rule_hardware_notice_kinds]]
// @test-link [[rule_rebuild_array_action]]
func TestMemberFailingMidRebuildHaltsIt(t *testing.T) {
	g := newHardwareGame(t, noDraws)
	step(t, g, 60)
	degradedAndSwapped(t, g)
	n := only(t, act(t, g, rebuildArrayOn("app")))
	end := n.Tick + rebuildSeconds(4000, 150)
	g.forceHit(boxApp, false)
	step(t, g, 3600)
	at := g.tick
	eventGame(g).FailPart(partD2)
	if g.ArrayState(boxApp) != ArrayLost || g.BoxState(boxApp) != registry.BoxDown {
		t.Fatalf("d2 failed: array %s, box %v; want lost, down", g.ArrayState(boxApp), g.BoxState(boxApp))
	}
	if n := only(t, g.TakeNotices()); n.Kind != NoticeRebuildFailed || n.Tick != at || field(n, "cause") != causeMemberFailed || n.Severity != Critical {
		t.Errorf("d2 failed: %+v, want rebuild_failed member_failed at tick %d", n, at)
	}
	if a, ok := g.OwnAction(boxApp); ok || g.OwnWorkInProgress(boxApp) {
		t.Errorf("the box's action %+v %v, want the rebuild over", a, ok)
	}
	roundTrip(t, g)
	stepTo(t, g, end+1)
	if ns := g.TakeNotices(); len(ns) != 0 {
		t.Errorf("notices after the halt: %+v", ns)
	}
}

// mirrorOf is the edit putting n disks, d1 to dn, in the app's RAID 1.
func mirrorOf(n int) []string {
	d2 := "            - {id: d2, model: hdd-4tb-nas, installed: \"2025-03-01T00:00:00Z\"}\n"
	more := d2
	for k := 3; k <= n; k++ {
		more += "            - {id: d" + strconv.Itoa(k) + ", model: hdd-4tb-nas}\n"
	}
	return []string{d2, more}
}

// The replacement failing mid-rebuild leaves the array degraded and halts
// the rebuild at once: rebuild_failed with replacement_failed on that tick,
// the box up, no work of the player's left, nothing more at the rebuild's
// scheduled end. A new swap is rebuilt as the first was.
//
// @test-link [[rule_rebuild_window]]
// @test-link [[rule_hardware_notice_kinds]]
// @test-link [[rule_rebuild_array_action]]
func TestReplacementFailingMidRebuildHaltsIt(t *testing.T) {
	g := newHardwareGame(t, noDraws)
	step(t, g, 60)
	degradedAndSwapped(t, g)
	n := only(t, act(t, g, rebuildArrayOn("app")))
	end := n.Tick + rebuildSeconds(4000, 150)
	g.forceHit(boxApp, false)
	step(t, g, 3600)
	at := g.tick
	eventGame(g).FailPart(partD1)
	if g.ArrayState(boxApp) != ArrayDegraded || g.BoxState(boxApp) != registry.BoxUp {
		t.Errorf("d1 failed: array %s, box %v; want degraded, up", g.ArrayState(boxApp), g.BoxState(boxApp))
	}
	if n := only(t, g.TakeNotices()); n.Kind != NoticeRebuildFailed || n.Tick != at || field(n, "cause") != causeReplacementFailed || n.Severity != Critical ||
		n.Text != "Rebuild of App server's array failed: the replacement disk failed, and the array is still degraded." {
		t.Errorf("d1 failed: %+v, want rebuild_failed replacement_failed at tick %d", n, at)
	}
	if a, ok := g.OwnAction(boxApp); ok || g.OwnWorkInProgress(boxApp) {
		t.Errorf("the box's action %+v %v, want the rebuild over", a, ok)
	}
	roundTrip(t, g)
	stepTo(t, g, end+1)
	if ns := g.TakeNotices(); len(ns) != 0 {
		t.Errorf("notices after the halt: %+v", ns)
	}
	eventGame(g).ReplacePart(partD1, "hdd-4tb-nas")
	n = only(t, act(t, g, rebuildArrayOn("app")))
	if n.Kind != NoticeRebuildStarted {
		t.Fatalf("rebuilding again: %+v, want rebuild_started", n)
	}
	g.forceHit(boxApp, false)
	stepTo(t, g, n.Tick+rebuildSeconds(4000, 150)+1)
	if n := only(t, g.TakeNotices()); n.Kind != NoticeRebuildFinished || g.ArrayState(boxApp) != ArrayOK {
		t.Errorf("rebuilt again: %+v, array %s; want rebuild_finished, ok", n, g.ArrayState(boxApp))
	}
}

// In a three-disk mirror, a member in sync failing mid-rebuild leaves a disk
// to copy from and the one copied onto: the rebuild runs on to its end.
//
// @test-link [[rule_rebuild_window]]
func TestSyncedMemberFailingWithinToleranceLeavesTheRebuildRunning(t *testing.T) {
	g := newHardwareGame(t, noDraws, mirrorOf(3)...)
	step(t, g, 60)
	degradedAndSwapped(t, g)
	n := only(t, act(t, g, rebuildArrayOn("app")))
	g.forceHit(boxApp, false)
	step(t, g, 3600)
	fail(t, g, "d3")
	if ns := g.TakeNotices(); len(ns) != 0 || g.ArrayState(boxApp) != ArrayRebuilding {
		t.Fatalf("d3 failed: notices %+v, array %s; want none, rebuilding", ns, g.ArrayState(boxApp))
	}
	stepTo(t, g, n.Tick+rebuildSeconds(4000, 150)+1)
	if n := only(t, g.TakeNotices()); n.Kind != NoticeRebuildFinished {
		t.Errorf("at its end: %+v, want rebuild_finished", n)
	}
}

// With two replacements copied onto at once, in a three-disk mirror, one of
// them failing halts the rebuild: the other waits for the next one.
//
// @test-link [[rule_rebuild_window]]
func TestOneOfTwoReplacementsFailingHaltsTheRebuild(t *testing.T) {
	g := newHardwareGame(t, noDraws, mirrorOf(3)...)
	step(t, g, 60)
	degradedAndSwapped(t, g)
	fail(t, g, "d3")
	eventGame(g).ReplacePart(part(t, g, "d3"), "hdd-4tb-nas")
	act(t, g, rebuildArrayOn("app"))
	g.forceHit(boxApp, false)
	step(t, g, 3600)
	fail(t, g, "d3")
	if n := only(t, g.TakeNotices()); field(n, "cause") != causeReplacementFailed || g.OwnWorkInProgress(boxApp) {
		t.Errorf("d3 failed: %+v, want rebuild_failed replacement_failed, the rebuild over", n)
	}
	if n := only(t, act(t, g, rebuildArrayOn("app"))); n.Kind != NoticeRebuildStarted {
		t.Errorf("rebuilding onto d1 alone: %+v, want rebuild_started", n)
	}
	roundTrip(t, g)
}

// A disk failing mid-rebuild on a box with declared data, by its own hidden
// failure, as in play: on that tick the data is lost and said so, the
// rebuild fails, and an alert rule on the array fires where the sensor
// covers the site.
//
// @test-link [[rule_rebuild_window]]
// @test-link [[rule_lost_array_loses_declared_data]]
// @test-link [[rule_hardware_health_sensor]]
func TestDiskFailingMidRebuildLosesTheDataAndFiresTheAlerts(t *testing.T) {
	g := dbGame(t, sensorOnOffice()...)
	db := boxIndex(t, g, "db")
	step(t, g, 60)
	eg := eventGame(g)
	eg.FailPart(part(t, g, "d3"))
	eg.ReplacePart(part(t, g, "d3"), "hdd-4tb-nas")
	act(t, g, rebuildArrayOn("db"))
	g.forceHit(db, false)
	setRule(g, "lost", "db.array>=3")
	stepAlerts(t, g, 600, false)
	if a := g.Alerts(); len(a) != 1 || a[0].State == AlertFiring || g.ArrayState(db) != ArrayRebuilding {
		t.Fatalf("rebuilding: alerts %+v, array %s", a, g.ArrayState(db))
	}
	failIn(t, g, "d4", 5)
	at := g.tick + 5
	g.TakeNotices()
	stepAlerts(t, g, 60, false)
	ns := g.TakeNotices()
	i, j := noticeIndex(ns, NoticeDataLost), noticeIndex(ns, NoticeRebuildFailed)
	if i < 0 || j < i || ns[i].Tick != at || ns[j].Tick != at || field(ns[j], "cause") != causeMemberFailed {
		t.Errorf("notices %+v; want data_lost then rebuild_failed member_failed, both at tick %d", ns, at)
	}
	if g.LostShare("ledger") != 1 || g.OwnWorkInProgress(db) {
		t.Errorf("lost share %v, work in progress %v; want 1, none", g.LostShare("ledger"), g.OwnWorkInProgress(db))
	}
	if a := g.Alerts(); len(a) != 1 || a[0].State != AlertFiring {
		t.Errorf("alerts %+v, want the array's rule firing", a)
	}
}

// rebuild_array with nothing to rebuild changes nothing: array_ok on an
// array that is fine, no_replacement on one with a failed member not
// swapped, a lost array's included; a lost array with every failed member
// swapped is reinstalled from afar, its box down cause array_lost for its
// reinstall_time, the action announced with the instant it is due up;
// then reinstall_finished, the box booting (its action a boot), then up,
// nothing more announced; no ledger entry of its own.
//
// @test-link [[rule_rebuild_array_action]]
// @test-link [[rule_lost_array_is_an_outage_only]]
// @test-link [[rule_hardware_notice_kinds]]
func TestNothingToRebuildAndReinstall(t *testing.T) {
	g := newHardwareGame(t, noDraws)
	step(t, g, 60)
	if n := only(t, act(t, g, rebuildArrayOn("app"))); n.Kind != NoticeActionFailed || field(n, "reason") != registry.ReasonArrayOK ||
		field(n, "kind") != "rebuild_array" || field(n, "target") != "app" {
		t.Errorf("an ok array: %+v, want action_failed array_ok", n)
	}
	eg := eventGame(g)
	eg.FailPart(partD1)
	if n := only(t, act(t, g, rebuildArrayOn("app"))); field(n, "reason") != registry.ReasonNoReplacement {
		t.Errorf("a failed member not swapped: %+v, want no_replacement", n)
	}
	eg.FailPart(partD2)
	eg.ReplacePart(partD1, "hdd-4tb-nas")
	if n := only(t, act(t, g, rebuildArrayOn("app"))); field(n, "reason") != registry.ReasonNoReplacement || g.OwnWorkInProgress(boxApp) {
		t.Errorf("a lost array, d2 not swapped: %+v, want no_replacement", n)
	}
	eg.ReplacePart(partD2, "hdd-4tb-nas")
	ledger := len(g.LedgerEntries(0))
	n := only(t, act(t, g, rebuildArrayOn("app")))
	end := n.Tick + clk.Seconds(g.sc.Architecture.Boxes[boxApp].Hardware.ReinstallTime)
	boot := clk.Seconds(g.fleet.BootTime(boxApp))
	upAt := registry.InstantText(g.clock.Instant(end + boot))
	if n.Kind != NoticeActionStarted || field(n, "kind") != actionReinstall || field(n, "target") != "app" || field(n, "up_at") != upAt ||
		n.Text != "Reinstall of App server started; App server is due up at "+upAt+"." {
		t.Fatalf("the reinstall: %+v, want action_started of a reinstall due up at tick %d", n, end+boot)
	}
	if a, ok := g.OwnAction(boxApp); !ok || a != (OwnAction{Kind: actionReinstall, UpAt: end, Started: -1}) ||
		g.BoxState(boxApp) != registry.BoxDown || g.BoxCause(boxApp) != causeArrayLost {
		t.Errorf("reinstalling: %+v %v, box %v cause %q", a, ok, g.BoxState(boxApp), g.BoxCause(boxApp))
	}
	r := roundTrip(t, g)
	if a, _ := r.OwnAction(boxApp); a.Kind != actionReinstall {
		t.Errorf("restored mid-reinstall: %+v", a)
	}
	stepTo(t, g, end+1)
	if n := only(t, g.TakeNotices()); n.Kind != NoticeReinstallFinished || field(n, "box") != "app" {
		t.Errorf("at its end: %+v, want reinstall_finished", n)
	}
	if a, ok := g.OwnAction(boxApp); !ok || a != (OwnAction{Kind: actionBoot, UpAt: end + boot, Started: end}) ||
		g.BoxState(boxApp) != registry.BoxRestarting || g.ArrayState(boxApp) != ArrayOK {
		t.Errorf("booting: %+v %v, box %v, array %s", a, ok, g.BoxState(boxApp), g.ArrayState(boxApp))
	}
	r = roundTrip(t, g)
	if a, _ := r.OwnAction(boxApp); a.Kind != actionBoot {
		t.Errorf("restored mid-boot: %+v", a)
	}
	stepTo(t, g, end+boot+1)
	if ns := g.TakeNotices(); len(ns) != 0 || g.BoxState(boxApp) != registry.BoxUp || g.OwnWorkInProgress(boxApp) {
		t.Errorf("after the boot: notices %+v, box %v, work %+v", ns, g.BoxState(boxApp), g.hardware.Work().State(boxApp))
	}
	if got := len(g.LedgerEntries(0)); got != ledger {
		t.Errorf("the ledger grew by %d entries", got-ledger)
	}
}

// From afar, rebuild_array needs the box reachable and powered: with the
// line down or the only power supply failed it fails unreachable; on site
// the player rebuilds by hand whatever.
//
// @test-link [[rule_rebuild_array_action]]
func TestRebuildFromAfarNeedsTheConsole(t *testing.T) {
	for _, c := range []struct {
		what   string
		part   int
		onSite bool
		want   NoticeKind
	}{
		{"the line down", partLine1, false, NoticeActionFailed},
		{"the power supply failed", partP1, false, NoticeActionFailed},
		{"on site, the power supply failed", partP1, true, NoticeRebuildStarted},
	} {
		var edits []string
		if c.onSite {
			edits = playerOn("office")
		}
		g := newHardwareGame(t, noDraws, edits...)
		step(t, g, 60)
		degradedAndSwapped(t, g)
		eventGame(g).FailPart(c.part)
		n := only(t, act(t, g, rebuildArrayOn("app")))
		if n.Kind != c.want || (c.want == NoticeActionFailed && field(n, "reason") != registry.ReasonUnreachable) {
			t.Errorf("%s: %+v, want %s", c.what, n, c.want)
		}
	}
}

// A remote restart of a box with a dead power supply and of one behind a
// dead switch are accepted, change nothing and give the same notice:
// action_failed, unreachable, "Could not reach App server.". A box that
// answers restarts as before.
//
// @test-link [[rule_restart_on_a_site_box]]
// @test-link [[rule_restart_action]]
// @test-link [[rule_hardware_notice_kinds]]
func TestRemoteRestartNeverTellsWhy(t *testing.T) {
	var got []Notice
	for _, id := range []string{"p1", "sw1"} {
		g := newHardwareGame(t, noDraws, officeWith("sw1", "switch-8p", "line1", "isp-pro")...)
		step(t, g, 60)
		fail(t, g, id)
		before := g.BoxStatus(boxApp)
		n := only(t, act(t, g, restart("app")))
		if g.BoxStatus(boxApp) != before {
			t.Errorf("%s failed: the restart changed the box: %+v, was %+v", id, g.BoxStatus(boxApp), before)
		}
		n.Tick = 0
		got = append(got, n)
	}
	want := Notice{Kind: NoticeActionFailed, Severity: Warning, Text: "Could not reach App server.",
		Fields: []Field{{Name: "kind", Value: "restart"}, {Name: "target", Value: "app"}, {Name: "reason", Value: registry.ReasonUnreachable}}}
	for k, n := range got {
		if n.Kind != want.Kind || n.Severity != want.Severity || n.Text != want.Text || !slices.Equal(n.Fields, want.Fields) {
			t.Errorf("notice %d: %+v, want %+v", k, n, want)
		}
	}
	g := newHardwareGame(t, noDraws)
	step(t, g, 60)
	if n := only(t, act(t, g, restart("app"))); n.Kind != NoticeActionStarted || g.BoxState(boxApp) != registry.BoxRestarting {
		t.Errorf("a box that answers: %+v, box %v", n, g.BoxState(boxApp))
	}
}

// A game mid-rebuild restores to the same bytes, its count, end and draw
// included; a work kind out of range, a reinstall on an array not lost, a
// rebuild with no disk to copy onto, and the player's boot on a box not
// booting, are refused.
//
// @test-link [[specification_hardware_state_section]]
func TestWorkRoundTrips(t *testing.T) {
	g := newHardwareGame(t, noDraws)
	step(t, g, 60)
	degradedAndSwapped(t, g)
	act(t, g, rebuildArrayOn("app"))
	r := roundTrip(t, g)
	if r.hardware.Work().State(boxApp) != g.hardware.Work().State(boxApp) || r.ArrayState(boxApp) != ArrayRebuilding || r.hardware.Next() != g.hardware.Next() {
		t.Errorf("restored %+v, want %+v", r.hardware.Work().State(boxApp), g.hardware.Work().State(boxApp))
	}
	g.forceWorkKind(boxApp, workReinstall)
	if _, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs()); err == nil {
		t.Error("a reinstall of an array not lost was restored")
	}
	g.forceWorkKind(boxApp, workRebuild)
	g.forces().Arrays.ForceInSync(boxApp, 0, true)
	if _, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs()); err == nil || !strings.Contains(err.Error(), "no disk to copy onto") {
		t.Errorf("a rebuild with no disk to copy onto: %v", err)
	}
	g.forces().Arrays.ForceInSync(boxApp, 0, false)
	state := g.Encode()
	// The rebuild's kind is followed by its end, its draw and whether the
	// box's boot is the player's, then the tickets' count, 0, and
	// hardware_rev, on 8 bytes each.
	state[len(state)-27] = 3
	if _, err := Restore(g.sc, g.set, state, g.EncodeOutputs()); err == nil {
		t.Error("a work kind out of range was restored")
	}
	state = g.Encode()
	state[len(state)-17] = 1
	if _, err := Restore(g.sc, g.set, state, g.EncodeOutputs()); err == nil || !strings.Contains(err.Error(), "the player's boot") {
		t.Errorf("the player's boot on a box not booting: %v", err)
	}
}
