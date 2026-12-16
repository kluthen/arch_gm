package sim

// The durability state (MS v0.5 §13, §14.1, §22): the backup policies and
// their run reports, the copies, the transfer sequence number, the
// transfers, the continuous policies' logs and the removable disks; the
// later groups of the section are written by the mechanics that fill them.
//
// @spec-link [[specification_state_durability_section]]
// @spec-link [[specification_scenario_policies]]
// @spec-link [[rule_backup_policy]]
// @spec-link [[rule_set_policy_action]]
// @spec-link [[rule_saves_resume_with_backups_in_flight]]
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

// durabilityState is the game's backups: its policies in creation order,
// the starting state's first; its copies in the order they were made; the
// next transfer sequence number; the transfers in progress in their
// visiting order; the month's free egress used, in GB.
type durabilityState struct {
	policies     []policyState
	copies       []copyState
	nextTransfer int64
	transfers    []transfer
	egressUsed   float64
	// ships are the continuous policies' logs, in the policies' order;
	// media the removable disks away from their plain state, in the part
	// list's order.
	ships []shipState
	media []medium
	// broken are the backup_broken events' states, in the events' order
	// (group 8).
	broken []brokenState
	// shocks are the losses settled since the customers' last minute, their
	// b waiting for it, in loss order (group 5).
	shocks []shock
	// restores are the restores and tests in progress, in box order;
	// outcomes the last 64 that ended, oldest first.
	restores []restoreState
	outcomes []restoreOutcome
	// loss is each data's loss record, indexed as the data are
	// (losses.go).
	loss []dataLoss

	// flows are the transfers' trees in the flow's plan, one per transfer
	// in the same order, and relayout tells that a transfer started or
	// ended since the flow was laid out. Not state: described again from
	// the transfers when a save is read.
	flows    []transferFlow
	relayout bool
}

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

