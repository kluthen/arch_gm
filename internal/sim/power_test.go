package sim

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/rng"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// The edits giving hardwareFixture's office a 50-minute UPS, ups1, listed
// after its line.
var withUPS = []string{
	"    - {use: isp-pro}\n", "    - {use: isp-pro}\n    - {use: ups-1500va}\n",
	"        - {id: line1, model: isp-pro}\n", "        - {id: line1, model: isp-pro}\n        - {id: ups1, model: ups-1500va}\n",
}

// The edit making hardwareFixture's office shared premises: its line the
// landlord's.
var shared = []string{"      kind: office\n", "      kind: shared\n"}

// The UPS's runtime in hardwareFixture with withUPS, in seconds.
const upsRuntime = 50 * 60

// powerGame is hardwareFixture with no drawn failure, its edits applied,
// at the start of the game's second hour.
func powerGame(t *testing.T, edits ...string) *Game {
	t.Helper()
	g := newHardwareGame(t, Options{WithoutFailureDraws: true}, edits...)
	step(t, g, 3600)
	return g
}

// cut cuts site 0's power for d through the registry surface.
func cut(g *Game, d time.Duration) bool {
	return eventGame(g).CutPower(0, registry.DurationRange{From: d, To: d})
}

func part(t *testing.T, g *Game, id string) int {
	t.Helper()
	i, ok := g.hardware.hw.partByID[id]
	if !ok {
		t.Fatalf("no part %s", id)
	}
	return i
}

// A cut shorter than a working UPS's runtime leaves an office on battery,
// its box up, until power returns; one longer turns it off at start +
// runtime, the box down for power, and when power returns the box boots
// for its boot time, then is up.
//
// @test-link [[rule_site_power_and_ups]]
// @test-link [[specification_site_power_state]]
// @test-link [[specification_box_cause]]
// @test-link [[rule_site_box_states]]
func TestUPSCoversACutShorterThanItsRuntime(t *testing.T) {
	g := powerGame(t, withUPS...)
	start := g.tick
	if !cut(g, 30*time.Minute) {
		t.Fatal("a cut with none in progress: no effect")
	}
	s := g.hardware.hw.sites[0]
	if s.power != powerBattery || s.cutEnd != start+1800 || s.batteryEnd != start+upsRuntime {
		t.Fatalf("on the cut: %+v; want on battery until %d, the battery out at %d", s, start+1800, start+upsRuntime)
	}
	if !g.hardware.gearPowered(0) || g.BoxState(0) != registry.BoxUp || g.hardware.hwNext != start+1800 {
		t.Fatalf("on battery: gear powered %v, box %v, next %d; want powered, up, the cut's end", g.hardware.gearPowered(0), g.BoxState(0), g.hardware.hwNext)
	}
	step(t, g, 1801)
	if s := g.hardware.hw.sites[0]; s != (sitePower{power: powerOn, cutEnd: -1, batteryEnd: -1, outageEnd: -1}) {
		t.Errorf("after the cut: %+v, want on and nothing pending", s)
	}
	if g.BoxState(0) != registry.BoxUp {
		t.Errorf("after the cut: box %v, want up all along", g.BoxState(0))
	}
}

// @test-link [[rule_site_power_and_ups]]
// @test-link [[specification_site_power_state]]
// @test-link [[specification_box_cause]]
// @test-link [[rule_site_box_states]]
// @test-link [[rule_box_changes_unannounced]]
func TestALongerCutTurnsTheOfficeOffAtTheRuntime(t *testing.T) {
	g := powerGame(t, withUPS...)
	start := g.tick
	g.TakeNotices()
	cut(g, 2*time.Hour)
	step(t, g, upsRuntime)
	if g.hardware.hw.sites[0].power != powerBattery || g.BoxState(0) != registry.BoxUp {
		t.Fatalf("a second before the runtime: %+v, box %v; want on battery, up", g.hardware.hw.sites[0], g.BoxState(0))
	}
	step(t, g, 1)
	if g.hardware.hw.sites[0].power != powerOff || g.hardware.gearPowered(0) || g.BoxState(0) != registry.BoxDown || g.BoxCause(0) != causePower {
		t.Fatalf("at start + runtime: %+v, box %v, cause %q; want off, down, power", g.hardware.hw.sites[0], g.BoxState(0), g.BoxCause(0))
	}
	if g.BoxState(1) != registry.BoxUp {
		t.Errorf("the cloud database: %v, want up", g.BoxState(1))
	}
	step(t, g, start+7200-g.tick)
	if g.BoxState(0) != registry.BoxDown {
		t.Fatalf("a second before power returns: box %v, want down", g.BoxState(0))
	}
	step(t, g, 1)
	boot := seconds(g.fleet.boxes[0].spec.BootTime)
	if g.BoxState(0) != registry.BoxRestarting || g.BoxCause(0) != "" || g.fleet.boxes[0].pending != start+7200+boot || !g.hardware.gearPowered(0) {
		t.Fatalf("power back: box %v, cause %q, up at %d; want restarting until %d", g.BoxState(0), g.BoxCause(0), g.fleet.boxes[0].pending, start+7200+boot)
	}
	step(t, g, boot)
	if g.BoxState(0) != registry.BoxUp {
		t.Errorf("after the boot: box %v, want up", g.BoxState(0))
	}
	if n := g.TakeNotices(); len(n) != 0 {
		t.Errorf("notices %+v, want none", n)
	}
}

