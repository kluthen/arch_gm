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

// decidedRenewal is a renewal decided in the tick being processed.
type decidedRenewal struct {
	seg, acc int
	registry.ObjectiveRenewal
}

// accountIndex is a contract account's segment and its index in the
// segment's accounts.
func (m *market) accountIndex(segment, account string) (seg, acc int, ok bool) {
	for i := range m.segments {
		s := &m.segments[i]
		if s.ID != segment || s.contract == nil {
			continue
		}
		for k := range s.contract.accounts {
			if s.contract.accounts[k].spec.ID == account {
				return i, k, true
			}
		}
	}
	return 0, 0, false
}

// renewalDecided records a renewal decided at this tick for the game
// checks.
func (m *market) renewalDecided(seg, acc int, renewed bool) {
	s := &m.segments[seg]
	m.renewals = append(m.renewals, decidedRenewal{seg, acc, registry.ObjectiveRenewal{
		Segment: s.ID, Account: s.contract.accounts[acc].spec.ID, Renewed: renewed,
	}})
}

// decided reports whether the renewal objective's renewal was decided at
// this tick.
func (g *Game) decided(o *objective) bool {
	for _, r := range g.market.renewals {
		if r.seg == o.seg && r.acc == o.acc {
			return true
		}
	}
	return false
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

// segmentIndex is the segment's index in the scenario's order.
func (m *market) segmentIndex(s *segment) int {
	for i := range m.segments {
		if &m.segments[i] == s {
			return i
		}
	}
	panic("sim: a segment not of the game")
}

// accountIndexIn is the account's index in its contract segment's list.
func (m *market) accountIndexIn(s *segment, a *account) int {
	for k := range s.contract.accounts {
		if &s.contract.accounts[k] == a {
			return k
		}
	}
	panic("sim: an account not of its segment")
}