// RunReports are policy id's last runs' reports, oldest first.
//
// @spec-link [[rule_backup_run]]
func (g *Game) RunReports(id string) []RunReport {
	k := g.policyIndex(id)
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
func (g *Game) report(policy string, r runReport) {
	k := g.policyIndex(policy)
	if k < 0 {
		return
	}
	p := &g.dur.policies[k]
	p.reports = append(p.reports, r)
	if n := len(p.reports) - maxRunReports; n > 0 {
		p.reports = slices.Delete(p.reports, 0, n)
	}
}

// The test outcomes of a copy.
const (
	copyUntested copyTest = iota
	copyProved
	copyFailed
	copyTestStates
)

// copyState is one copy: the policy that made it and what it protects,
// kept after a delete; its target; its point in time, a tick (negative
// before the start); its size; its chain, the sequence number of the
// transfer that made its full copy (negative for a starting copy, each a
// chain of its own); its lock's end, −1 for none; the tick its retention
// ends; whether it is usable (hidden from the player); and its test
// outcome.
type copyState struct {
	policy  string
	what    string
	target  string
	point   int64
	gb      float64
	chain   int64
	lockEnd int64
	expires int64
	usable  bool
	test    copyTest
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

// CopyInfo is a copy as the player may know it: its policy, what it
// protects, its target, its point in time, its size, its lock's end (zero
// for none) and its test outcome; never whether it is usable.
type CopyInfo struct {
	Policy, What, Target string
	At                   time.Time
	GB                   float64
	LockedUntil          time.Time
	Proved, Failed       bool
}

// Policies are the game's policies, in creation order.
func (g *Game) Policies() []PolicyInfo {
	out := make([]PolicyInfo, len(g.dur.policies))
	for k, p := range g.dur.policies {
		out[k] = PolicyInfo{ID: p.id, Settings: p.set, SavedAt: g.clock.Instant(p.savedAt), Broken: g.revealedBroken(p.set.What)}
		out[k].Settings.Where = slices.Clone(p.set.Where)
		if p.set.Kind == registry.PolicyContinuous {
			out[k].Shipping = ShippingOn
			if s := g.shipIndex(p.id); s >= 0 && g.dur.ships[s].stopped {
				out[k].Shipping = ShippingStopped
			}
		}
	}
	return out
}

// Copies are the game's copies, in the order they were made.
func (g *Game) Copies() []CopyInfo {
	out := make([]CopyInfo, len(g.dur.copies))
	for k, c := range g.dur.copies {
		out[k] = CopyInfo{Policy: c.policy, What: c.what, Target: c.target, At: g.clock.Instant(c.point), GB: c.gb,
			Proved: c.test == copyProved, Failed: c.test == copyFailed}
		if c.lockEnd >= 0 {
			out[k].LockedUntil = g.clock.Instant(c.lockEnd)
		}
	}
	return out
}

// policyIndex is the index of the policy with that id, −1 for none.
func (g *Game) policyIndex(id string) int {
	return slices.IndexFunc(g.dur.policies, func(p policyState) bool { return p.id == id })
}

// buildDisk builds the disks from the scenario: a backup can run when it
// declares policies or makes a policy action reachable.
func (g *Game) buildDisk() {
	g.disk.Build(&g.fleet, &g.hardware, g.sc, len(g.sc.Policies) > 0 || g.policyActionReachable())
}

// buildDurability takes the starting state's policies and their copies:
// each copy full, a chain of its own, its size the file's or that of what
// it protects at the start.
func (g *Game) buildDurability() {
	g.dur.loss = make([]dataLoss, g.disk.DataCount())
	var chain int64
	for _, p := range g.sc.Policies {
		set := p.Settings()
		g.dur.policies = append(g.dur.policies, policyState{id: p.ID, set: set})
		for _, c := range p.Copies {
			chain--
			gb := c.GB
			if gb == 0 {
				gb = g.protectedGB(set.What)
			}
			point := g.clock.TicksTo(c.At)
			g.dur.copies = append(g.dur.copies, copyState{policy: p.ID, what: set.What, target: c.Target, point: point,
				gb: gb, chain: chain, lockEnd: g.lockEnd(set, c.Target, point), expires: point + clk.Seconds(set.Retention),
				usable: true})
		}
	}
	for _, p := range g.dur.policies {
		if p.set.Kind == registry.PolicyContinuous {
			g.startShipping(p.id, 0, sinceStart)
		}
	}
	g.restock()
}

// protectedGB is the size of what a policy protects now: a data's size,
// a box's image, or the latest copy of the policy whose copies it copies
// (0 with none).
func (g *Game) protectedGB(what string) float64 {
	prefix, ref, _ := registry.SplitRef(what, registry.WhatData, registry.WhatImage, registry.WhatCopies)
	switch prefix {
	case registry.WhatData:
		if k := g.disk.DataIndex(ref); k >= 0 {
			return g.disk.DataGB(k)
		}
	case registry.WhatImage:
		if i, ok := g.fleet.Index(ref); ok {
			return g.imageGB(i)
		}
	case registry.WhatCopies:
		for k := len(g.dur.copies) - 1; k >= 0; k-- {
			if g.dur.copies[k].policy == ref {
				return g.dur.copies[k].gb
			}
		}
	}
	return 0
}

// imageGB is box i's image size, 0 for a kind without one.
func (g *Game) imageGB(i int) float64 {
	return g.sc.Architecture.Boxes[i].Params[registry.ImageGB].Decimal
}

// lockEnd is the tick a copy made at point on target stays locked to: its
// policy's object lock on an object storage target, else −1.
func (g *Game) lockEnd(set registry.PolicySettings, target string, point int64) int64 {
	if i, ok := g.fleet.Index(target); ok && set.ObjectLock > 0 && g.stores(i) {
		return point + clk.Seconds(set.ObjectLock)
	}
	return -1
}

// restock sets what each box keeps beside its own data from the copies
// kept on it and the runs' reservations there (MS v0.5 §11.3, §14.1); a
// removable disk's copy is on no box disk.
func (g *Game) restock() {
	g.disk.ResetStored()
	for _, c := range g.dur.copies {
		if i, ok := g.fleet.Index(c.target); ok {
			g.disk.AddStored(i, c.gb)
		}
	}
	for _, x := range g.dur.transfers {
		if i, ok := g.fleet.Index(x.to); ok {
			g.disk.AddStored(i, x.reserved)
		}
	}
	for _, r := range g.dur.restores {
		if r.test { // a test's copy uses the room of its box while it runs
			g.disk.AddStored(r.box, r.copyGB+r.logGB)
		}
	}
	for k := range g.dur.ships {
		s := &g.dur.ships[k]
		set := g.dur.policies[g.policyIndex(s.policy)].set
		if i := g.sourceBox(set.What, 0); i >= 0 {
			g.disk.AddStored(i, s.waitingKB()/kbPerGB)
		}
		if i, ok := g.fleet.Index(set.Where[0]); ok {
			g.disk.AddStored(i, s.logGB())
		}
	}
}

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
	k := g.policyIndex(id)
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
	k := g.policyIndex(id)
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
			g.report(id, runReport{start: x.point, end: g.tick, gb: x.gb, outcome: runStopped})
		}
		g.stopShipping(id)
	}
	g.dur.policies[k] = policyState{id: id, set: set, savedAt: g.tick, reports: g.dur.policies[k].reports}
	g.endBroken(set.What) // a re-save ends a broken backup revealed on its target
	for n := range g.dur.copies {
		if c := &g.dur.copies[n]; c.policy == id {
			c.expires = c.point + clk.Seconds(set.Retention)
		}
	}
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

