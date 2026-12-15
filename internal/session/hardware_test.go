package session

import (
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/view"
)

// handsAction stands in for a swap: an action needing hands on any part,
// applying nothing.
type handsAction struct{}

func (handsAction) Available(bool) bool { return false }
func (handsAction) Apply(registry.Game, int, registry.Block) {
	panic("a hardware action applied to a box")
}
func (handsAction) Targets() []registry.TargetKind { return []registry.TargetKind{registry.TargetPart} }
func (handsAction) AvailableOn(registry.HardwareView, registry.TargetKind, int) bool {
	return true
}
func (handsAction) ApplyOn(registry.Game, registry.TargetKind, int, registry.Block) {}

// hardwareSet is the build's set with handsAction, as hands.
func hardwareSet(t *testing.T) *registry.Set {
	t.Helper()
	set := registries(t)
	err := set.Actions.Register(registry.Entry[registry.Action]{Name: "hands", Impl: handsAction{},
		Params: registry.Spec{{Name: registry.ParamBy, Type: registry.Enum, Doc: "Who.",
			Values: []string{registry.DoerSelf, registry.DoerRemoteHands, registry.DoerContractor}}}})
	if err != nil {
		t.Fatal(err)
	}
	return set
}

// hardwareSession is first-server with hardware, the office with remote
// hands at 60.00, go_on_site and hands available.
func hardwareSession(t *testing.T, set *registry.Set) *Session {
	t.Helper()
	cat, faults, err := scenario.ReadCatalogue(set, "../../hardware")
	if err != nil || faults != nil {
		t.Fatalf("the catalogue: %v %v", err, faults)
	}
	data, err := os.ReadFile("../../testdata/scenarios/valid/first-server-hardware/scenario.yaml")
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(data), "  actions: [restart]\n", "  actions: [restart, go_on_site, hands]\n", 1)
	text = strings.Replace(text, "      travel: {time: 40m, cost: \"6.00\"}\n",
		"      travel: {time: 40m, cost: \"6.00\"}\n      remote_hands: {cost: \"60.00\"}\n", 1)
	sc, err := scenario.Load(set, []byte(text), scenario.Input{Hardware: cat})
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(set, sc)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// hardwareCosts are the ledger's trips and interventions, as kind@tick.
func hardwareCosts(s *Session) []string {
	var out []string
	for _, e := range s.Ledger(0) {
		if e.Kind == ledger.KindTravel || e.Kind == ledger.KindRemoteHandsFee {
			out = append(out, string(e.Kind)+"@"+strconv.FormatInt(e.Tick, 10))
		}
	}
	return out
}