// With no UPS, or a failed one, the whole site is off from the cut's start.
//
// @test-link [[rule_site_power_and_ups]]
// @test-link [[specification_site_power_state]]
func TestNoWorkingUPSIsOffAtOnce(t *testing.T) {
	for name, failUPS := range map[string]bool{"no UPS": false, "a failed UPS": true} {
		t.Run(name, func(t *testing.T) {
			var g *Game
			if failUPS {
				g = powerGame(t, withUPS...)
				eventGame(g).FailPart(part(t, g, "ups1"))
			} else {
				g = powerGame(t)
			}
			cut(g, 10*time.Minute)
			if s := g.hardware.hw.sites[0]; s.power != powerOff || s.batteryEnd != -1 || g.BoxState(0) != registry.BoxDown || g.BoxCause(0) != causePower {
				t.Errorf("on the cut: %+v, box %v, cause %q; want off, down, power", s, g.BoxState(0), g.BoxCause(0))
			}
		})
	}
}

// On shared premises the player's UPS feeds the player's boxes only: the
// landlord's switch and line are off for the whole cut, the boxes on
// battery; both back when power returns.
//
// @test-link [[rule_site_power_and_ups]]
// @test-link [[specification_site_power_state]]
func TestSharedPremisesLandlordsGearOffForTheCut(t *testing.T) {
	g := powerGame(t, append(slices.Clone(withUPS), shared...)...)
	cut(g, 30*time.Minute)
	for range 3 {
		if g.hardware.hw.sites[0].power != powerBattery || g.hardware.gearPowered(0) || g.BoxState(0) != registry.BoxUp {
			t.Fatalf("at %d: %+v, gear powered %v, box %v; want on battery, gear off, up",
				g.tick, g.hardware.hw.sites[0], g.hardware.gearPowered(0), g.BoxState(0))
		}
		step(t, g, 599)
	}
	step(t, g, 4)
	if !g.hardware.gearPowered(0) || g.BoxState(0) != registry.BoxUp {
		t.Errorf("power back: gear powered %v, box %v; want powered, up", g.hardware.gearPowered(0), g.BoxState(0))
	}
}

// A cut during a cut moves the end only when later, the battery keeping
// its tick; the UPS is full again at each new cut.
//
// @test-link [[specification_site_power_state]]
// @test-link [[rule_site_power_and_ups]]
func TestACutDuringACut(t *testing.T) {
	g := powerGame(t, withUPS...)
	start := g.tick
	cut(g, 40*time.Minute)
	step(t, g, 600)
	if cut(g, 20*time.Minute) {
		t.Error("a cut ending sooner: fired with effect")
	}
	if s := g.hardware.hw.sites[0]; s.cutEnd != start+2400 || s.batteryEnd != start+upsRuntime {
		t.Fatalf("after a sooner cut: %+v; want unchanged", s)
	}
	if !cut(g, 45*time.Minute) {
		t.Error("a cut ending later: fired without effect")
	}
	if s := g.hardware.hw.sites[0]; s.cutEnd != start+600+2700 || s.batteryEnd != start+upsRuntime {
		t.Fatalf("after a later cut: %+v; want its end, the battery's tick kept", s)
	}
	// The battery runs out 50 minutes after the first cut's start.
	step(t, g, upsRuntime-600+1)
	if g.hardware.hw.sites[0].power != powerOff || g.BoxState(0) != registry.BoxDown {
		t.Fatalf("at the battery's tick: %+v, box %v; want off, down", g.hardware.hw.sites[0], g.BoxState(0))
	}
	step(t, g, start+3300-g.tick+seconds(g.fleet.boxes[0].spec.BootTime)+60)
	if g.hardware.hw.sites[0].power != powerOn || g.BoxState(0) != registry.BoxUp {
		t.Fatalf("after the cut and the boot: %+v, box %v; want on, up", g.hardware.hw.sites[0], g.BoxState(0))
	}
	// A new cut: the UPS full again.
	again := g.tick
	cut(g, 45*time.Minute)
	if s := g.hardware.hw.sites[0]; s.power != powerBattery || s.batteryEnd != again+upsRuntime {
		t.Errorf("a new cut: %+v; want on battery, out at %d", s, again+upsRuntime)
	}
}

