package durability

// The policies' part of the durability section (MS v0.5.2 §8, §11.2):
// group 1, each policy's settings, its last save tick and its last run
// reports, written and read by the policies alone.
//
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

// policyList is the policies' records, in creation order.
type policyList []policyState

// add appends policy id with its settings, saved at tick savedAt.
func (ps *policyList) add(id string, set registry.PolicySettings, savedAt int64) {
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
// @spec-link [[specification_state_durability_section]]
// @spec-link [[specification_sim_durability_save_parts]]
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
// @spec-link [[specification_state_durability_section]]
// @spec-link [[specification_sim_durability_save_parts]]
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
	if d.Err() == nil && n > MaxRunReports {
		d.Fail("durability: policy %q has %d run reports, more than %d", p.id, n, MaxRunReports)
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

// policies are the game's backup policies (MS v0.5.2 §8: when backups run
// and what they keep): their records; the continuous policies' logs and the
// transfers they read; the transfers, the shipping and the media a change
// stops and starts, and the copies whose retention follows it.
type policies struct {
	list      *policyList
	ships     *shipList
	xs        *transferList
	copies    *copyList
	transfers *transfers
	shipping  *shipping
	media     *media
	clock     *clock
	tick      *int64
	sc        *scenario.Scenario
	set       *registry.Set
}

// bind hands the policies their records, the records they read, the types
// they call down to and the lower things they read.
func (ps *policies) bind(lo Lower, list *policyList, ships *shipList, xs *transferList, cs *copyList, tr *transfers, sh *shipping, m *media) {
	*ps = policies{list: list, ships: ships, xs: xs, copies: cs, transfers: tr, shipping: sh, media: m,
		clock: lo.Clock, tick: lo.Tick, sc: lo.Scenario, set: lo.Set}
}

// reports are policy id's last runs' reports, oldest first.
//
// @spec-link [[rule_backup_run]]
func (ps *policies) reports(id string) []RunReport {
	k := ps.list.index(id)
	if k < 0 {
		return nil
	}
	var out []RunReport
	for _, r := range (*ps.list)[k].reports {
		out = append(out, RunReport{Start: ps.clock.Instant(r.start), End: ps.clock.Instant(r.end), GB: r.gb,
			Outcome: runOutcomeNames[r.outcome], Reason: r.reason, Target: r.target})
	}
	return out
}

// report keeps a run's report on its policy, its oldest dropped past 32.
func (ps policyList) report(policy string, r runReport) {
	k := ps.index(policy)
	if k < 0 {
		return
	}
	p := &ps[k]
	p.reports = append(p.reports, r)
	if n := len(p.reports) - MaxRunReports; n > 0 {
		p.reports = slices.Delete(p.reports, 0, n)
	}
}

// infos are the game's policies, in creation order; revealed tells whether
// a broken backup on what a policy protects is revealed (the losses').
func (ps *policies) infos(revealed func(what string) bool) []PolicyInfo {
	out := make([]PolicyInfo, len(*ps.list))
	for k, p := range *ps.list {
		out[k] = PolicyInfo{ID: p.id, Settings: p.set, SavedAt: ps.clock.Instant(p.savedAt), Broken: revealed(p.set.What)}
		out[k].Settings.Where = slices.Clone(p.set.Where)
		if p.set.Kind == registry.PolicyContinuous {
			out[k].Shipping = ShippingOn
			if s := ps.ships.index(p.id); s >= 0 && (*ps.ships)[s].Stopped() {
				out[k].Shipping = ShippingStopped
			}
		}
	}
	return out
}

// policyIndex is the index of the policy with that id, −1 for none.
func (ps policyList) index(id string) int {
	return slices.IndexFunc(ps, func(p policyState) bool { return p.id == id })
}

// checkAction checks a policy action of that kind on the policy id with the
// checked parameters b, given the names the player sent: a backup as
// checkBackup does; a set_policy (MS v0.5 §21.3, D508, D510): a delete
// alone; the settings as stage 3 checks a file's; a creation on an id with
// no policy, under the cap; a change or a delete on one that has one. It
// gives the refusal, or nil.
func (ps *policies) checkAction(kind, id string, b registry.Block, given []string) *PolicyRefusal {
	if e, err := ps.set.Actions.Lookup(kind); err == nil {
		if _, run := e.Impl.(registry.PolicyRun); run {
			return ps.checkBackup(id)
		}
	}
	create, del := b[policyCreate].Bool, b[policyDelete].Bool
	if del && slices.ContainsFunc(given, func(n string) bool { return n != policyDelete }) {
		return &PolicyRefusal{Code: registry.RefusalInvalidParams, Path: "params." + policyDelete,
			Message: "parameter delete is sent alone: a delete takes no setting and no create"}
	}
	if !del {
		if r := ps.checkSettings(id, b); r != nil {
			return r
		}
	}
	k := ps.list.index(id)
	switch {
	case create && k >= 0:
		return &PolicyRefusal{Code: registry.RefusalPolicyExists, Path: "target",
			Message: fmt.Sprintf("a policy %q already exists", id)}
	case create && len(*ps.list) >= registry.MaxPolicies:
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
func (ps *policies) checkSettings(id string, b registry.Block) *PolicyRefusal {
	for _, p := range registry.PolicyFields() {
		if _, ok := b[p.Name]; p.Required && !ok {
			return &PolicyRefusal{Code: registry.RefusalInvalidParams, Path: "params." + p.Name,
				Message: fmt.Sprintf("parameter %s is missing", p.Name)}
		}
	}
	others := map[string]registry.PolicySettings{}
	for _, p := range *ps.list {
		if p.id != id {
			others[p.id] = p.set
		}
	}
	if pr := ps.sc.CheckPolicy(ps.set, id, registry.ReadPolicy(b), others); pr != nil {
		return &PolicyRefusal{Code: registry.RefusalInvalidParams, Path: "params." + pr.Field,
			Message: fmt.Sprintf("parameter %s: %s", pr.Field, pr.Msg)}
	}
	return nil
}

// apply applies a checked set_policy in the queue phase: a delete removes
// the policy, its run stopped, its copies kept to their retention and any
// lock; a creation appends it; a change replaces its settings whole, its run
// stopped, its copies' retention following the new one. A change gives what
// the policy protects, whose revealed broken backups the re-save ends (the
// losses'), "" otherwise.
func (ps *policies) apply(id string, b registry.Block) (resaved string) {
	k := ps.list.index(id)
	if b[policyDelete].Bool {
		if k >= 0 {
			ps.dropRun(id)
			ps.shipping.stop(id)
			*ps.list = slices.Delete(*ps.list, k, k+1)
		}
		return ""
	}
	set := registry.ReadPolicy(b)
	if k < 0 {
		*ps.list = append(*ps.list, policyState{id: id, set: set, savedAt: *ps.tick})
		ps.shipping.startContinuous(id, set)
		return ""
	}
	// A change stops the run in progress, which ran under the settings
	// replaced, as a delete does, and reports it stopped; a continuous
	// policy keeps its log, waiting and shipped, under the new retention,
	// unless the change is to what it protects or to its target (MS v0.5
	// §14.2): a re-save unchanged keeps its restorable window.
	old := (*ps.list)[k].set
	keepsLog := old.Kind == registry.PolicyContinuous && set.Kind == registry.PolicyContinuous &&
		old.What == set.What && old.Where[0] == set.Where[0]
	if !keepsLog {
		if x, ok := ps.dropRun(id); ok {
			ps.list.report(id, runReport{start: x.Point(), end: *ps.tick, gb: x.GB(), outcome: runStopped})
		}
		ps.shipping.stop(id)
	}
	(*ps.list)[k] = policyState{id: id, set: set, savedAt: *ps.tick, reports: (*ps.list)[k].reports}
	ps.copies.retain(id, set.Retention)
	if !keepsLog {
		ps.shipping.startContinuous(id, set)
	}
	return set.What
}

// dropRun stops the run of a changed or deleted policy and a continuous
// policy's shipping (the transfers'), then sends the couriers of the disks
// the stopped run wrote (the media's); it gives the run stopped, if one was
// under way.
func (ps *policies) dropRun(id string) (transfer, bool) {
	x, ok := ps.transfers.drop(id)
	if ok {
		ps.media.carryRun(id, x.Point(), *ps.tick)
	}
	return x, ok
}

// checkBackup checks a backup of the policy id (MS v0.5 §14.4): a policy
// that exists, not continuous, with no run in progress. It gives the
// refusal, or nil.
func (ps *policies) checkBackup(id string) *PolicyRefusal {
	k := ps.list.index(id)
	switch {
	case k < 0:
		return &PolicyRefusal{Code: registry.RefusalInvalidParams, Path: "target", Message: fmt.Sprintf("no policy %q to run", id)}
	case (*ps.list)[k].set.Kind == registry.PolicyContinuous:
		return &PolicyRefusal{Code: registry.RefusalInvalidParams, Path: "target",
			Message: fmt.Sprintf("policy %q is continuous: it ships its writes as they happen and has no run", id)}
	case ps.xs.running(id):
		return &PolicyRefusal{Code: registry.RefusalInvalidParams, Path: "target",
			Message: fmt.Sprintf("a run of policy %q is in progress", id)}
	}
	return nil
}

// runDue tells whether a policy's schedule starts a run at t: a full or an
// incremental one, at its time of day and every so often after it, counted
// from 00:00 UTC on 1 January 1970.
func (ps *policies) runDue(set registry.PolicySettings, t int64) bool {
	every := clk.Seconds(set.Every)
	if set.Kind == registry.PolicyContinuous || every <= 0 {
		return false
	}
	return ((ps.clock.Start()+t-set.At)%every+every)%every == 0
}

// runnable is the index of policy id when a backup action may run it: it
// exists and is not continuous.
func (ps *policies) runnable(id string) (int, bool) {
	k := ps.list.index(id)
	return k, k >= 0 && (*ps.list)[k].set.Kind != registry.PolicyContinuous
}

// endRun reports run x, ended at t: failed, naming its first failure, or
// succeeded (a broken backup's run too).
func (ps *policies) endRun(x transfer, t int64) {
	r := runReport{start: x.Point(), end: t, gb: x.GB(), outcome: runSucceeded}
	if x.FailReason() != "" {
		r.outcome, r.reason, r.target = runFailed, x.FailReason(), x.FailTarget()
	}
	ps.list.report(x.Policy(), r)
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

// MaxRunReports is how many run reports a policy keeps (spec D516).
const MaxRunReports = 32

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
