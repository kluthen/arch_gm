package sim

// @spec-link [[specification_objective_mode]]
// @spec-link [[rule_objective_customers_lost_at_most]]
// @spec-link [[rule_objective_account_renews]]
// @spec-link [[specification_push_prospects_lost_count]]

import (
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// The parameters a renewal objective names its account by.
const (
	paramSegment = "segment"
	paramAccount = "account"
)

// decided reports whether the renewal objective's renewal was decided at
// this tick.
func (g *Game) decided(o *objective) bool {
	return g.market.acc.decidedAt(o.seg, o.acc)
}

// sinceStep takes, before tick t runs, the count of each pending counting
// objective whose period starts at t, after the start.
func (g *Game) sinceStep(t int64) {
	var in *registry.ObjectiveInputs
	for i := range g.objectives {
		o := &g.objectives[i]
		if o.counter == nil || o.mode != registry.ModeDuring || o.first != t || t == 0 || o.status != ObjectivePending {
			continue
		}
		if in == nil {
			in = g.objectiveInputs(false)
		}
		o.since = o.counter.Count(*in, o.params)
	}
}

// counting reports whether the objective keeps a count taken at its
// period's start: a counting kind's period starting after the start.
func counting(o *objective) bool {
	return o.counter != nil && o.mode == registry.ModeDuring && o.first > 0
}

// sinceSection is the counts the counting objectives took at their
// period's start (specification_objective_mode), in index order: present
// when the scenario has an objective of a counting kind (its Counts, read
// from the registry at load) whose period starts after the start.
var sinceSection = &optionalSection{
	name: "objective counts",
	present: func(s *scenario.Scenario) bool {
		for _, o := range s.Objectives {
			if o.Counts && o.Mode.Mode == registry.ModeDuring && o.Mode.From.After(s.Start) {
				return true
			}
		}
		return false
	},
	encode: func(g *Game, e *encoder) {
		for i := range g.sc.Objectives {
			if o := &g.objectives[i]; counting(o) {
				e.Int(o.since)
			}
		}
	},
	decode: func(g *Game, d *decoder) {
		for i := range g.sc.Objectives {
			if o := &g.objectives[i]; counting(o) {
				o.since = d.Int()
				if o.since < 0 {
					d.Fail("objective %d: a count of %d", i, o.since)
				}
			}
		}
	},
}