// An action needing hands sent without by takes the listing's default
// doer, and is logged without it; a second action on the same part in the
// tick is already_pending, whatever its kind, and one on another target
// is accepted; a replay of the save applies the same at the same ticks.
//
// @test-link [[api_hardware_action_entries]]
// @test-link [[api_hardware_listing_options]]
// @test-link [[rule_one_action_per_box_or_rule_per_tick]]
func TestHardwareActionsDefaultDoerAndPending(t *testing.T) {
	set := hardwareSet(t)
	s := hardwareSession(t, set)
	if _, err := s.Act("hands", "d1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Act("hands", "d1", map[string]json.RawMessage{"by": json.RawMessage(`"self"`)}); code(err) != CodeAlreadyPending {
		t.Fatalf("a second action on d1: %v", err)
	}
	if _, err := s.Act("hands", "d2", map[string]json.RawMessage{"by": json.RawMessage(`"self"`)}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Act("go_on_site", "office", nil); code(err) != CodeActionUnavailable {
		t.Fatalf("go_on_site with a trip accepted: %v", err)
	}
	step(t, s, 2401)
	want := []string{"remote_hands_fee@0", "travel@0"}
	if got := hardwareCosts(s); !slices.Equal(got, want) {
		t.Fatalf("costs %v, want %v", got, want)
	}
	doc := s.Save()
	if p := doc.Actions[0].Params; len(p) != 0 {
		t.Errorf("the action sent without by logged with %v", p)
	}
	r, err := Replay(set, doc, ReplayOptions{Verify: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := hardwareCosts(r); !slices.Equal(got, want) {
		t.Errorf("replayed costs %v, want %v", got, want)
	}
}

// partFailure is partsSession's edit adding a part_failure of part at
// 00:30 on the first day, rebuild_array available.
func partFailure(part string) [][2]string {
	return [][2]string{
		{"  actions: [restart, go_on_site, order_part, swap_part, install_part, open_ticket]\n",
			"  actions: [restart, go_on_site, order_part, swap_part, install_part, open_ticket, rebuild_array]\n"},
		{"events:\n", "events:\n  - {id: dies, kind: part_failure, target: " + part + ", timing: {at: \"2027-01-04T00:30:00Z\"}, expect: felt}\n"},
	}
}

// The player's rebuild shows on the box from the tick its rebuild_array
// was logged, and on its array with the progress from that start.
//
// @test-link [[rule_hardware_work_shown_on_box]]
// @test-link [[specification_v04_view_documents]]
func TestStateRebuildStartAndProgress(t *testing.T) {
	s := partsSession(t, "hdd-4tb-nas: 1", partFailure("d1")...)
	step(t, s, 3600)
	if _, err := s.Act("swap_part", "d1", raw("model", `"hdd-4tb-nas"`)); err != nil {
		t.Fatal(err)
	}
	for range 7 * 24 {
		if d1Working(s) {
			break
		}
		step(t, s, 3600)
	}
	if !d1Working(s) {
		t.Fatal("d1 not swapped within a week")
	}
	if _, err := s.Act("rebuild_array", "app", nil); err != nil {
		t.Fatal(err)
	}
	start := s.Tick()
	step(t, s, 1)
	a := s.State(view.Player).Boxes[0].Action
	if a == nil || a.Kind != workRebuild || a.StartedTick != start || a.DoneTick <= start+2 {
		t.Fatalf("app's action %+v, want a rebuild from %d", a, start)
	}
	step(t, s, (a.DoneTick-start)/2)
	arr := s.State(view.Player).Inventory[0].Arrays[0]
	want := (s.Tick() - start) * 100 / (a.DoneTick - start)
	if arr.Rebuild == nil || arr.Rebuild.Progress != want || want <= 0 {
		t.Errorf("app's array rebuild %+v, want %d%%", arr.Rebuild, want)
	}
}

// d1Working tells whether the disk d1 works, as the omniscient view sees it.
func d1Working(s *Session) bool {
	for _, inv := range s.State(view.Omniscient).Inventory {
		for _, p := range inv.Parts {
			if p.ID == "d1" {
				return p.Status != nil && *p.Status == "working"
			}
		}
	}
	return false
}

// With the office's line down, an observable of the app server reads no
// data as the player holds it and its readings in the omniscient view; a
// game with hardware has a hardware_rev, one without none.
//
// @test-link [[rule_player_reaches_site_box]]
// @test-link [[rule_hardware_rev_moves_on_known_change]]
func TestReadInEachViewAndHardwareRev(t *testing.T) {
	s := partsSession(t, "", partFailure("line1")...)
	step(t, s, 3600)
	player := map[string]Observable{}
	for _, o := range s.Observables(view.Player) {
		player[o.Name] = o
	}
	split := ""
	for _, o := range s.Observables(view.Omniscient) {
		p, ok := player[o.Name]
		if !ok || !strings.HasPrefix(o.Name, "app.") {
			continue
		}
		if _, seen := s.Read(p); seen {
			continue
		}
		if _, real := s.Read(o); real {
			split = o.Name
			break
		}
	}
	if split == "" {
		t.Error("no app observable reads no data for the player and data in the omniscient view")
	}
	if _, ok := s.HardwareRev(); !ok {
		t.Error("a game with hardware has no hardware_rev")
	}
	if _, ok := newSession(t, firstScenario).HardwareRev(); ok {
		t.Error("a game without hardware has a hardware_rev")
	}
}