// A UPS failing while on battery turns the site off at once.
//
// @test-link [[specification_site_power_state]]
// @test-link [[rule_site_power_and_ups]]
func TestUPSFailingOnBattery(t *testing.T) {
	g := powerGame(t, withUPS...)
	cut(g, 30*time.Minute)
	eventGame(g).FailPart(part(t, g, "ups1"))
	if s := g.hardware.hw.sites[0]; s.power != powerOff || s.batteryEnd != -1 || g.BoxState(0) != registry.BoxDown {
		t.Errorf("the UPS failed on battery: %+v, box %v; want off, down", s, g.BoxState(0))
	}
}

// Power returning boots every site box not up, a crashed one included, and
// one whose only power supply failed goes back down at its boot's end.
//
// @test-link [[rule_site_power_and_ups]]
// @test-link [[rule_site_box_states]]
// @test-link [[specification_box_cause]]
func TestPowerReturningBootsEveryBoxNotUp(t *testing.T) {
	for name, psuFailed := range map[string]bool{"crashed": false, "its power supply failed": true} {
		t.Run(name, func(t *testing.T) {
			g := powerGame(t)
			if psuFailed {
				eventGame(g).FailPart(partP1)
			} else {
				g.changeBox(0, registry.BoxChange{To: registry.BoxDown}, g.tick, false)
			}
			cut(g, 10*time.Minute)
			step(t, g, 600)
			if g.BoxState(0) != registry.BoxDown {
				t.Fatalf("a second before power returns: %v", g.BoxState(0))
			}
			step(t, g, 1)
			if g.BoxState(0) != registry.BoxRestarting {
				t.Fatalf("power back: %v, want restarting", g.BoxState(0))
			}
			step(t, g, seconds(g.fleet.boxes[0].spec.BootTime))
			want, cause := registry.BoxUp, ""
			if psuFailed {
				want, cause = registry.BoxDown, causePart
			}
			if g.BoxState(0) != want || g.BoxCause(0) != cause {
				t.Errorf("after the boot: %v, cause %q; want %v, %q", g.BoxState(0), g.BoxCause(0), want, cause)
			}
		})
	}
}

// A player's restart while the site is off goes back down at its end.
//
// @test-link [[rule_site_box_states]]
func TestRestartWhileOffStaysDown(t *testing.T) {
	g := powerGame(t)
	cut(g, 2*time.Hour)
	g.Queue(restart("app"))
	step(t, g, 1)
	step(t, g, seconds(g.fleet.boxes[0].spec.BootTime))
	if g.BoxState(0) != registry.BoxDown || g.BoxCause(0) != causePower {
		t.Errorf("a restart while off: %v, cause %q; want down, power", g.BoxState(0), g.BoxCause(0))
	}
}

// powerCuts are hardwareFixture's events replaced by power cuts on the
// office, each its duration's YAML and its instant, in pairs.
func powerCuts(pairs ...string) string {
	var b strings.Builder
	b.WriteString("events:\n")
	for k := 0; k+1 < len(pairs); k += 2 {
		b.WriteString("  - {id: cut-" + string(rune('a'+k/2)) + ", kind: power_cut, target: office, params: {duration: " +
			pairs[k] + "}, timing: {at: \"" + pairs[k+1] + "\"}, expect: felt}\n")
	}
	return b.String()
}

// A drawn duration is uniform in whole seconds over [from, to], both ends
// included, on power:<event id>:<n>, the same for the same seed; a fixed
// one draws nothing.
//
// @test-link [[rule_power_cut_event]]
// @test-link [[rule_seeded_random_streams]]
// @test-link [[api_hardware_game_surface]]
func TestDrawnDuration(t *testing.T) {
	g := newHardwareGame(t, Options{WithoutFailureDraws: true}, fixtureEvents,
		powerCuts("{from: 10m, to: 2h}", "2027-01-05T01:00:00Z"))
	d := registry.DurationRange{From: 10 * time.Minute, To: 2 * time.Hour}
	seen := map[int64]bool{}
	for n := range 200 {
		got := g.drawDuration(pushOrigin{kind: originEvent, index: 0, sub: int64(n)}, d)
		want := rng.New(uint64(g.sc.Seed), "power:cut-a:"+strconv.Itoa(n+1)).Between(600, 7200)
		if got != want || got < 600 || got > 7200 {
			t.Fatalf("occurrence %d: %d s, want %d in [600, 7200]", n+1, got, want)
		}
		seen[got] = true
	}
	if len(seen) < 150 {
		t.Errorf("%d distinct durations in 200 draws", len(seen))
	}
	if got := g.drawDuration(pushOrigin{kind: originEvent}, registry.DurationRange{From: time.Hour, To: time.Hour}); got != 3600 {
		t.Errorf("a fixed hour: %d s", got)
	}
	// Both ends are reached.
	two := registry.DurationRange{From: 60 * time.Second, To: 61 * time.Second}
	ends := map[int64]bool{}
	for n := range 64 {
		ends[g.drawDuration(pushOrigin{kind: originEvent, sub: int64(n)}, two)] = true
	}
	if !ends[60] || !ends[61] || len(ends) != 2 {
		t.Errorf("draws over [60, 61]: %v", ends)
	}
}

