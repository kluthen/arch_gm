package sim

// The policies' part of the durability section (MS v0.5.2 §8, §11.2):
// group 1, each policy's settings, its last save tick and its last run
// reports, written and read by the policies alone.
//
// @spec-link [[specification_state_durability_section]]
// @spec-link [[specification_sim_durability_save_parts]]
// @spec-link [[rule_state_encoded_only_when_present]]

import (
	"fmt"
	"slices"
	"time"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"

	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// policies are the game's backup policies, in creation order (MS v0.5.2
// §8: when backups run and what they keep).
type policies []policyState

// add appends policy id with its settings, saved at tick savedAt.
func (ps *policies) add(id string, set registry.PolicySettings, savedAt int64) {
	*ps = append(*ps, policyState{id: id, set: set, savedAt: savedAt})
}

// skippedRun is the report of a run due at t and skipped, its policy's run
// still in progress.
func skippedRun(t int64) runReport { return runReport{start: t, end: t, outcome: runSkipped} }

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

// RunReports are policy id's last runs' reports, oldest first.
//
// @spec-link [[rule_backup_run]]
func (g *Game) RunReports(id string) []RunReport {
	k := g.dur.policies.index(id)
	if k < 0 {
		return nil
	}
	var out []RunReport
	for _, r := range g.dur.policies[k].reports {
		out = append(out, RunReport{Start: g.clock.Instant(r.start), End: g.clock.Instant(r.end), GB: r.gb,
			Outcome: runOutcomeNames[r.outcome], Reason: r.reason, Target: r.target})
	}
	return out
}

// report keeps a run's report on its policy, its oldest dropped past 32.
func (ps policies) report(policy string, r runReport) {
	k := ps.index(policy)
	if k < 0 {
		return
	}
	p := &ps[k]
	p.reports = append(p.reports, r)
	if n := len(p.reports) - maxRunReports; n > 0 {
		p.reports = slices.Delete(p.reports, 0, n)
	}
}

// Policies are the game's policies, in creation order.
func (g *Game) Policies() []PolicyInfo {
	out := make([]PolicyInfo, len(g.dur.policies))
	for k, p := range g.dur.policies {
		out[k] = PolicyInfo{ID: p.id, Settings: p.set, SavedAt: g.clock.Instant(p.savedAt), Broken: g.revealedBroken(p.set.What)}
		out[k].Settings.Where = slices.Clone(p.set.Where)
		if p.set.Kind == registry.PolicyContinuous {
			out[k].Shipping = ShippingOn
			if s := g.dur.ships.index(p.id); s >= 0 && g.dur.ships[s].Stopped() {
				out[k].Shipping = ShippingStopped
			}
		}
	}
	return out
}

// policyIndex is the index of the policy with that id, −1 for none.
func (ps policies) index(id string) int {
	return slices.IndexFunc(ps, func(p policyState) bool { return p.id == id })
}

// CheckPolicyAction checks a policy action of that kind on the policy id
// with the checked parameters b, given the names the player sent: a backup
// as CheckBackup does; a set_policy (MS v0.5 §21.3, D508, D510): a delete
// alone; the settings as stage 3 checks a file's; a creation on an id with
// no policy, under the cap; a change or a delete on one that has one. It
// gives the refusal, or nil.
func (g *Game) CheckPolicyAction(kind, id string, b registry.Block, given []string) *PolicyRefusal {
	if e, err := g.set.Actions.Lookup(kind); err == nil {
		if _, run := e.Impl.(registry.PolicyRun); run {
			return g.CheckBackup(id)
		}
	}
	create, del := b[policyCreate].Bool, b[policyDelete].Bool
	if del && slices.ContainsFunc(given, func(n string) bool { return n != policyDelete }) {
		return &PolicyRefusal{Code: registry.RefusalInvalidParams, Path: "params." + policyDelete,
			Message: "parameter delete is sent alone: a delete takes no setting and no create"}
	}
	if !del {
		if r := g.checkSettings(id, b); r != nil {
			return r
		}
	}
	k := g.dur.policies.index(id)
	switch {
	case create && k >= 0:
		return &PolicyRefusal{Code: registry.RefusalPolicyExists, Path: "target",
			Message: fmt.Sprintf("a policy %q already exists", id)}
	case create && len(g.dur.policies) >= registry.MaxPolicies:
		return &PolicyRefusal{Code: registry.RefusalTooManyPolicies, Path: "target",
			Message: fmt.Sprintf("the game already has %d policies, the most it holds", registry.MaxPolicies)}
	case !create && k < 0:
		return &PolicyRefusal{Code: registry.RefusalInvalidParams, Path: "target",
			Message: fmt.Sprintf("no policy %q to change or delete; a new one is sent with create: true", id)}
	}
	return nil
}

// checkSettings checks a policy's settings: those a policy requires sent,
// then the scenario's checks against the other policies.
func (g *Game) checkSettings(id string, b registry.Block) *PolicyRefusal {
	for _, p := range registry.PolicyFields() {
		if _, ok := b[p.Name]; p.Required && !ok {
			return &PolicyRefusal{Code: registry.RefusalInvalidParams, Path: "params." + p.Name,
				Message: fmt.Sprintf("parameter %s is missing", p.Name)}
		}
	}
	others := map[string]registry.PolicySettings{}
	for _, p := range g.dur.policies {
		if p.id != id {
			others[p.id] = p.set
		}
	}
	if pr := g.sc.CheckPolicy(g.set, id, registry.ReadPolicy(b), others); pr != nil {
		return &PolicyRefusal{Code: registry.RefusalInvalidParams, Path: "params." + pr.Field,
			Message: fmt.Sprintf("parameter %s: %s", pr.Field, pr.Msg)}
	}
	return nil
}

// applyPolicy applies a checked set_policy in the queue phase: a delete
// removes the policy, its run stopped, its copies kept to their retention
// and any lock; a creation appends it; a change replaces its settings
// whole, its run stopped, its copies' retention following the new one.
func (g *Game) applyPolicy(id string, b registry.Block) {
	k := g.dur.policies.index(id)
	if b[policyDelete].Bool {
		if k >= 0 {
			g.dropTransfers(id)
			g.stopShipping(id)
			g.dur.policies = slices.Delete(g.dur.policies, k, k+1)
		}
		return
	}
	set := registry.ReadPolicy(b)
	if k < 0 {
		g.dur.policies = append(g.dur.policies, policyState{id: id, set: set, savedAt: g.tick})
		g.startContinuous(id, set)
		return
	}
	// A change stops the run in progress, which ran under the settings
	// replaced, as a delete does, and reports it stopped; a continuous
	// policy keeps its log, waiting and shipped, under the new retention,
	// unless the change is to what it protects or to its target (MS v0.5
	// §14.2): a re-save unchanged keeps its restorable window.
	old := g.dur.policies[k].set
	keepsLog := old.Kind == registry.PolicyContinuous && set.Kind == registry.PolicyContinuous &&
		old.What == set.What && old.Where[0] == set.Where[0]
	if !keepsLog {
		if x := g.dropTransfers(id); x != nil {
			g.dur.policies.report(id, runReport{start: x.Point(), end: g.tick, gb: x.GB(), outcome: runStopped})
		}
		g.stopShipping(id)
	}
	g.dur.policies[k] = policyState{id: id, set: set, savedAt: g.tick, reports: g.dur.policies[k].reports}
	g.endBroken(set.What) // a re-save ends a broken backup revealed on its target
	g.dur.copies.retain(id, set.Retention)
	if !keepsLog {
		g.startContinuous(id, set)
	}
}

// startContinuous starts a continuous policy's shipping, saved now: its
// log starts now.
func (g *Game) startContinuous(id string, set registry.PolicySettings) {
	if set.Kind == registry.PolicyContinuous {
		g.startShipping(id, g.tick, g.tick)
	}
}

// CheckBackup checks a backup of the policy id (MS v0.5 §14.4): a policy
// that exists, not continuous, with no run in progress. It gives the
// refusal, or nil.
func (g *Game) CheckBackup(id string) *PolicyRefusal {
	k := g.dur.policies.index(id)
	switch {
	case k < 0:
		return &PolicyRefusal{Code: registry.RefusalInvalidParams, Path: "target", Message: fmt.Sprintf("no policy %q to run", id)}
	case g.dur.policies[k].set.Kind == registry.PolicyContinuous:
		return &PolicyRefusal{Code: registry.RefusalInvalidParams, Path: "target",
			Message: fmt.Sprintf("policy %q is continuous: it ships its writes as they happen and has no run", id)}
	case g.dur.transfers.running(id):
		return &PolicyRefusal{Code: registry.RefusalInvalidParams, Path: "target",
			Message: fmt.Sprintf("a run of policy %q is in progress", id)}
	}
	return nil
}

// runDue tells whether a policy's schedule starts a run at t: a full or an
// incremental one, at its time of day and every so often after it, counted
// from 00:00 UTC on 1 January 1970.
func (g *Game) runDue(set registry.PolicySettings, t int64) bool {
	every := clk.Seconds(set.Every)
	if set.Kind == registry.PolicyContinuous || every <= 0 {
		return false
	}
	return ((g.clock.Start()+t-set.At)%every+every)%every == 0
}

// BackupNow runs policy id now, as the backup action does in the queue
// phase: a policy deleted or running since the action was checked is not
// run.
func (g *Game) backupNow(id string) {
	if k := g.dur.policies.index(id); k >= 0 && g.dur.policies[k].set.Kind != registry.PolicyContinuous {
		g.startRun(k, g.tick)
	}
}

// endRun ends run x at t and reports it: failed, naming its first
// failure, or succeeded (a broken backup's run too).
func (g *Game) endRun(x transfer, t int64) {
	g.carryRun(x.Policy(), x.Point(), t)
	r := runReport{start: x.Point(), end: t, gb: x.GB(), outcome: runSucceeded}
	if x.FailReason() != "" {
		r.outcome, r.reason, r.target = runFailed, x.FailReason(), x.FailTarget()
	}
	g.dur.policies.report(x.Policy(), r)
}

// The read methods of the records, for the other owners (MS v0.5.2 §13.2).

// ID is the policy's id.
func (p *policyState) ID() string { return p.id }

// Set is the policy's set.
func (p *policyState) Set() registry.PolicySettings { return p.set }

// policyState is one policy: its id, its settings, the tick it was last
// saved (0 for the starting state's), and its last runs' reports, oldest
// first.
type policyState struct {
	id      string
	set     registry.PolicySettings
	savedAt int64
	reports []runReport
}

// The outcomes of a run, as the backup tool reports them (MS v0.5 §14.1).
const (
	runSucceeded runOutcome = iota
	runFailed
	runSkipped
	runStopped
	runOutcomes
)

// runOutcomeNames are the outcomes' words, by code.
var runOutcomeNames = []string{"succeeded", "failed", "skipped", "stopped"}

// maxRunReports is how many run reports a policy keeps (spec D516).
const maxRunReports = 32

// runReport is one run's report: its start (a skipped run's scheduled
// tick), its end, its size, its outcome, and for a failure the first
// failure's reason and target.
type runReport struct {
	start, end     int64
	gb             float64
	outcome        runOutcome
	reason, target string
}

// RunReport is a run's report as the backup tool gives it.
type RunReport struct {
	Start, End     time.Time
	GB             float64
	Outcome        string
	Reason, Target string
}

// PolicyInfo is a policy as the game holds it: its id, its settings and
// the instant it was last saved.
type PolicyInfo struct {
	ID       string
	Settings registry.PolicySettings
	SavedAt  time.Time
	// Broken: a broken backup on what the policy protects is revealed and
	// not yet ended (never while it is only active). Shipping, for a
	// continuous policy, is ShippingStopped or ShippingOn, else empty (MS
	// v0.5 §21.1, D543).
	Broken   bool
	Shipping string
}

// The shipping states of a continuous policy as the view tells them.
const (
	ShippingOn      = "shipping"
	ShippingStopped = "stopped"
)

// PolicyRefusal is why a set_policy is refused: its code, the path of what
// it names (target, or params.<setting>) and a message.
type PolicyRefusal struct {
	Code    string
	Path    string
	Message string
}

// The set_policy flags, by name.
const (
	policyCreate = "create"
	policyDelete = "delete"
)
