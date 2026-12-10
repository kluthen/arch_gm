package stream

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/save"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// uiHardware is the UI's hardware fixture: an office the hardware_health
// sensor watches, with the app server; a shared colo it does not, with
// the database.
const uiHardware = "../../testdata/scenarios/ui/ui-hardware/scenario.yaml"

// hardwareSession is a session of uiHardware ended on its first day at
// 06:00 UTC, with the events given and the hardware actions available.
func hardwareSession(t *testing.T, set *registry.Set, events string) *session.Session {
	t.Helper()
	cat, faults, err := scenario.ReadCatalogue(set, "../../hardware")
	if err != nil || faults != nil {
		t.Fatalf("the catalogue: %v %v", err, faults)
	}
	data, err := os.ReadFile(uiHardware)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, e := range [][2]string{
		{`end:   "2027-02-15T00:00:00Z"`, `end:   "2027-01-04T06:00:00Z"`},
		{"actions: [restart]", "actions: [restart, swap_part, rebuild_array]"},
		{"events: []\n", "events:\n" + events},
	} {
		if strings.Count(text, e[0]) != 1 {
			t.Fatalf("edit %q", e[0])
		}
		text = strings.Replace(text, e[0], e[1], 1)
	}
	sc, err := scenario.Load(set, []byte(text), scenario.Input{Hardware: cat})
	if err != nil {
		t.Fatal(err)
	}
	s, err := session.New(set, sc)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// playToEnd plays session s to its end and gives its save.
func playToEnd(t *testing.T, s *session.Session) *save.Document {
	t.Helper()
	for !s.Ended() {
		if _, err := s.Step(86400, false); err != nil {
			t.Fatal(err)
		}
	}
	return s.Save()
}

// The omniscient stream names, and its frames carry, the hardware
// observables of the office the sensor covers and none of the colo's,
// which it does not; the omniscient view still gives the colo's part
// statuses.
//
// @test-link [[specification_v04_view_documents]]
// @test-link [[rule_hardware_health_sensor]]
func TestUncoveredSiteHasNoHardwareObservable(t *testing.T) {
	set := registries(t)
	s := hardwareSession(t, set, "  []\n")
	if _, err := s.Step(60, false); err != nil {
		t.Fatal(err)
	}
	d := s.State(view.Omniscient)
	for _, p := range d.Inventory[1].Parts {
		if p.Status == nil {
			t.Errorf("omniscient view: the colo's %s has no status", p.ID)
		}
	}
	msgs, _, _ := cut(t, set, playToEnd(t, s), view.Omniscient, time.Hour)
	hello := msgs[0].(*Hello)
	names := map[string]bool{}
	for _, o := range hello.Observables {
		names[o.Name] = true
	}
	for _, name := range []string{"line1.status", "d1.status", "app.array", "office.power"} {
		if !names[name] {
			t.Errorf("hello: no %s", name)
		}
	}
	for _, f := range frames(msgs) {
		for name := range f.Observables {
			if strings.HasPrefix(name, "line2.") || strings.HasPrefix(name, "d3.") || strings.HasPrefix(name, "p2.") ||
				strings.HasPrefix(name, "db.array") || strings.HasPrefix(name, "colo.") {
				t.Fatalf("frame at %d: %s, of the colo the sensor does not cover", f.Tick, name)
			}
		}
		if _, ok := f.Observables["office.power"]; !ok {
			t.Fatalf("frame at %d: no office.power", f.Tick)
		}
	}
}

// With the player away and the office offline, the omniscient stream
// keeps the app server's readings and its hardware observables where the
// player's has no data.
//
// @test-link [[specification_v04_view_documents]]
// @test-link [[specification_state_stream]]
func TestOmniscientStreamReadsTheRealValues(t *testing.T) {
	set := registries(t)
	doc := playToEnd(t, hardwareSession(t, set,
		`  - {id: outage, kind: network_outage, target: office, timing: {at: "2027-01-04T01:00:00Z"}, params: {duration: 3h}, expect: felt}
`))
	at := func(v view.View) *Frame {
		msgs, _, _ := cut(t, set, doc, v, time.Hour)
		for _, f := range frames(msgs) {
			if f.Tick == 3*3600 {
				return f
			}
		}
		t.Fatalf("%s: no frame at 03:00", v)
		return nil
	}
	player, omni := at(view.Player), at(view.Omniscient)
	for _, name := range []string{"app.cpu", "d1.status"} {
		if r := player.Observables[name]; r.Last != nil {
			t.Errorf("player frame: %s %v, want no data", name, *r.Last)
		}
		if r := omni.Observables[name]; r.Last == nil || r.NodataMinutes != 0 {
			t.Errorf("omniscient frame: %s %+v, want its readings", name, r)
		}
	}
}

// The player's rebuild shows on the box with the tick its rebuild_array
// applied and on its array with its progress and end; the omniscient view
// tells whether its read-error draw hit.
//
// @test-link [[rule_hardware_work_shown_on_box]]
// @test-link [[specification_v04_view_documents]]
func TestRebuildShownWithItsStartAndProgress(t *testing.T) {
	set := registries(t)
	s := hardwareSession(t, set,
		`  - {id: disk-dies, kind: part_failure, target: d1, timing: {at: "2027-01-04T00:30:00Z"}, expect: felt}
`)
	act := func(kind, target string, params map[string]json.RawMessage) {
		t.Helper()
		if _, err := s.Act(kind, target, params); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Step(1, false); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Step(3600, false); err != nil {
		t.Fatal(err)
	}
	act("swap_part", "d1", map[string]json.RawMessage{"model": json.RawMessage(`"hdd-4tb-nas"`), "by": json.RawMessage(`"contractor"`)})
	start := s.Tick()
	act("rebuild_array", "app", map[string]json.RawMessage{})
	d := s.State(view.Player)
	a := d.Boxes[0].Action
	if a == nil || a.Kind != "rebuild" || a.StartedTick != start || a.DoneTick <= start {
		t.Fatalf("app's action %+v, want a rebuild from %d", a, start)
	}
	if _, err := s.Step((a.DoneTick-start)/2, false); err != nil {
		t.Fatal(err)
	}
	d = s.State(view.Player)
	arr := d.Inventory[0].Arrays[0]
	want := (s.Tick() - start) * 100 / (a.DoneTick - start)
	if arr.State == nil || *arr.State != "rebuilding" || arr.Rebuild == nil || arr.Rebuild.Progress != want ||
		arr.Rebuild.Ends != a.UpAt {
		t.Errorf("app's array %+v, rebuild %+v; want rebuilding, %d%%, ends %s", arr, arr.Rebuild, want, a.UpAt)
	}
	if r := s.State(view.Omniscient).Omniscient.Hardware.Rebuilds; len(r) != 1 || r[0].Box != "app" {
		t.Errorf("omniscient rebuilds %+v", r)
	}
	for _, v := range []view.View{view.Player, view.Omniscient} {
		checkState(t, s.State(v))
	}
}

// checkState checks state document d against the committed API schema's
// state.
func checkState(t *testing.T, d view.Document) {
	t.Helper()
	raw, err := os.ReadFile("../../schema/api-v1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	state := root["$defs"].(map[string]any)["state"].(map[string]any)
	if errs := check(root, state, decode(t, string(data)), d.View); errs != nil {
		t.Errorf("the %s state does not validate: %v", d.View, errs)
	}
}
