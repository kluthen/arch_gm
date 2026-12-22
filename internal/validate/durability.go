package validate

// The durability warnings (MS v0.5 §23) and the figures the report carries
// for them: each loss's achieved RPO and RTO, each tier objective's outcome
// and the restores and tests that ended, in the idle run (MS v0.5 §15.3).
//
// @spec-link [[rule_validator_report_contents]]

import (
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// The durability warning codes (MS v0.5 §23).
const (
	WarnNoPolicy         = "data_no_policy"           // a data no policy protects
	WarnTierUnmet        = "tier_unmet"               // a tier no policy could meet
	WarnEstimateOverFree = "estimate_over_free_space" // a policy whose copies would not fit its target
	WarnCarryToNotSite   = "carry_to_not_site"        // a carry_to naming no site
)

// The tier objectives' kinds.
const (
	kindRPOMet = "rpo_met"
	kindRTOMet = "rto_met"
)

// policyFact is a starting policy and its estimate, as the game gives it
// at the first tick.
type policyFact struct {
	ID       string
	Settings registry.PolicySettings
	Estimate sim.Estimate
}

// policyFacts are the starting policies' estimates; nil without a policy.
func (v *validator) policyFacts() ([]policyFact, error) {
	if len(v.s.Policies) == 0 {
		return nil, nil
	}
	g, err := newGame(v.s, v.set, sim.Options{})
	if err != nil {
		return nil, err
	}
	var out []policyFact
	for _, p := range g.Policies() {
		out = append(out, policyFact{ID: p.ID, Settings: p.Settings, Estimate: g.Estimate(p.ID, p.Settings)})
	}
	return out, nil
}

// durabilityWarnings adds, in the order of MS §23: each data no policy
// protects, each tier no policy could meet, each policy whose estimate
// exceeds the free space of a target, each carry_to that is no site.
// @spec-link [[rule_validator_durability_warnings]]
func durabilityWarnings(s *scenario.Scenario, facts []policyFact, add func(code, format string, args ...any)) {
	for _, b := range s.Architecture.Boxes {
		if b.Data == nil {
			continue
		}
		what := registry.WhatData + b.Data.ID
		var mine []policyFact
		for _, f := range facts {
			if f.Settings.What == what {
				mine = append(mine, f)
			}
		}
		if len(mine) == 0 {
			add(WarnNoPolicy, "the data %s has no policy: nothing copies it, a loss of it is final", b.Data.ID)
			continue
		}
		if t := b.Data.Targets; !slices.ContainsFunc(mine, func(f policyFact) bool { return meets(t, f.Estimate) }) {
			add(WarnTierUnmet, "no policy of the data %s could meet its tier (RPO %s, RTO %s): the best worst-case RPO is %s, the quickest restore %s",
				b.Data.ID, targetText(t.RPO), targetText(t.RTO), bestRPO(mine), bestRTO(mine))
		}
	}
	for _, f := range facts {
		for _, t := range f.Estimate.Targets {
			if t.Bounded && t.GB > t.FreeGB {
				add(WarnEstimateOverFree, "the policy %s would keep %s GB on %s, which has %s GB free: its copies do not fit",
					f.ID, measure(t.GB, inGB), t.Target, measure(t.FreeGB, inGB))
			}
		}
	}
	for _, p := range s.Policies {
		site := p.Settings().CarryTo
		if site != "" && !hasSite(s, site) {
			add(WarnCarryToNotSite, "the policy %s carries its disks to %s, which is no site", p.ID, site)
		}
	}
}

// inGB writes a size in GB, one decimal.
const inGB decimals = inMonths

// hasSite reports whether the scenario has a site with that id.
func hasSite(s *scenario.Scenario, id string) bool {
	return s.Hardware != nil && slices.ContainsFunc(s.Hardware.Sites, func(x scenario.Site) bool { return x.ID == id })
}

// meets reports whether a policy's estimate meets the tier: its worst-case
// RPO within the target, its restore within the RTO; a target of 0 asks
// nothing, a restore that cannot end (−1) meets no RTO.
// @spec-link [[rule_validator_durability_warnings]]
func meets(t scenario.Targets, e sim.Estimate) bool {
	if t.RPO > 0 && time.Duration(e.WorstRPOSeconds)*time.Second > t.RPO {
		return false
	}
	if t.RTO > 0 && (e.RestoreSeconds < 0 || time.Duration(e.RestoreSeconds)*time.Second > t.RTO) {
		return false
	}
	return true
}

func targetText(d time.Duration) string {
	if d <= 0 {
		return "none"
	}
	return d.String()
}

// bestRPO is the lowest worst-case RPO among the policies, as a duration.
func bestRPO(fs []policyFact) string {
	best := fs[0].Estimate.WorstRPOSeconds
	for _, f := range fs[1:] {
		best = min(best, f.Estimate.WorstRPOSeconds)
	}
	return (time.Duration(best) * time.Second).String()
}

// bestRTO is the quickest restore among the policies that can end one.
func bestRTO(fs []policyFact) string {
	best := int64(-1)
	for _, f := range fs {
		if r := f.Estimate.RestoreSeconds; r >= 0 && (best < 0 || r < best) {
			best = r
		}
	}
	if best < 0 {
		return "none"
	}
	return (time.Duration(best) * time.Second).String()
}

// ReportDurability is the idle run's durability figures (MS v0.5 §15.3,
// §23): absent without a loss, a tier objective or a restore.
type ReportDurability struct {
	Losses   []ReportLoss    `json:"losses"`
	Tiers    []ReportTier    `json:"tiers"`
	Restores []ReportRestore `json:"restores"`
}

// ReportLoss is a loss the idle run left in a data: when, how much, whether
// it was settled, and by a restore, with its achieved RPO and RTO in
// seconds (null without a restore) and the shock b it gave the customers.
// @spec-link [[rule_restore_outcomes]]
type ReportLoss struct {
	Data       string  `json:"data"`
	Time       string  `json:"time"`
	Share      float64 `json:"share"`
	Settled    bool    `json:"settled"`
	Restored   bool    `json:"restored"`
	RPOSeconds *int64  `json:"rpo_seconds"`
	RTOSeconds *int64  `json:"rto_seconds"`
	B          float64 `json:"b"`
}

// ReportTier is a tier objective's outcome at the idle run's end.
type ReportTier struct {
	Objective int    `json:"objective"`
	Kind      string `json:"kind"`
	Status    string `json:"status"`
}

// ReportRestore is a restore or test that ended in the idle run.
// @spec-link [[rule_restore_outcomes]]
type ReportRestore struct {
	Time       string  `json:"time"`
	Data       string  `json:"data"`
	Mode       string  `json:"mode"`
	Policy     string  `json:"policy"`
	From       string  `json:"from"`
	At         string  `json:"at"`
	Test       bool    `json:"test"`
	Succeeded  bool    `json:"succeeded"`
	RPOSeconds int64   `json:"rpo_seconds"`
	RPOGB      float64 `json:"rpo_gb"`
	RTOSeconds int64   `json:"rto_seconds"`
}

// durabilityFigures reads a finished run's durability figures; nil when it
// has none.
func durabilityFigures(g game, s *scenario.Scenario, res sim.Result) *ReportDurability {
	d := &ReportDurability{Losses: []ReportLoss{}, Tiers: []ReportTier{}, Restores: []ReportRestore{}}
	for _, l := range g.LossRecords() {
		rl := ReportLoss{Data: l.Data, Time: tickInstant(s, l.Tick), Share: l.Share, Settled: l.Settled, Restored: l.Restored, B: l.B}
		if l.Restored {
			rpo, rto := l.RPOSecs, l.RTOSecs
			rl.RPOSeconds, rl.RTOSeconds = &rpo, &rto
		}
		d.Losses = append(d.Losses, rl)
	}
	for _, o := range res.Objectives {
		if o.Kind == kindRPOMet || o.Kind == kindRTOMet {
			d.Tiers = append(d.Tiers, ReportTier{Objective: o.Index, Kind: o.Kind, Status: o.Status.String()})
		}
	}
	for _, o := range g.RestoreOutcomes() {
		d.Restores = append(d.Restores, ReportRestore{Time: tickInstant(s, o.Tick), Data: o.Data, Mode: o.Mode, Policy: o.Policy,
			From: o.From, At: tickInstant(s, o.At), Test: o.Test, Succeeded: o.Succeeded, RPOSeconds: o.RPOSecs, RPOGB: o.RPOGB, RTOSeconds: o.RTOSecs})
	}
	if len(d.Losses)+len(d.Tiers)+len(d.Restores) == 0 {
		return nil
	}
	return d
}

// tickInstant writes tick t of the run as an instant.
func tickInstant(s *scenario.Scenario, t int64) string {
	return registry.InstantText(calendar.Instant(s.Start, t))
}

// durabilityLines writes the idle run's durability figures, nothing
// without any.
func durabilityLines(line func(format string, args ...any), d *ReportDurability) {
	if d == nil {
		return
	}
	for _, l := range d.Losses {
		switch {
		case l.Restored:
			line("  loss of %s at %s, share %s: settled by a restore, achieved RPO %d s, RTO %d s, shock %s",
				l.Data, l.Time, measure(l.Share, fractionOfOne), *l.RPOSeconds, *l.RTOSeconds, measure(l.B, fractionOfOne))
		case l.Settled:
			line("  loss of %s at %s, share %s: settled with no restore, shock %s", l.Data, l.Time, measure(l.Share, fractionOfOne), measure(l.B, fractionOfOne))
		default:
			line("  loss of %s at %s, share %s: not settled at the end", l.Data, l.Time, measure(l.Share, fractionOfOne))
		}
	}
	for _, t := range d.Tiers {
		line("  objective %d (%s): %s", t.Objective, t.Kind, t.Status)
	}
	for _, r := range d.Restores {
		what := "restore"
		if r.Test {
			what = "test"
		}
		line("  %s of %s (%s, policy %s) at %s: succeeded %t, achieved RPO %d s (%s GB), RTO %d s",
			what, r.Data, r.Mode, r.Policy, r.Time, r.Succeeded, r.RPOSeconds, measure(r.RPOGB, inGB), r.RTOSeconds)
	}
}
