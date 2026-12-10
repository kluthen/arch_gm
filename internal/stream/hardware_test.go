package stream

import (
	"encoding/json"
	"os"
	"slices"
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

// Every frame of a game with a hardware block carries hardware_rev, the
// same in both views: a disk failing on the office the sensor watches moves
// it, the player's swap and rebuild move it again. rebuild_array's action
// message carries the rebuild it started, with its up_at. Every message
// validates against the committed stream schema.
//
// @test-link [[rule_hardware_rev_moves_on_known_change]]
// @test-link [[specification_v04_view_documents]]
// @test-link [[specification_state_stream]]
func TestFramesCarryHardwareRev(t *testing.T) {
	set := registries(t)
	s := hardwareSession(t, set,
		`  - {id: disk-dies, kind: part_failure, target: d1, timing: {at: "2027-01-04T00:30:00Z"}, expect: felt}
`)
	if _, err := s.Step(3600, false); err != nil {
		t.Fatal(err)
	}
	for _, a := range []struct {
		kind, target string
		params       map[string]json.RawMessage
	}{
		{"swap_part", "d1", map[string]json.RawMessage{"model": json.RawMessage(`"hdd-4tb-nas"`), "by": json.RawMessage(`"contractor"`)}},
		{"rebuild_array", "app", map[string]json.RawMessage{}},
	} {
		if _, err := s.Act(a.kind, a.target, a.params); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Step(1, false); err != nil {
			t.Fatal(err)
		}
	}
	doc := playToEnd(t, s)
	revs := map[view.View][]int64{}
	for _, v := range []view.View{view.Player, view.Omniscient} {
		msgs, _, _ := cut(t, set, doc, v, 15*time.Minute)
		for _, f := range frames(msgs) {
			if f.HardwareRev == nil {
				t.Fatalf("%s frame at %d: no hardware_rev", v, f.Tick)
			}
			revs[v] = append(revs[v], *f.HardwareRev)
		}
		rebuild := false
		for _, m := range msgs {
			if a, ok := m.(*Action); ok && a.Kind == "rebuild_array" {
				rebuild = a.UpAt != "" && a.StartedTick != nil && *a.StartedTick == a.Tick && a.DoneTick != nil
			}
		}
		if !rebuild {
			t.Errorf("%s stream: rebuild_array's message without its rebuild", v)
		}
		validate(t, msgs)
	}
	p := revs[view.Player]
	if !slices.Equal(p, revs[view.Omniscient]) {
		t.Errorf("hardware_rev: player %v, omniscient %v", p, revs[view.Omniscient])
	}
	// Frames end at 00:15, 00:30, 00:45 (the failure applied), 01:00 and
	// 01:15 (the swap and the rebuild).
	if len(p) < 5 || p[0] != p[1] || p[2] <= p[1] || p[4] <= p[3] {
		t.Errorf("hardware_rev %v: want it moved by the failure and the repair", p)
	}
}

// validate checks every message against the committed stream schema.
func validate(t *testing.T, msgs []Message) {
	t.Helper()
	raw, err := os.ReadFile("../../schema/stream-v1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var sch map[string]any
	if err := json.Unmarshal(raw, &sch); err != nil {
		t.Fatal(err)
	}
	for _, m := range msgs {
		data, err := Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		if errs := check(sch, sch, decode(t, string(data)), ""); errs != nil {
			t.Fatalf("%.300s: %v", data, errs)
		}
	}
}

// The stream schema declares each v0.4 notice kind with its fields, in
// order (MS v0.4 §12.3 items 8 and 16), and action_started's up_at, which
// a reinstall carries.
//
// @test-link [[specification_v04_view_documents]]
// @test-link [[rule_hardware_notice_kinds]]
func TestHardwareNoticeKindsInTheSchema(t *testing.T) {
	ticket := []string{"ticket", "supplier", "supplier_kind", "supplier_label", "part", "part_label", "status"}
	part := []string{"part", "part_label", "model", "model_label"}
	want := map[string][]string{
		"arrived_on_site":    {"site"},
		"parts_delivered":    {"site", "model", "model_label", "count"},
		"part_swapped":       append(slices.Clone(part), "by", "[site|box]"),
		"part_installed":     append(slices.Clone(part), "by", "[site|box]"),
		"line_installed":     append(slices.Clone(part), "site"),
		"rebuild_started":    {"box", "ends"},
		"rebuild_finished":   {"box"},
		"rebuild_failed":     {"box", "cause"},
		"reinstall_finished": {"box"},
		"action_failed":      {"kind", "target", "reason"},
		"ticket_opened":      append(slices.Clone(ticket), "expected_by"),
		"ticket_updated":     ticket,
		"ticket_resolved":    ticket,
		"action_started":     {"kind", "target", "[size|up_at]"},
	}
	raw, err := os.ReadFile("../../schema/stream-v1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var sch struct {
		Defs map[string]struct {
			OneOf []struct {
				Properties struct {
					Kind   struct{ Const string }
					Fields struct {
						PrefixItems []struct {
							Properties struct{ Name struct{ Const string } }
						}
						Items any
					}
				}
			}
		} `json:"$defs"`
	}
	if err := json.Unmarshal(raw, &sch); err != nil {
		t.Fatal(err)
	}
	got := map[string][]string{}
	for _, k := range sch.Defs["notice"].OneOf {
		var names []string
		for _, p := range k.Properties.Fields.PrefixItems {
			names = append(names, p.Properties.Name.Const)
		}
		if items, ok := k.Properties.Fields.Items.(map[string]any); ok {
			enum := items["properties"].(map[string]any)["name"].(map[string]any)["enum"].([]any)
			var opt []string
			for _, e := range enum {
				opt = append(opt, e.(string))
			}
			names = append(names, "["+strings.Join(opt, "|")+"]")
		}
		got[k.Properties.Kind.Const] = names
	}
	for kind, fields := range want {
		if !slices.Equal(got[kind], fields) {
			t.Errorf("%s: fields %v, want %v", kind, got[kind], fields)
		}
	}
}
