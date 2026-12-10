package sim

import (
	"math"
	"testing"
)

// sensed grants g the hardware sensor on site k, its observables there
// granted with it.
func sensed(g *Game, k int) {
	g.hw.known.sensed[k] = true
	g.observables = nil
	g.buildObservables()
}

// failIn schedules part id's failure d ticks from now, a hardware instant.
func failIn(t *testing.T, g *Game, id string, d int64) {
	t.Helper()
	g.hw.parts[part(t, g, id)].pending = g.tick + d
	g.planHardware()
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
		g := powerGame(t, c.edits...)
		if c.sensor {
			sensed(g, 0)
		}
		rev, _ := g.HardwareRev()
		before := g.project(nil)
		failIn(t, g, "d1", 10)
		step(t, g, 20)
		if !g.hw.parts[partD1].failed {
			t.Fatalf("%s: d1 has not failed", c.name)
		}
		got, ok := g.HardwareRev()
		if !ok || got-rev != c.want {
			t.Errorf("%s: hardware_rev moved by %d, want %d", c.name, got-rev, c.want)
		}
		if moved := !equalInts(before, g.project(nil)); moved != (c.want > 0) {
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
	g := powerGame(t)
	sensed(g, 0)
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

// Without the sensor, the hardware observables are the omniscient view's
// only.
//
// @test-link [[rule_observables_granted_by_sensors]]
func TestNoHardwareObservableWithoutTheSensor(t *testing.T) {
	g := powerGame(t)
	i, ok := g.Lookup("app.array")
	if !ok || g.InPlayerView(i) {
		t.Errorf("app.array: present %v, in the player view %v; want present, not in it", ok, ok && g.InPlayerView(i))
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
		bx := &g.boxes[boxApp]
		base := int64(math.Floor(float64(bx.spec.BaseMemMB)/float64(g.sizeOf(bx.size).RAMMB)*100 + 0.5))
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
