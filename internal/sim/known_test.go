package sim

import (
	"math"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// sensorOnOffice is the edit granting hardware_health on the office.
func sensorOnOffice() []string {
	return []string{officeParts, officeParts + "      sensors: [hardware_health]\n"}
}

// failIn schedules part id's failure d ticks from now, a hardware instant.
func failIn(t *testing.T, g *Game, id string, d int64) {
	t.Helper()
	g.forcePartPending(part(t, g, id), g.tick+d)
	g.afterSite(0)
}

// playerValueOf and omniscientValueOf are the named observable's values.
func playerValueOf(t *testing.T, g *Game, name string) Value {
	t.Helper()
	i, ok := g.Lookup(name)
	if !ok {
		t.Fatalf("no observable %s", name)
	}
	return g.Value(i)
}

func omniscientValueOf(t *testing.T, g *Game, name string) Value {
	t.Helper()
	i, _ := g.Lookup(name)
	return g.OmniscientValue(i)
}

// A failure on an unattended site without the sensor moves nothing the
// projection holds and leaves hardware_rev still; with the sensor and the
// site reachable, the same failure moves it by one; with the player on
// site, without the sensor, too.
//
// @test-link [[specification_known_hardware_projection]]
// @test-link [[rule_hardware_rev_moves_on_known_change]]
// @test-link [[rule_hardware_status_known_only_where_someone_looks]]
func TestHardwareRevMovesOnlyOnAKnownChange(t *testing.T) {
	for _, c := range []struct {
		name   string
		edits  []string
		sensor bool
		want   int64
	}{
		{"unattended, unsensed", nil, false, 0},
		{"sensed and reached", nil, true, 1},
		{"attended", playerOn("office"), false, 1},
	} {
		e := c.edits
		if c.sensor {
			e = edits(e, sensorOnOffice())
		}
		g := powerGame(t, e...)
		rev, _ := g.HardwareRev()
		before := g.hardware.Known().Project(nil)
		failIn(t, g, "d1", 10)
		step(t, g, 20)
		if !g.hardware.Parts().Failed(partD1) {
			t.Fatalf("%s: d1 has not failed", c.name)
		}
		got, ok := g.HardwareRev()
		if !ok || got-rev != c.want {
			t.Errorf("%s: hardware_rev moved by %d, want %d", c.name, got-rev, c.want)
		}
		if moved := !equalInts(before, g.hardware.Known().Project(nil)); moved != (c.want > 0) {
			t.Errorf("%s: projection moved %v, want %v", c.name, moved, c.want > 0)
		}
		if g.KnownSite(0) != (c.want > 0) {
			t.Errorf("%s: site known %v, want %v", c.name, g.KnownSite(0), c.want > 0)
		}
	}
}

func equalInts(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// A game without hardware has no hardware_rev.
//
// @test-link [[specification_known_hardware_projection]]
func TestNoHardwareRevWithoutHardware(t *testing.T) {
	if _, ok := newGame(t, defaults(), Options{}).HardwareRev(); ok {
		t.Error("a game without hardware has a hardware_rev")
	}
}

// A game restored from its encoding gives the same hardware_rev at every
// later tick as the game played on.
//
// @test-link [[specification_known_hardware_projection]]
// @test-link [[specification_hardware_state_section]]
func TestHardwareRevRestoresExactly(t *testing.T) {
	g := powerGame(t, playerOn("office")...)
	failIn(t, g, "d1", 10)
	step(t, g, 20)
	failIn(t, g, "d2", 30)
	r := roundTrip(t, g)
	for range 60 {
		step(t, g, 1)
		step(t, r, 1)
		a, _ := g.HardwareRev()
		b, _ := r.HardwareRev()
		if a != b {
			t.Fatalf("tick %d: hardware_rev %d played on, %d restored", g.tick, a, b)
		}
	}
	if a, _ := g.HardwareRev(); a != 2 {
		t.Errorf("hardware_rev %d after two known failures, want 2", a)
	}
}

// With the sensor, an alert rule on <box>.array > 0 fires when a disk of
// the array fails, the player elsewhere and the site online; with the
// site offline, the sensor's observables show no data in the player view,
// the omniscient view keeping them, and a rule on their no data fires.
//
// @test-link [[rule_hardware_health_sensor]]
// @test-link [[rule_observables_granted_by_sensors]]
// @test-link [[rule_absent_data_is_data]]
func TestTheHardwareSensor(t *testing.T) {
	g := powerGame(t, sensorOnOffice()...)
	for _, name := range []string{"d1.status", "app.array", "office.power", "line1.status"} {
		i, ok := g.Lookup(name)
		if !ok || !g.InPlayerView(i) || g.Observables()[i].Grant != "hardware_health" {
			t.Fatalf("%s: not granted by hardware_health", name)
		}
	}
	setRule(g, "deg", "app.array>0")
	failIn(t, g, "d1", 5)
	stepAlerts(t, g, 60, false)
	if v := playerValueOf(t, g, "app.array"); !v.Data || v.Int != 1 {
		t.Fatalf("app.array %+v, want 1 (degraded)", v)
	}
	if v := playerValueOf(t, g, "d1.status"); !v.Data || v.Int != 1 {
		t.Fatalf("d1.status %+v, want 1 (failed)", v)
	}
	if a := g.Alerts(); len(a) != 1 || a[0].State != AlertFiring {
		t.Fatalf("alerts %+v, want deg firing", a)
	}
	setRule(g, "gone", "office.power=nodata")
	fail(t, g, "line1")
	stepAlerts(t, g, 60, false)
	if v := playerValueOf(t, g, "app.array"); v.Data {
		t.Errorf("site offline: app.array %+v, want no data", v)
	}
	if v := omniscientValueOf(t, g, "app.array"); !v.Data || v.Int != 1 {
		t.Errorf("site offline: omniscient app.array %+v, want 1", v)
	}
	if a := g.Alerts(); len(a) != 2 || a[0].State != AlertResolved || a[1].State != AlertFiring {
		t.Errorf("site offline: alerts %+v, want deg resolved, gone firing", a)
	}
}

// The sensor on one site gives the hardware observables on that site's
// parts, boxes and power, and none on a site it does not cover.
//
// @test-link [[rule_observables_granted_by_sensors]]
// @test-link [[rule_hardware_health_sensor]]
func TestTheSensorCoversItsSitesOnly(t *testing.T) {
	g := powerGame(t, edits(sensorOnOffice(), withAnnex, dbOn("annex"))...)
	for _, name := range []string{"d1.status", "p1.status", "line1.status", "app.array", "office.power"} {
		if i, ok := g.Lookup(name); !ok || !g.InPlayerView(i) {
			t.Errorf("%s: present %v, want granted", name, ok)
		}
	}
	for _, name := range []string{"d3.status", "p2.status", "line2.status", "db.array", "annex.power"} {
		if _, ok := g.Lookup(name); ok {
			t.Errorf("%s: present on a site the sensor does not cover", name)
		}
	}
}

// Without the sensor, no hardware observable.
//
// @test-link [[rule_observables_granted_by_sensors]]
func TestNoHardwareObservableWithoutTheSensor(t *testing.T) {
	g := powerGame(t)
	if _, ok := g.Lookup("app.array"); ok {
		t.Error("app.array is present without the sensor")
	}
}

// A box behind a dead line reads idle to a player on its site (cpu 0,
// memory at its base) and no data to one elsewhere, the omniscient view
// keeping the readings; a box only its own site calls shows no data from
// afar when the site is offline, and its readings to the omniscient view.
//
// @test-link [[rule_player_reaches_site_box]]
// @test-link [[rule_absent_data_is_data]]
// @test-link [[entity_flow_minute_integrals]]
func TestNoDataFromThePlayersReach(t *testing.T) {
	for _, c := range []struct {
		name   string
		edits  []string
		onSite bool
	}{{"on site", playerOn("office"), true}, {"elsewhere", nil, false}} {
		g := powerGame(t, edits(c.edits, dbOn("office"))...)
		fail(t, g, "line1")
		step(t, g, 60)
		cpu, mem := playerValueOf(t, g, "app.cpu"), playerValueOf(t, g, "app.mem")
		omniCPU := omniscientValueOf(t, g, "app.cpu")
		base := int64(math.Floor(float64(g.fleet.BoxSpec(boxApp).BaseMemMB)/float64(g.fleet.SizeOf(g.fleet.Size(boxApp)).RAMMB)*100 + 0.5))
		if c.onSite {
			if !cpu.Data || cpu.Int != 0 || !mem.Data || mem.Int != base {
				t.Errorf("%s: app cpu %+v mem %+v, want 0 and its base, %d", c.name, cpu, mem, base)
			}
		} else if cpu.Data || mem.Data {
			t.Errorf("%s: app cpu %+v mem %+v, want no data", c.name, cpu, mem)
		}
		if !omniCPU.Data || omniCPU.Int != 0 {
			t.Errorf("%s: omniscient app cpu %+v, want 0", c.name, omniCPU)
		}
		db, omniDB := playerValueOf(t, g, "db.cpu"), omniscientValueOf(t, g, "db.cpu")
		if db.Data == !c.onSite || !omniDB.Data {
			t.Errorf("%s: db cpu %+v, omniscient %+v; want data %v, and data", c.name, db, omniDB, c.onSite)
		}
	}
}

// withContractor gives the office a contractor at 90.00 and nobody on
// hand.
var withContractor = []string{
	"      travel: {time: 40m, cost: \"6.00\"}\n",
	"      travel: {time: 40m, cost: \"6.00\"}\n      contractor: {cost: \"90.00\"}\n",
}

// A contractor's swap of the failed power supply, on a site unattended
// and unsensed, shows the box's boot until its up_at, wherever the site,
// and moves hardware_rev at the boot's start and at its end; a power loss
// cuts the boot, and the boot when power returns is not shown there.
//
// @test-link [[specification_known_hardware_projection]]
// @test-link [[rule_hardware_rev_moves_on_known_change]]
// @test-link [[specification_hardware_state_section]]
func TestThePlayersBootShowsWhereverTheSite(t *testing.T) {
	g := newHardwareGame(t, Options{WithoutFailureDraws: true}, edits(withSpares, withContractor)...)
	step(t, g, 60)
	fail(t, g, "p1")
	step(t, g, 1)
	if g.KnownSite(0) || g.BoxState(boxApp) != registry.BoxDown {
		t.Fatalf("site known %v, app %v; want unknown, down", g.KnownSite(0), g.BoxState(boxApp))
	}
	rev, _ := g.HardwareRev()
	g.Queue(swapPart("p1", "psu-550w", registry.DoerContractor))
	step(t, g, 1)
	a, ok := g.ShownAction(boxApp)
	upAt := g.fleet.Pending(boxApp)
	if !ok || a.Kind != actionBoot || a.UpAt != upAt || a.Started != g.tick-1 || g.BoxState(boxApp) != registry.BoxRestarting {
		t.Fatalf("after the swap: shown %+v %v, app %v; want its boot from %d to %d", a, ok, g.BoxState(boxApp), g.tick-1, upAt)
	}
	if got, _ := g.HardwareRev(); got != rev+1 {
		t.Errorf("at the boot's start: hardware_rev %d, want %d", got, rev+1)
	}
	step(t, g, upAt-g.tick)
	if a, ok := g.ShownAction(boxApp); !ok || a.Kind != actionBoot {
		t.Errorf("up to up_at: shown %+v %v, want the boot", a, ok)
	}
	if got, _ := g.HardwareRev(); got != rev+1 {
		t.Errorf("during the boot: hardware_rev %d, want %d", got, rev+1)
	}
	step(t, g, 1)
	if _, ok := g.ShownAction(boxApp); ok || g.BoxState(boxApp) != registry.BoxUp {
		t.Errorf("at up_at: shown %v, app %v; want nothing, up", ok, g.BoxState(boxApp))
	}
	if got, _ := g.HardwareRev(); got != rev+2 {
		t.Errorf("at the boot's end: hardware_rev %d, want %d", got, rev+2)
	}

	// A power loss during the player's boot: the boot after power returns
	// is not the player's, and is not shown on the site unknown.
	g = newHardwareGame(t, Options{WithoutFailureDraws: true}, edits(withSpares, withContractor)...)
	step(t, g, 60)
	fail(t, g, "p1")
	g.Queue(swapPart("p1", "psu-550w", registry.DoerContractor))
	step(t, g, 1)
	if !g.hardware.Work().State(boxApp).PlayerBoot {
		t.Fatal("the swap's boot is not the player's")
	}
	if !cut(g, 10*time.Second) {
		t.Fatal("no power cut")
	}
	step(t, g, 1)
	if g.hardware.Work().State(boxApp).PlayerBoot {
		t.Error("the power loss left the boot the player's")
	}
	step(t, g, 20)
	if g.BoxState(boxApp) != registry.BoxRestarting {
		t.Fatalf("power returned: app %v, want restarting", g.BoxState(boxApp))
	}
	if a, ok := g.ShownAction(boxApp); ok {
		t.Errorf("power returned on a site unknown: shown %+v", a)
	}
	if r := roundTrip(t, g); r.hardware.Work().State(boxApp).PlayerBoot {
		t.Error("restored: the boot the player's")
	}
}

// A recovery ends in the tick's run phase, no queue entry applied: the
// array the player sees goes from lost to ok and the box boots, so
// hardware_rev moves on that tick, for an image restore and for a
// reinstall, and the projection kept is the state's.
//
// @test-link [[rule_hardware_rev_moves_on_known_change]]
// @test-link [[specification_known_hardware_projection]]
func TestHardwareRevMovesWhenARecoveryEnds(t *testing.T) {
	for _, c := range []struct {
		name   string
		fields map[string]string
	}{
		{"image restore", siteImage()},
		{"reinstall", map[string]string{"what": "image.app"}},
	} {
		g := siteImageGame(t, playerOn("office")...)
		loseArray(t, g, true)
		act(t, g, Action{Kind: "restore", Target: "app", Params: restoreBlock(t, g, c.fields)})
		if !g.RestoreRunning(boxApp) {
			t.Fatalf("%s: not started", c.name)
		}
		rev, _ := g.HardwareRev()
		for g.RestoreRunning(boxApp) {
			if got, ok := g.HardwareRev(); !ok || got != rev {
				t.Fatalf("%s: hardware_rev %d (%v) at tick %d, before its end; want %d", c.name, got, ok, g.tick, rev)
			}
			if g.tick > 100_000 {
				t.Fatalf("%s: never ends", c.name)
			}
			step(t, g, 1)
		}
		if g.ArrayState(boxApp) != ArrayOK || g.BoxState(boxApp) != registry.BoxRestarting {
			t.Fatalf("%s: array %s, box %v at its end; want ok and restarting", c.name, g.ArrayState(boxApp), g.BoxState(boxApp))
		}
		if got, _ := g.HardwareRev(); got != rev+1 {
			t.Errorf("%s: hardware_rev moved by %d on the tick it ends, want 1", c.name, got-rev)
		}
	}
}
