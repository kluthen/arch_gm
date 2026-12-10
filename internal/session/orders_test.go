package session

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/avail"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/view"
)

// partsSession is first-server with hardware and the hardware actions
// available, the app server under a support contract, the office's shelf
// holding the spares given (a flow mapping's body) and the annex, a second
// office with its line, an hour away.
func partsSession(t *testing.T, spares string, more ...[2]string) *Session {
	t.Helper()
	set := registries(t)
	cat, faults, err := scenario.ReadCatalogue(set, "../../hardware")
	if err != nil || faults != nil {
		t.Fatalf("the catalogue: %v %v", err, faults)
	}
	data, err := os.ReadFile("../../testdata/scenarios/valid/first-server-hardware/scenario.yaml")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, e := range append([][2]string{
		{"  actions: [restart]\n", "  actions: [restart, go_on_site, order_part, swap_part, install_part, open_ticket]\n"},
		{"    - {use: isp-pro}\n", "    - {use: isp-pro}\n    - {use: support-nbd}\n"},
		{"psus: [{id: p1, model: psu-550w}]", "psus: [{id: p1, model: psu-550w}]\n        support: support-nbd"},
		{"        - {id: line1, model: isp-pro}\n", "        - {id: line1, model: isp-pro}\n      spares: {" + spares + "}\n" +
			"    - id: annex\n      kind: office\n      label: \"The annex\"\n      utc_offset: \"+01:00\"\n" +
			"      travel: {time: 1h, cost: \"8.00\"}\n      parts:\n        - {id: line2, model: isp-pro}\n" +
			"      spares: {hdd-4tb-nas: 1}\n"},
	}, more...) {
		if strings.Count(text, e[0]) != 1 {
			t.Fatalf("%q is not in the fixture once", e[0])
		}
		text = strings.Replace(text, e[0], e[1], 1)
	}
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

func raw(pairs ...string) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	for k := 0; k+1 < len(pairs); k += 2 {
		out[pairs[k]] = json.RawMessage(pairs[k+1])
	}
	return out
}

// order_part lists each model with its max_count: 2 for a disk with 18
// on the shelf, none at all for one at 20; a count above it is refused
// with invalid_params, one within accepted.
//
// @test-link [[api_hardware_listing_options]]
// @test-link [[rule_order_part_action]]
func TestOrderPartMaxCount(t *testing.T) {
	s := partsSession(t, "hdd-4tb-nas: 18, psu-550w: 20")
	a, ok := s.Actions(view.Player).Find("order_part", "office")
	if !ok {
		t.Fatal("order_part not listed on the office")
	}
	most := map[string]int64{}
	for _, o := range a.Params["model"].Values {
		if o.MaxCount == nil || o.LeadTime == nil || o.Price == "" || o.Label == "" {
			t.Fatalf("a model option without its figures: %+v", o)
		}
		most[o.ID] = *o.MaxCount
	}
	if len(most) != 1 || most["hdd-4tb-nas"] != 2 {
		t.Errorf("max counts %v, want the disk's 2 alone, the power supply at the limit not listed", most)
	}
	if _, err := s.Act("order_part", "office", raw("model", `"hdd-4tb-nas"`, "count", "3")); code(err) != CodeInvalidParams {
		t.Fatalf("a count of 3: %v", err)
	}
	if _, err := s.Act("order_part", "office", raw("model", `"psu-550w"`, "count", "1")); code(err) != CodeInvalidParams {
		t.Fatalf("a model at the limit: %v", err)
	}
	if _, err := s.Act("order_part", "office", raw("model", `"hdd-4tb-nas"`, "count", "2")); err != nil {
		t.Fatal(err)
	}
}

// A swap_part and an open_ticket on the same part in one tick: the second
// is refused with already_pending.
//
// @test-link [[api_hardware_action_entries]]
// @test-link [[rule_one_action_per_box_or_rule_per_tick]]
func TestSwapAndTicketOnOnePartPending(t *testing.T) {
	s := partsSession(t, "hdd-4tb-nas: 1")
	if _, err := s.Act("swap_part", "d1", raw("model", `"hdd-4tb-nas"`)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Act("open_ticket", "d1", nil); code(err) != CodeAlreadyPending {
		t.Fatalf("open_ticket after swap_part on d1: %v", err)
	}
}

// While travelling, by self is offered on the destination's parts, its
// delay the travel left and its cost 0.00, and not on another site's; a
// swap with no doer available is not offered at all.
//
// @test-link [[rule_who_acts_on_a_repair]]
// @test-link [[api_hardware_listing_options]]
func TestSelfWhileTravellingOnlyAtTheDestination(t *testing.T) {
	s := partsSession(t, "hdd-4tb-nas: 1")
	if _, err := s.Act("go_on_site", "annex", nil); err != nil {
		t.Fatal(err)
	}
	step(t, s, 600)
	l := s.Actions(view.Player)
	if _, ok := l.Find("swap_part", "d1"); ok {
		t.Error("a swap on the office's disk offered while travelling to the annex, the office having no hands")
	}
	s2 := partsSession(t, "hdd-4tb-nas: 1")
	if _, err := s2.Act("go_on_site", "office", nil); err != nil {
		t.Fatal(err)
	}
	step(t, s2, 600)
	a, ok := s2.Actions(view.Player).Find("swap_part", "d1")
	if !ok {
		t.Fatal("no swap on the destination's disk")
	}
	want := []avail.Option{{ID: registry.DoerSelf, Delay: ptr(int64(2400 - 600)), Cost: "0.00"}}
	if got := a.Params["by"].Values; len(got) != 1 || got[0].ID != want[0].ID || *got[0].Delay != *want[0].Delay || got[0].Cost != want[0].Cost {
		t.Errorf("by %+v, want %+v", got, want)
	}
}

func ptr[T any](v T) *T { return &v }

// install_part naming a line's model with a by is refused invalid_params on
// every site: on the annex, whose entry lists lines only and no by, and on
// the office, whose entry lists by for its spare UPS; without by, the line
// is accepted on both (spec D374).
//
// @test-link [[api_hardware_action_entries]]
// @test-link [[api_hardware_listing_options]]
func TestInstallLineRefusesBy(t *testing.T) {
	ups := [2]string{"    - {use: support-nbd}\n", "    - {use: support-nbd}\n    - {use: ups-1500va}\n"}
	for _, site := range []string{"annex", "office"} {
		t.Run(site, func(t *testing.T) {
			s := partsSession(t, "ups-1500va: 1", ups)
			a, ok := s.Actions(view.Player).Find("install_part", site)
			if !ok {
				t.Fatalf("install_part not listed on %s", site)
			}
			if _, by := a.Params["by"]; by != (site == "office") {
				t.Fatalf("install_part on %s: params %+v", site, a.Params)
			}
			_, err := s.Act("install_part", site, raw("model", `"isp-pro"`, "by", `"self"`))
			if e, ok := err.(*Error); !ok || e.Code != CodeInvalidParams || e.Path != "params.by" {
				t.Fatalf("a line by self on %s: %v, want invalid_params at params.by", site, err)
			}
			if _, err := s.Act("install_part", site, raw("model", `"isp-pro"`)); err != nil {
				t.Fatalf("a line without by on %s: %v", site, err)
			}
		})
	}
}
