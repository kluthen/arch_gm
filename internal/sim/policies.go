package sim

// The policies' part of the durability section (MS v0.5.2 §8, §11.2):
// group 1, each policy's settings, its last save tick and its last run
// reports, written and read by the policies alone.
//
// @spec-link [[specification_state_durability_section]]
// @spec-link [[specification_sim_durability_save_parts]]
// @spec-link [[rule_state_encoded_only_when_present]]

import (
	"slices"
	"time"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"

	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// The kinds and methods by their codes in the encoding.
var (
	policyKinds   = []string{registry.PolicyFull, registry.PolicyIncremental, registry.PolicyContinuous}
	policyMethods = []string{registry.MethodImage, registry.MethodDump}
)

// encodePolicies writes the policies, in creation order: each one's id,
// its settings, its last save tick and its run reports, oldest first.
func encodePolicies(e *encoder, ps []policyState) {
	e.Int(int64(len(ps)))
	for _, p := range ps {
		s := &p.set
		e.String(p.id)
		e.String(s.What)
		e.Byte(uint8(slices.Index(policyKinds, s.Kind)))
		e.Int(clk.Seconds(s.FullEvery))
		e.Byte(uint8(slices.Index(policyMethods, s.Method)))
		e.Int(clk.Seconds(s.Every))
		e.Int(s.At)
		e.Int(int64(len(s.Where)))
		for _, w := range s.Where {
			e.String(w)
		}
		e.Int(clk.Seconds(s.Retention))
		e.Int(clk.Seconds(s.ObjectLock))
		e.Float(s.ThrottleMBs)
		e.Int(clk.Seconds(s.TestEvery))
		e.String(s.TestInto)
		e.String(s.CarryTo)
		e.Int(p.savedAt)
		e.Int(int64(len(p.reports)))
		for _, r := range p.reports {
			e.Int(r.start)
			e.Int(r.end)
			e.Float(r.gb)
			e.Byte(uint8(r.outcome))
			e.String(r.reason)
			e.String(r.target)
		}
	}
}

// decodePolicies reads what encodePolicies writes, refusing more policies
// than a game holds, a policy twice and settings the scenario's checks (sc,
// against set) refuse; nil once the save is refused.
func decodePolicies(d *decoder, sc *scenario.Scenario, set *registry.Set) []policyState {
	n := d.Count(8)
	if n > registry.MaxPolicies {
		d.Fail("durability: %d policies, more than %d", n, registry.MaxPolicies)
		return nil
	}
	var ps []policyState
	for range n {
		p := decodePolicy(d)
		if d.Err() != nil {
			return nil
		}
		ps = append(ps, p)
	}
	checkPolicies(d, ps, sc, set)
	return ps
}

// decodePolicy reads one policy's id, settings and save tick.
func decodePolicy(d *decoder) policyState {
	var p policyState
	s := &p.set
	p.id = d.String()
	s.What = d.String()
	s.Kind = policyKinds[d.Enum(uint8(len(policyKinds)), "policy kind")]
	s.FullEvery = duration(d)
	s.Method = policyMethods[d.Enum(uint8(len(policyMethods)), "policy method")]
	s.Every = duration(d)
	s.At = d.Int()
	w := d.Count(8)
	if d.Err() == nil && (w < 1 || w > registry.MaxPolicyTargets) {
		d.Fail("durability: policy %q has %d targets, not 1 to %d", p.id, w, registry.MaxPolicyTargets)
	}
	for range w {
		s.Where = append(s.Where, d.String())
	}
	s.Retention = duration(d)
	s.ObjectLock = duration(d)
	s.ThrottleMBs = d.Float()
	if d.Err() == nil && (!detmath.IsFinite(s.ThrottleMBs) || s.ThrottleMBs < 0) {
		d.Fail("durability: policy %q's throttle %v negative or not finite", p.id, s.ThrottleMBs)
	}
	s.TestEvery = duration(d)
	s.TestInto = d.String()
	s.CarryTo = d.String()
	p.savedAt = d.Int()
	n := d.Count(8)
	if d.Err() == nil && n > maxRunReports {
		d.Fail("durability: policy %q has %d run reports, more than %d", p.id, n, maxRunReports)
		return p
	}
	for range n {
		r := runReport{start: d.Int(), end: d.Int(), gb: d.Float()}
		r.outcome = runOutcome(d.Enum(uint8(runOutcomes), "run outcome"))
		r.reason, r.target = d.String(), d.String()
		if d.Err() == nil && (!detmath.IsFinite(r.gb) || r.gb < 0 || r.end < r.start) {
			d.Fail("durability: policy %q has a run report out of range", p.id)
		}
		p.reports = append(p.reports, r)
	}
	return p
}

// duration reads a duration in whole seconds, refusing a negative one.
func duration(d *decoder) time.Duration {
	v := d.Int()
	if d.Err() == nil && (v < 0 || v > int64(1<<62)/int64(time.Second)) {
		d.Fail("durability: duration %d s out of range", v)
		return 0
	}
	return time.Duration(v) * time.Second
}

// checkPolicies refuses policies whose ids repeat or whose settings the
// scenario's checks refuse.
func checkPolicies(d *decoder, ps []policyState, sc *scenario.Scenario, set *registry.Set) {
	all := map[string]registry.PolicySettings{}
	for _, p := range ps {
		if _, dup := all[p.id]; dup && d.Err() == nil {
			d.Fail("durability: policy %q twice", p.id)
		}
		all[p.id] = p.set
	}
	for _, p := range ps {
		others := map[string]registry.PolicySettings{}
		for id, s := range all {
			if id != p.id {
				others[id] = s
			}
		}
		if pr := sc.CheckPolicy(set, p.id, p.set, others); pr != nil && d.Err() == nil {
			d.Fail("durability: policy %q: %s: %s", p.id, pr.Field, pr.Msg)
		}
	}
}
