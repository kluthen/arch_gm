package validate

import (
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// A customer_count asking more than its segment's customers at the start
// warns, unless an offer in the scenario can add customers to it: 75 of 50
// warns, 8 of 10 and 10 of 10 do not; an offer activating the segment, or
// adding an account or a push to it, lifts the warning, one on another
// segment does not; without a segment, every segment's start counts.
//
// @test-link [[rule_validator_warns_customer_count_above_start]]
func TestCustomerCountAboveStart(t *testing.T) {
	integer := func(n int64) registry.Value { return registry.Value{Type: registry.Integer, Int: n} }
	id := func(s string) registry.Value { return registry.Value{Type: registry.Identifier, Text: s} }
	segment := func(name string, n int64) scenario.Segment {
		return scenario.Segment{ID: name, Kind: "self_serve", Active: true, Params: registry.Block{"initial_customers": integer(n)}}
	}
	count := func(n int64, seg string) scenario.Objective {
		p := registry.Block{"at_least": integer(n)}
		if seg != "" {
			p["segment"] = id(seg)
		}
		return scenario.Objective{Kind: "customer_count", Params: p}
	}
	for _, c := range []struct {
		name        string
		obj         scenario.Objective
		effect, seg string // an offer's effect on a segment, or none
		warns       bool
	}{
		{"75 of 50", count(75, "shops"), "", "", true},
		{"8 of 10", count(8, "bakeries"), "", "", false},
		{"10 of 10", count(10, "bakeries"), "", "", false},
		{"61 of every segment's 60", count(61, ""), "", "", true},
		{"60 of every segment's 60", count(60, ""), "", "", false},
		{"75 of 50, an offer activating it", count(75, "shops"), "activate_segment", "shops", false},
		{"75 of 50, an offer pushing on it", count(75, "shops"), "start_push", "shops", false},
		{"75 of 50, an offer adding an account elsewhere", count(75, "shops"), "add_account", "bakeries", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := &scenario.Scenario{
				Customers:  scenario.Customers{Segments: []scenario.Segment{segment("bakeries", 10), segment("shops", 50)}},
				Objectives: []scenario.Objective{{Kind: "survive", Params: registry.Block{}}, c.obj},
			}
			if c.effect != "" {
				s.Events = []scenario.Event{{ID: "deal", Kind: "opportunity", Params: registry.Block{"effects": {Type: registry.EffectList,
					Effects: []registry.EffectValue{{Kind: c.effect, Params: registry.Block{"segment": id(c.seg)}}}}}}}
			}
			warned := 0
			countAboveStart(s, func(string, int64, int64) { warned++ })
			if (warned == 1) != c.warns || warned > 1 {
				t.Errorf("%d warnings, want warned %t", warned, c.warns)
			}
		})
	}
}

// The runway at zero customers divides the starting cash by what the start
// charges each month: hw-priced-size's database's hosting, 25.00, its
// recurring expenses, 40.00, and its office line's fee, 70.00; never its
// app server's size price, 15.00, which a site box is never charged.
//
// @test-link [[module_validate]]
// @test-link [[rule_validator_report_contents]]
func TestRunwayCountsWhatTheStartCharges(t *testing.T) {
	o := hardwareEdited(t)
	got, ok := o.RunwayMonths()
	if want := 500.0 / (2500 + 4000 + 7000); !ok || got != want {
		t.Errorf("runway %v %t; want %v months", got, ok, want)
	}
}