// durabilitySection is the durability's optional state section
// (specification_state_durability_section), registered right after the
// data section: its policies, its copies, the next transfer sequence
// number, the transfers in progress and the month's free egress used so
// far. It is present when the scenario declares policies or an image_gb
// other than the default, makes a policy action (set_policy, backup)
// available or unlockable, or has object storage.
var durabilitySection = &optionalSection{
	name: "durability",
	present: func(s *scenario.Scenario) bool {
		return len(s.Policies) > 0 || explicitImage(s) || usesLosses(s)
	},
	presentIn: func(g *Game) bool {
		return g.fleet.AnyStores() || g.policyActionReachable()
	},
	encode: func(g *Game, e *encoder) { g.encodeDurability(e) },
	decode: func(g *Game, d *decoder) { g.decodeDurability(d) },
}

// HasDurability tells whether the game has the durability section: the
// scenario uses backups.
func (g *Game) HasDurability() bool { return slices.Contains(g.optional, durabilitySection) }

// usesLosses tells whether the scenario has what the losses need (MS v0.5
// §22): a data with targets, a settle_after, or an event of kind
// backup_broken, data_deleted, ransomware or region_outage (which, though
// the spec names it with data_lost only, keeps its end in the section).
func usesLosses(s *scenario.Scenario) bool {
	if s.SettleAfter != 0 && s.SettleAfter != scenario.DefaultSettleAfter {
		return true
	}
	for _, b := range s.Architecture.Boxes {
		if b.Data != nil && b.Data.HasTargets {
			return true
		}
	}
	return slices.ContainsFunc(s.Events, func(e scenario.Event) bool {
		return slices.Contains([]string{eventBackupBroken, "data_deleted", "ransomware", "region_outage"}, e.Kind)
	})
}

// explicitImage tells whether a box's image_gb departs from its default:
// the default image does not make the section present.
func explicitImage(s *scenario.Scenario) bool {
	for _, b := range s.Architecture.Boxes {
		if v, ok := b.Params[registry.ImageGB]; ok && v.Decimal != defaultImageGB {
			return true
		}
	}
	return false
}

// defaultImageGB is image_gb's default (MS v0.5 §12).
const defaultImageGB = 20

// policyActionReachable tells whether the scenario makes a policy action
// available, or an offer can unlock one.
func (g *Game) policyActionReachable() bool {
	isPolicy := func(kind string) bool {
		e, err := g.set.Actions.Lookup(kind)
		if err != nil {
			return false
		}
		_, restore := e.Impl.(registry.RestoreAction)
		return registry.RouteOf(e.Impl) == registry.RoutePolicy || restore
	}
	found := slices.ContainsFunc(g.sc.Availability.Actions, isPolicy)
	g.sc.OfferEffects(func(_, _ int, ev registry.EffectValue) {
		if ev.Kind != effectUnlockActions {
			return
		}
		for _, v := range ev.Params[paramUnlockActions].Items {
			found = found || isPolicy(v.Text)
		}
	})
	return found
}

// paramUnlockActions is unlock_actions' list of action kinds.
const paramUnlockActions = "actions"

// The kinds and methods by their codes in the encoding.
var (
	policyKinds   = []string{registry.PolicyFull, registry.PolicyIncremental, registry.PolicyContinuous}
	policyMethods = []string{registry.MethodImage, registry.MethodDump}
)

