package sim

import (
	"bytes"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/rng"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// hardwareFixture is first-server with its app server in the office: the
// line line1, the disks d1 and d2 in RAID 1, the power supply p1.
const hardwareFixture = "../../testdata/scenarios/valid/first-server-hardware/scenario.yaml"

// The part list's indexes in hardwareFixture.
const (
	partLine1 = iota
	partD1
	partD2
	partP1
)

// loadHardware loads hardwareFixture against the game master's catalogue,
// each pair of edits replacing its first text, once, by its second.
func loadHardware(t testing.TB, edits ...string) (*scenario.Scenario, *registry.Set) {
	t.Helper()
	set := registry.NewSet()
	if err := content.Register(set); err != nil {
		t.Fatal(err)
	}
	cat, faults, err := scenario.ReadCatalogue(set, "../../hardware")
	if err != nil || faults != nil {
		t.Fatalf("the catalogue: %v %v", err, faults)
	}
	data, err := os.ReadFile(hardwareFixture)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for k := 0; k+1 < len(edits); k += 2 {
		if strings.Count(text, edits[k]) != 1 {
			t.Fatalf("%q is not in the fixture exactly once", edits[k])
		}
		text = strings.Replace(text, edits[k], edits[k+1], 1)
	}
	s, err := scenario.Load(set, []byte(text), scenario.Input{Hardware: cat})
	if err != nil {
		t.Fatal(err)
	}
	return s, set
}

func newHardwareGame(t testing.TB, opt Options, edits ...string) *Game {
	t.Helper()
	s, set := loadHardware(t, edits...)
	g, err := New(s, set, opt)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// eventGame is the registry.Game an event is handed.
func eventGame(g *Game) registry.Game { return &entryGame{g: g} }

// partFailures are events failing each part named, at the instants given,
// in pairs: part, instant.
func partFailures(pairs ...string) string {
	var b strings.Builder
	b.WriteString("events:\n")
	for k := 0; k+1 < len(pairs); k += 2 {
		b.WriteString("  - {id: fail-" + strconv.Itoa(k/2) + ", kind: part_failure, target: " + pairs[k] +
			", timing: {at: \"" + pairs[k+1] + "\"}, expect: unnoticed}\n")
	}
	return b.String()
}

// The fixture's events, replaced whole by partFailures.
const fixtureEvents = `events:
  - id: night-crash
    kind: crash
    target: app
    timing: {at: "2027-01-12T02:00:00Z"}
    params: {recovery: auto, recover_after: "25m"}
    expect: unnoticed
  - id: day-crash
    kind: crash
    target: app
    timing: {window: {from: "2027-01-20T09:00:00Z", to: "2027-01-20T14:00:00Z"}}
    params: {recovery: manual}
    expect: felt
`

// The part list is each site's parts, then each site box's disks, then its
// power supplies; each part draws once at the start, generation 0, on
// part:<id>:0, from its age then, and the earliest instant is the least.
//
// @test-link [[specification_hardware_state_section]]
// @test-link [[specification_part_failure_draw]]
// @test-link [[rule_part_failure_drawn_once_at_install]]
// @test-link [[rule_seeded_random_streams]]
func TestPartsDrawAtTheStart(t *testing.T) {
	g := newHardwareGame(t, Options{})
	parts := g.Parts()
	var ids []string
	for _, p := range parts {
		ids = append(ids, p.ID)
	}
	if want := []string{"line1", "d1", "d2", "p1"}; !slices.Equal(ids, want) {
		t.Fatalf("part list %v, want %v", ids, want)
	}
	if age := -parts[partD1].Installed; age != 674*86400 {
		t.Errorf("d1 installed %d s before the start, want 674 days", age)
	}
	next := int64(-1)
	for i, p := range parts {
		m, _ := g.hardware.Reads().ModelIndex(p.Model)
		u := rng.New(4242, "part:"+p.ID+":0").Float64()
		want := int64(-1)
		if ttf, ok := hardware.TimeToFailure(g.hardware.Reads().ModelCurve(m), p.Kind == "isp_line", -p.Installed, u); ok && ttf < g.clock.EndTick() {
			want = ttf
		}
		if p.Generation != 0 || p.Failed || p.Failure != want {
			t.Errorf("part %d %s: %+v, want generation 0, working, failing at %d", i, p.ID, p, want)
		}
		if want >= 0 && (next < 0 || want < next) {
			next = want
		}
	}
	if g.hardware.Reads().Next() != next {
		t.Errorf("earliest pending instant %d, want %d", g.hardware.Reads().Next(), next)
	}
	if !slices.ContainsFunc(parts, func(p PartStatus) bool { return p.Failure >= 0 }) {
		t.Log("no part fails within the game on this seed")
	}
}

// A replaced part starts a new generation with a new draw from age 0, on
// part:<id>:1; every other part's pending failure is unchanged.
//
// @test-link [[rule_part_failure_drawn_once_at_install]]
// @test-link [[specification_part_failure_draw]]
// @test-link [[api_hardware_game_surface]]
func TestReplaceLeavesEveryOtherDrawUnchanged(t *testing.T) {
	g := newHardwareGame(t, Options{})
	if _, err := g.Step(3600, false); err != nil {
		t.Fatal(err)
	}
	before := g.Parts()
	eg := eventGame(g)
	eg.FailPart(partD1)
	eg.ReplacePart(partD1, "hdd-4tb-nas")
	after := g.Parts()
	for i := range before {
		if i == partD1 {
			continue
		}
		if after[i] != before[i] {
			t.Errorf("part %s: %+v, was %+v", before[i].ID, after[i], before[i])
		}
	}
	d := after[partD1]
	u := rng.New(4242, "part:d1:1").Float64()
	want := int64(-1)
	if ttf, ok := hardware.TimeToFailure(g.hardware.Reads().ModelCurve(0), false, 0, u); ok && ttf < g.clock.EndTick()-3600 {
		want = 3600 + ttf
	}
	if d.Generation != 1 || d.Installed != 3600 || d.Failed || d.Failure != want {
		t.Errorf("d1 replaced: %+v, want generation 1, installed at 3600, working, failing at %d", d, want)
	}
	if got := g.ArrayState(0); got != ArrayDegraded {
		t.Errorf("array with a disk not in sync: %s, want degraded", got)
	}
}

// A RAID 1 of two is degraded on one failure, its box serving as before,
// and lost on two, its box down with cause array_lost; nothing announces
// either.
//
// @test-link [[rule_array_levels_and_states]]
// @test-link [[req_parts_and_failures]]
// @test-link [[rule_box_changes_unannounced]]
// @test-link [[specification_box_cause]]
func TestRAID1DegradesThenIsLost(t *testing.T) {
	g := newHardwareGame(t, Options{})
	g.outbox = noticeOutbox{}
	eg := eventGame(g)
	if g.ArrayState(0) != ArrayOK || g.ArrayState(1) != "" {
		t.Fatalf("arrays at the start: %q, %q; want ok and none", g.ArrayState(0), g.ArrayState(1))
	}
	if !eg.FailPart(partD1) {
		t.Fatal("d1 failed without effect")
	}
	if g.ArrayState(0) != ArrayDegraded || g.BoxState(0) != registry.BoxUp || g.BoxCause(0) != "" {
		t.Errorf("one disk failed: %s, box %v, cause %q; want degraded, up, none", g.ArrayState(0), g.BoxState(0), g.BoxCause(0))
	}
	eg.FailPart(partD2)
	if g.ArrayState(0) != ArrayLost || g.BoxState(0) != registry.BoxDown || g.BoxCause(0) != causeArrayLost {
		t.Errorf("both failed: %s, box %v, cause %q; want lost, down, array_lost", g.ArrayState(0), g.BoxState(0), g.BoxCause(0))
	}
	if g.fleet.Pending(0) != -1 {
		t.Errorf("a box down for a lost array returns at %d", g.fleet.Pending(0))
	}
	if g.outbox.Len() != 0 {
		t.Errorf("notices %+v, want none", g.outbox.Pending())
	}
}

// A lone disk's failure loses its array.
//
// @test-link [[rule_array_levels_and_states]]
func TestSingleDiskFailureLosesTheArray(t *testing.T) {
	g := newHardwareGame(t, Options{},
		"level: raid1", "level: single",
		"            - {id: d2, model: hdd-4tb-nas, installed: \"2025-03-01T00:00:00Z\"}\n", "")
	eventGame(g).FailPart(partD1)
	if g.ArrayState(0) != ArrayLost || g.BoxState(0) != registry.BoxDown || g.BoxCause(0) != causeArrayLost {
		t.Errorf("the lone disk failed: %s, box %v, cause %q; want lost, down, array_lost",
			g.ArrayState(0), g.BoxState(0), g.BoxCause(0))
	}
}

// A box whose only power supply failed is down with cause part; a restart
// by hand, the player on its site, boots it for its boot time and it goes
// back down, unannounced; a replaced power supply boots it, and it comes
// up.
//
// @test-link [[req_parts_and_failures]]
// @test-link [[rule_site_box_states]]
// @test-link [[specification_box_cause]]
// @test-link [[api_hardware_game_surface]]
// @test-link [[rule_restart_on_a_site_box]]
func TestOnlyPowerSupplyFailed(t *testing.T) {
	g := newHardwareGame(t, Options{}, playerOn("office")...)
	if _, err := g.Step(60, false); err != nil {
		t.Fatal(err)
	}
	eg := eventGame(g)
	eg.FailPart(partP1)
	if g.BoxState(0) != registry.BoxDown || g.BoxCause(0) != causePart {
		t.Fatalf("p1 failed: box %v, cause %q; want down, part", g.BoxState(0), g.BoxCause(0))
	}
	g.TakeNotices()
	boot := clk.Seconds(g.fleet.BootTime(0))
	g.Queue(restart("app"))
	if _, err := g.Step(1, false); err != nil {
		t.Fatal(err)
	}
	if g.BoxState(0) != registry.BoxRestarting || g.BoxCause(0) != "" {
		t.Fatalf("restarted: box %v, cause %q; want restarting, none", g.BoxState(0), g.BoxCause(0))
	}
	g.TakeNotices()
	if _, err := g.Step(boot, false); err != nil {
		t.Fatal(err)
	}
	if g.BoxState(0) != registry.BoxDown || g.BoxCause(0) != causePart || g.fleet.Pending(0) != -1 {
		t.Errorf("after the boot: box %v, cause %q, return at %d; want down, part, none",
			g.BoxState(0), g.BoxCause(0), g.fleet.Pending(0))
	}
	if n := g.TakeNotices(); len(n) != 0 {
		t.Errorf("notices %+v, want none", n)
	}
	eg.ReplacePart(partP1, "psu-550w")
	if g.BoxState(0) != registry.BoxRestarting || g.fleet.Pending(0) != g.tick+boot {
		t.Fatalf("p1 replaced: box %v, up at %d; want restarting until %d", g.BoxState(0), g.fleet.Pending(0), g.tick+boot)
	}
	if _, err := g.Step(boot+1, false); err != nil {
		t.Fatal(err)
	}
	if g.BoxState(0) != registry.BoxUp {
		t.Errorf("after the boot: box %v, want up", g.BoxState(0))
	}
}

// A box down for a lost array and a failed power supply has cause
// array_lost (MS v0.4 §5's precedence); a replaced power supply does not
// boot it.
//
// @test-link [[specification_box_cause]]
// @test-link [[rule_omniscient_box_cause]]
func TestArrayLostComesBeforePart(t *testing.T) {
	g := newHardwareGame(t, Options{})
	eg := eventGame(g)
	for _, p := range []int{partP1, partD1, partD2} {
		eg.FailPart(p)
	}
	if g.BoxCause(0) != causeArrayLost {
		t.Errorf("cause %q, want array_lost", g.BoxCause(0))
	}
	eg.ReplacePart(partP1, "psu-550w")
	if g.BoxState(0) != registry.BoxDown || g.BoxCause(0) != causeArrayLost {
		t.Errorf("p1 replaced: box %v, cause %q; want down, array_lost", g.BoxState(0), g.BoxCause(0))
	}
}

// A box with no site, crashed, has cause crash, and none once up again; a
// site box crashed with its parts working has cause crash.
//
// @test-link [[specification_box_cause]]
func TestCrashCause(t *testing.T) {
	g := newHardwareGame(t, Options{})
	for _, i := range []int{0, 1} {
		if g.BoxCause(i) != "" {
			t.Errorf("box %d up: cause %q", i, g.BoxCause(i))
		}
		g.changeBox(i, registry.BoxChange{To: registry.BoxDown}, g.tick, false)
		if g.BoxCause(i) != causeCrash {
			t.Errorf("box %d crashed: cause %q, want crash", i, g.BoxCause(i))
		}
	}
}

// A scripted part_failure fails its part at its tick; one on a part
// already failed fires without effect.
//
// @test-link [[rule_part_failure_event]]
// @test-link [[api_hardware_game_surface]]
func TestScriptedPartFailure(t *testing.T) {
	g := newHardwareGame(t, Options{}, fixtureEvents,
		partFailures("d1", "2027-01-04T01:00:00Z", "d1", "2027-01-04T02:00:00Z"))
	if _, err := g.Step(3*3600, false); err != nil {
		t.Fatal(err)
	}
	ev := g.Events()
	if ev[0].Target != "d1" || ev[0].Outcome != EventFiredWithEffect || ev[1].Outcome != EventFiredWithoutEffect {
		t.Errorf("events %+v; want d1's first with effect, its second without", ev)
	}
	if p := g.Parts()[partD1]; !p.Failed || p.Failure != -1 {
		t.Errorf("d1: %+v, want failed, nothing pending", p)
	}
	if g.ArrayState(0) != ArrayDegraded {
		t.Errorf("array %s, want degraded", g.ArrayState(0))
	}
}

// A drawn failure applies at its tick, through the queue's completion
// class, and not before.
//
// @test-link [[specification_hardware_instants_queue]]
// @test-link [[rule_hardware_instants_order_in_a_tick]]
func TestDrawnFailureAppliesAtItsTick(t *testing.T) {
	g := newHardwareGame(t, Options{WithoutFailureDraws: true})
	g.forcePartPending(partP1, 500)
	g.afterSite(0)
	if _, err := g.Step(500, false); err != nil {
		t.Fatal(err)
	}
	if g.Parts()[partP1].Failed || g.BoxState(0) != registry.BoxUp {
		t.Fatal("p1 failed before its tick")
	}
	if _, err := g.Step(1, false); err != nil {
		t.Fatal(err)
	}
	if !g.Parts()[partP1].Failed || g.BoxState(0) != registry.BoxDown || g.hardware.Reads().Next() == 500 {
		t.Errorf("at its tick: p1 %+v, box %v, next %d; want failed, down, moved on", g.Parts()[partP1], g.BoxState(0), g.hardware.Reads().Next())
	}
}

// Hardware instants are completions after the boxes' own, by kind, then
// in the part list's order; a box's restart finishing and its part failing
// on one tick apply the restart first.
//
// @test-link [[specification_hardware_instants_queue]]
// @test-link [[rule_hardware_instants_order_in_a_tick]]
func TestHardwareInstantsOrder(t *testing.T) {
	g := newHardwareGame(t, Options{WithoutFailureDraws: true})
	g.forceBoxPending(0, 700)
	g.forceBoxPending(1, 700)
	g.forcePartPending(partP1, 700)
	g.forcePartPending(partD1, 700)
	g.afterSite(0)
	var got []entry
	for _, e := range g.due(700) {
		if e.class() == classCompletion {
			got = append(got, e)
		}
	}
	want := []entry{
		{kind: entryCompletion, seq: 0, gen: g.fleet.Gen(0)},
		{kind: entryCompletion, seq: 1, gen: g.fleet.Gen(1)},
		{kind: entryFailure, seq: partD1},
		{kind: entryFailure, seq: partP1},
	}
	if !slices.Equal(got, want) {
		t.Errorf("completions %+v, want %+v", got, want)
	}
	if g.hardware.Reads().Next() != 700 || len(g.due(699)) != 0 {
		t.Errorf("next %d, due at 699 %v; want 700 and nothing", g.hardware.Reads().Next(), g.due(699))
	}
}

// With WithoutFailureDraws no drawn failure is pending, after a repair
// either, and every event's tick is the same as without it.
//
// @test-link [[specification_run_without_drawn_failures]]
// @test-link [[rule_validator_runs_with_hardware]]
func TestWithoutFailureDraws(t *testing.T) {
	with := newHardwareGame(t, Options{})
	without := newHardwareGame(t, Options{WithoutFailureDraws: true})
	eventGame(without).ReplacePart(partD1, "hdd-4tb-nas")
	for _, p := range without.Parts() {
		if p.Failure != -1 {
			t.Errorf("part %s fails at %d", p.ID, p.Failure)
		}
	}
	if without.hardware.Reads().Next() != -1 {
		t.Errorf("earliest pending instant %d, want none", without.hardware.Reads().Next())
	}
	a, b := with.Events(), without.Events()
	for i := range a {
		if a[i].Tick != b[i].Tick {
			t.Errorf("event %s at %d, without draws at %d", a[i].ID, a[i].Tick, b[i].Tick)
		}
	}
}

// A game with hardware restores from its encoding to a state that encodes
// to the same bytes: generations, pending failures, an installed part and
// the arrays included; a value out of range is refused.
//
// @test-link [[specification_hardware_state_section]]
// @test-link [[rule_state_encoded_only_when_present]]
func TestHardwareSectionRoundTrips(t *testing.T) {
	s, set := loadHardware(t)
	g, err := New(s, set, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.Step(7200, false); err != nil {
		t.Fatal(err)
	}
	eg := eventGame(g)
	eg.FailPart(partD1)
	eg.ReplacePart(partD1, "hdd-4tb-nas")
	eg.FailPart(partLine1)
	eg.InstallPart("p2", registry.PlaceBox, 0, "psu-550w")
	eg.FailPart(partP1)
	if _, err := g.Step(60, false); err != nil {
		t.Fatal(err)
	}
	state, outputs := g.Encode(), g.EncodeOutputs()
	r, err := Restore(s, set, state, outputs)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(r.Encode(), state) || !slices.Equal(r.Parts(), g.Parts()) || r.hardware.Reads().Next() != g.hardware.Reads().Next() {
		t.Fatalf("restored parts %+v, want %+v", r.Parts(), g.Parts())
	}
	if r.BoxState(0) != registry.BoxUp || r.ArrayState(0) != ArrayDegraded {
		t.Errorf("restored box %v, array %s; want up on p2, degraded", r.BoxState(0), r.ArrayState(0))
	}
	// The second disk out of service too: an array beyond its tolerance
	// that is not lost is refused.
	g.forceInSync(0, 1, false)
	bad := g.Encode()
	if _, err := Restore(s, set, bad, outputs); err == nil {
		t.Error("an array beyond its tolerance, not lost, was restored")
	}
}

// A game without a hardware block has no hardware and no pending instant.
//
// @test-link [[rule_state_encoded_only_when_present]]
func TestNoHardwareWithoutTheBlock(t *testing.T) {
	s, set := loadBenchFixture(t)
	g, err := New(s, set, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if g.hardware.Reads().HasHardware() || g.hardware.Reads().Next() != -1 || g.Parts() != nil || g.ArrayState(0) != "" {
		t.Error("a game without hardware has some")
	}
	if slices.Contains(g.optional, hardwareSection) {
		t.Error("a game without hardware encodes its section")
	}
}

// fastDisks makes the fixture's disks fail at 99.99% a year under either
// preset, and its seed one under which its six weeks draw both disks'
// failures.
var fastDisks = []string{"seed: 4242", "seed: 3", "    - {use: hdd-4tb-nas}\n",
	"    - {use: hdd-4tb-nas, failure: {modern: [{from: 0d, afr: 99.99}], harsh: [{from: 0d, afr: 99.99}]}}\n"}

// The validator reads each drawn failure of a run, in the order they
// happen, with its instant, its part and its effect: a mirror's first disk
// degrades the array, its second loses it; a scripted failure is not
// drawn, and a run without drawn failures has none.
//
// @test-link [[rule_validator_runs_with_hardware]]
// @test-link [[rule_validator_report_contents]]
func TestDrawnFailures(t *testing.T) {
	g := newHardwareGame(t, Options{}, append(slices.Clone(fastDisks), "events:\n", partFailures("p1", "2027-01-05T00:00:00Z"))...)
	due := map[string]int64{}
	for i := range g.hardware.Reads().PartCount() {
		if at := g.hardware.Reads().PartPending(i); at >= 0 {
			due[g.hardware.Reads().PartID(i)] = at
		}
	}
	if due["d1"] == 0 || due["d2"] == 0 {
		t.Fatalf("the disks' failures %v; want both drawn within the game", due)
	}
	step(t, g, g.EndTick())
	fs := g.DrawnFailures()
	if len(fs) != 2 {
		t.Fatalf("drawn failures %+v; want the two disks'", fs)
	}
	first, second := "d1", "d2"
	if due["d2"] < due["d1"] {
		first, second = second, first
	}
	want := []PartFailure{{Tick: due[first], Part: first, Effect: FailureArrayDegraded}, {Tick: due[second], Part: second, Effect: FailureArrayLost}}
	if !slices.Equal(fs, want) {
		t.Errorf("drawn failures %+v; want %+v", fs, want)
	}

	none := newHardwareGame(t, Options{WithoutFailureDraws: true}, fastDisks...)
	step(t, none, none.EndTick())
	if fs := none.DrawnFailures(); len(fs) != 0 {
		t.Errorf("without drawn failures: %+v", fs)
	}
}

// Each part kind's failure has its effect: a power supply with another
// working leaves the box up, the last one takes it down; a line takes its
// site offline, a switch makes it unreachable, a UPS leaves the next cut
// uncovered.
//
// @test-link [[rule_validator_runs_with_hardware]]
func TestFailureEffects(t *testing.T) {
	g := newHardwareGame(t, Options{WithoutFailureDraws: true}, edits(
		officeWith("sw1", "switch-8p", "sw2", "switch-8p", "line1", "isp-pro", "line2", "isp-pro", "ups1", "ups-1500va"),
		[]string{"psus: [{id: p1, model: psu-550w}]", "psus: [{id: p1, model: psu-550w}, {id: p2, model: psu-550w}]"})...)
	for _, c := range []struct {
		part   string
		effect FailureEffect
	}{
		{"p1", FailureNone}, {"p2", FailureBoxDown},
		{"sw1", FailureNone}, {"sw2", FailureSiteUnreachable},
		{"line1", FailureNone}, {"line2", FailureSiteOffline},
		{"ups1", FailureUPSDown},
		{"d1", FailureArrayDegraded}, {"d2", FailureArrayLost},
	} {
		i, _ := g.hardware.Reads().PartIndex(c.part)
		if !(&entryGame{g: g}).FailPart(i) {
			t.Fatalf("%s: already failed", c.part)
		}
		if got := g.failureEffect(i); got != c.effect {
			t.Errorf("%s fails: effect %q; want %q", c.part, got, c.effect)
		}
	}
}