// A power_cut event cuts its site at its tick, its drawn duration the
// stream's; a second, sooner-ending cut fires without effect; an event
// naming a site the block does not list is refused.
//
// @test-link [[rule_power_cut_event]]
// @test-link [[specification_event_target_kind]]
func TestPowerCutEvent(t *testing.T) {
	g := newHardwareGame(t, Options{WithoutFailureDraws: true}, fixtureEvents,
		powerCuts("{from: 10m, to: 2h}", "2027-01-05T01:00:00Z", "1m", "2027-01-05T01:00:01Z"))
	at := int64(25 * 3600)
	step(t, g, at+2)
	want := at + rng.New(uint64(g.sc.Seed), "power:cut-a:1").Between(600, 7200)
	if s := g.hardware.hw.sites[0]; s.power != powerOff || s.cutEnd != want {
		t.Fatalf("after the cut: %+v, want off until %d", s, want)
	}
	ev := g.Events()
	if ev[0].Target != "office" || ev[0].Outcome != EventFiredWithEffect || ev[1].Outcome != EventFiredWithoutEffect {
		t.Errorf("events %+v; want the office's first with effect, its second without", ev)
	}

	s, set := loadHardware(t, fixtureEvents, powerCuts("1m", "2027-01-05T01:00:00Z"))
	s.Events[0].Target = "basement"
	if _, err := New(s, set, Options{}); err == nil {
		t.Error("a power cut on an unknown site: no error")
	}
}

// A power cut's duration, fixed or drawn, writes back in canonical JSON
// as it was given, and loads back the same.
//
// @test-link [[rule_power_cut_event]]
// @test-link [[entity_parameter_specification]]
func TestPowerCutCanonical(t *testing.T) {
	s, set := loadHardware(t, fixtureEvents,
		powerCuts("{from: 10m, to: 2h}", "2027-01-05T01:00:00Z", "45m", "2027-01-06T01:00:00Z"))
	data, err := scenario.Canonical(set, s)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"duration":{"from":"10m","to":"2h"}`, `"duration":"45m"`} {
		if !bytes.Contains(data, []byte(want)) {
			t.Errorf("canonical JSON lacks %s", want)
		}
	}
	back, err := scenario.Load(set, data, scenario.Input{})
	if err != nil {
		t.Fatal(err)
	}
	if back.Events[0].Params["duration"].Range != s.Events[0].Params["duration"].Range ||
		back.Events[1].Params["duration"].Range != s.Events[1].Params["duration"].Range {
		t.Error("the durations do not load back the same")
	}
}

// The sites' power state restores from the encoding mid-cut, on battery
// and off, to a state that encodes to the same bytes; a state its ticks
// contradict is refused.
//
// @test-link [[specification_site_power_state]]
// @test-link [[specification_hardware_state_section]]
func TestPowerStateRoundTrips(t *testing.T) {
	s, set := loadHardware(t, withUPS...)
	g, err := New(s, set, Options{WithoutFailureDraws: true})
	if err != nil {
		t.Fatal(err)
	}
	step(t, g, 3600)
	cut(g, 2*time.Hour)
	for _, at := range []int64{60, upsRuntime} {
		step(t, g, at)
		state, outputs := g.Encode(), g.EncodeOutputs()
		r, err := Restore(s, set, state, outputs)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(r.Encode(), state) || r.hardware.hw.sites[0] != g.hardware.hw.sites[0] || r.hardware.hwNext != g.hardware.hwNext {
			t.Fatalf("restored %+v, next %d; want %+v, %d", r.hardware.hw.sites[0], r.hardware.hwNext, g.hardware.hw.sites[0], g.hardware.hwNext)
		}
	}
	outputs := g.EncodeOutputs()
	for what, p := range map[string]powerState{"power on with a cut in progress": powerOn, "an unknown power state": powerStates} {
		g.hardware.hw.sites[0].power = p
		if _, err := Restore(s, set, g.Encode(), outputs); err == nil {
			t.Errorf("%s was restored", what)
		}
	}
}