func (g *Game) encodeDurability(e *encoder) {
	dur := &g.dur
	e.Int(int64(len(dur.policies)))
	for _, p := range dur.policies {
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
	e.Int(int64(len(dur.copies)))
	for _, c := range dur.copies {
		e.String(c.policy)
		e.String(c.what)
		e.String(c.target)
		e.Int(c.point)
		e.Float(c.gb)
		e.Int(c.chain)
		e.Int(c.lockEnd)
		e.Int(c.expires)
		e.Bool(c.usable)
		e.Byte(uint8(c.test))
	}
	e.Int(dur.nextTransfer)
	g.encodeRestores(e)
	e.Int(int64(len(dur.transfers)))
	for _, x := range dur.transfers {
		encodeTransfer(e, g, x)
	}
	g.encodeLosses(e)
	g.encodeShips(e)
	g.encodeMedia(e)
	g.encodeBroken(e)
	g.boxlife.EncodeRegion(e)
	e.Float(dur.egressUsed)
	g.boxlife.EncodeRecovery(e)
}

// encodeTransfer writes one transfer, its source box by id.
func encodeTransfer(e *encoder, g *Game, x transfer) {
	e.Int(x.seq)
	e.String(x.policy)
	e.Int(int64(x.leg))
	e.String(g.fleet.ID(x.from))
	e.String(x.to)
	e.Int(x.start)
	e.Byte(uint8(x.phase))
	e.Float(x.kb)
	e.Float(x.reserved)
	e.Float(x.egressKB)
	e.String(x.what)
	e.Int(x.point)
	e.Int(x.chain)
	e.Float(x.gb)
	e.Bool(x.usable)
	e.String(x.failReason)
	e.String(x.failTarget)
}

// decodeDurability reads what encodeDurability writes, refusing a count
// above its cap, a value negative or not finite, and a reference the
// scenario or the section does not hold; then sets what the boxes keep.
func (g *Game) decodeDurability(d *decoder) {
	dur := durabilityState{loss: make([]dataLoss, g.disk.DataCount())}
	n := d.Count(8)
	if n > registry.MaxPolicies {
		d.Fail("durability: %d policies, more than %d", n, registry.MaxPolicies)
		return
	}
	for range n {
		p := decodePolicy(d)
		if d.Err() != nil {
			return
		}
		dur.policies = append(dur.policies, p)
	}
	g.checkPolicies(d, dur.policies)
	m := d.Count(8)
	for range m {
		c := g.decodeCopy(d)
		if d.Err() != nil {
			return
		}
		dur.copies = append(dur.copies, c)
	}
	dur.nextTransfer = d.Int()
	if d.Err() == nil && dur.nextTransfer < 0 {
		d.Fail("durability: transfer sequence number %d negative", dur.nextTransfer)
	}
	for _, f := range g.dur.flows {
		f.remove(&g.traffic) // the built game's transfers', its standing ones
	}
	g.dur = dur
	g.decodeRestores(d)
	if d.Err() != nil {
		return
	}
	n = d.Count(8)
	if bound := registry.MaxPolicies*registry.MaxPolicyTargets + g.fleet.Count(); n > bound {
		d.Fail("durability: %d transfers, more than %d", n, bound)
		return
	}
	for range n {
		x := g.decodeTransfer(d)
		if d.Err() != nil {
			return
		}
		g.dur.transfers = append(g.dur.transfers, x)
	}
	slices.SortFunc(g.dur.transfers, visitOrder)
	for n := range g.dur.transfers {
		g.dur.flows = append(g.dur.flows, g.transferTrees(n))
	}
	g.decodeLosses(d)
	g.decodeShips(d)
	g.decodeMedia(d)
	g.decodeBroken(d)
	g.boxlife.DecodeRegion(d)
	g.dur.egressUsed = d.Float()
	if d.Err() == nil && (!detmath.IsFinite(g.dur.egressUsed) || g.dur.egressUsed < 0) {
		d.Fail("durability: free egress used %v negative or not finite", g.dur.egressUsed)
	}
	g.boxlife.DecodeRecovery(d, g.hasImage)
	g.restock()
}

// decodeTransfer reads one transfer, refusing a sequence number not below
// the counter or used twice, a policy, box or target the section or the
// scenario does not hold, and a figure negative or not finite.
func (g *Game) decodeTransfer(d *decoder) transfer {
	var x transfer
	x.seq = d.Int()
	x.policy = d.String()
	leg := d.Int()
	from := d.String()
	x.to = d.String()
	x.start = d.Int()
	x.phase = transferPhase(d.Enum(uint8(transferPhases), "transfer phase"))
	x.kb = d.Float()
	x.reserved = d.Float()
	x.egressKB = d.Float()
	x.what = d.String()
	x.point = d.Int()
	x.chain = d.Int()
	x.gb = d.Float()
	x.usable = d.Bool()
	x.failReason, x.failTarget = d.String(), d.String()
	if d.Err() != nil {
		return x
	}
	i, ok := g.fleet.Index(from)
	if x.phase == transferRestoring || x.phase == transferReplaying {
		g.checkRestoreTransfer(d, x, leg, i, ok)
		x.leg, x.from = 0, i
		return x
	}
	g.checkPolicyTransfer(d, x, leg, from, ok)
	x.leg, x.from = int(leg), i
	return x
}

// checkPolicyTransfer refuses a run's transfer whose policy, leg, box or
// phase the section does not hold, or with a figure negative or not finite.
func (g *Game) checkPolicyTransfer(d *decoder, x transfer, leg int64, from string, fromOK bool) {
	k := g.policyIndex(x.policy)
	switch {
	case x.seq < 0 || x.seq >= g.dur.nextTransfer ||
		slices.ContainsFunc(g.dur.transfers, func(o transfer) bool { return o.seq == x.seq }):
		d.Fail("durability: transfer %d out of sequence or twice", x.seq)
	case k < 0:
		d.Fail("durability: transfer %d of policy %q, which the section does not hold", x.seq, x.policy)
	case leg < 0 || leg >= int64(len(g.dur.policies[k].set.Where)) || g.dur.policies[k].set.Where[leg] != x.to:
		d.Fail("durability: transfer %d to %q, not its policy's target %d", x.seq, x.to, leg+1)
	case !fromOK:
		d.Fail("durability: transfer %d from %q, which the scenario does not hold", x.seq, from)
	case (x.phase == transferShipping) != (g.dur.policies[k].set.Kind == registry.PolicyContinuous):
		d.Fail("durability: transfer %d's phase does not fit policy %q's kind", x.seq, x.policy)
	case x.failReason != "" && !slices.Contains([]string{reasonTargetFull, reasonUnreachable, reasonSourceDown, reasonLineDown}, x.failReason):
		d.Fail("durability: transfer %d failed for %q, no reason a run fails for", x.seq, x.failReason)
	case slices.ContainsFunc([]float64{x.kb, x.reserved, x.egressKB, x.gb}, func(v float64) bool { return !detmath.IsFinite(v) || v < 0 }):
		d.Fail("durability: transfer %d has a figure negative or not finite", x.seq)
	}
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
func (g *Game) checkPolicies(d *decoder, ps []policyState) {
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
		if pr := g.sc.CheckPolicy(g.set, p.id, p.set, others); pr != nil && d.Err() == nil {
			d.Fail("durability: policy %q: %s: %s", p.id, pr.Field, pr.Msg)
		}
	}
}

// decodeCopy reads one copy, refusing a target the scenario does not
// hold and a size negative or not finite.
func (g *Game) decodeCopy(d *decoder) copyState {
	var c copyState
	c.policy = d.String()
	c.what = d.String()
	c.target = d.String()
	c.point = d.Int()
	c.gb = d.Float()
	c.chain = d.Int()
	c.lockEnd = d.Int()
	c.expires = d.Int()
	c.usable = d.Bool()
	c.test = copyTest(d.Enum(uint8(copyTestStates), "copy test"))
	if d.Err() != nil {
		return c
	}
	if !detmath.IsFinite(c.gb) || c.gb < 0 {
		d.Fail("durability: a copy's size %v negative or not finite", c.gb)
	}
	box := c.target
	if _, b, ok := registry.SplitRef(c.target, registry.WhereRemovable); ok {
		box = b
	}
	if _, ok := g.fleet.Index(box); !ok {
		d.Fail("durability: a copy kept on %q, which the scenario does not hold", c.target)
	}
	return c
}
