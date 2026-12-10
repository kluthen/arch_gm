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
			out = append(out, e.Kind+"@"+strconv.FormatInt(e.Tick, 10))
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
