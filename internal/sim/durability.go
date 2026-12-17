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
	g.askHolders()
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
// data section: its parts (durabilityParts), the policies, the copies, the
// next transfer sequence number, the restores, the transfers in progress,
// the losses, the logs, the removable disks, the broken backups, the
// region's outage, the month's free egress used so far and the recovery
// records. It is present when the scenario declares policies or an image_gb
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
	encode: encodeDurabilityParts,
	decode: decodeDurabilityParts,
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

// durabilityPart is one part of the durability section (MS v0.5.2 §11.2):
// written and read by the type that owns what it holds, with no header, so
// the parts in turn give the section's bytes.
type durabilityPart struct {
	encode func(g *Game, e *encoder)
	decode func(g *Game, d *decoder)
}

// durabilityParts are the durability section's parts, in their byte order
// (specification_sim_durability_save_parts), each named with its owner and
// its group.
var durabilityParts = [...]durabilityPart{
	{ // policies, group 1
		func(g *Game, e *encoder) { encodePolicies(e, g.dur.policies) },
		func(g *Game, d *decoder) { g.dur.policies = decodePolicies(d, g.sc, g.set) },
	},
	{ // copies, group 2
		func(g *Game, e *encoder) { encodeCopies(e, g.dur.copies) },
		func(g *Game, d *decoder) { g.dur.copies = decodeCopies(d, &g.fleet) },
	},
	{ // transfers, group 3: the next sequence number
		func(g *Game, e *encoder) { e.Int(g.dur.nextTransfer) },
		func(g *Game, d *decoder) { g.dur.nextTransfer = decodeNextTransfer(d) },
	},
	{(*Game).encodeRestores, (*Game).decodeRestores},   // restores, group 10 (the coordinator's)
	{(*Game).encodeTransfers, (*Game).decodeTransfers}, // transfers, group 4
	{(*Game).encodeLosses, (*Game).decodeLosses},       // losses, group 5 (the coordinator's)
	{(*Game).encodeShips, (*Game).decodeShips},         // shipping, group 6
	{(*Game).encodeMedia, (*Game).decodeMedia},         // media, group 7
	{(*Game).encodeBroken, (*Game).decodeBroken},       // losses, group 8 (the coordinator's)
	{ // boxlife: the region's outage
		func(g *Game, e *encoder) { g.boxlife.EncodeRegion(e) },
		func(g *Game, d *decoder) { g.boxlife.DecodeRegion(d) },
	},
	{ // transfers, group 9: the month's free egress used
		func(g *Game, e *encoder) { e.Float(g.dur.egressUsed) },
		func(g *Game, d *decoder) { g.dur.egressUsed = decodeEgress(d) },
	},
	{ // boxlife: the recovery records
		func(g *Game, e *encoder) { g.boxlife.EncodeRecovery(e) },
		func(g *Game, d *decoder) { g.boxlife.DecodeRecovery(d, g.hasImage) },
	},
}

// encodeDurabilityParts writes the durability section, part by part.
func encodeDurabilityParts(g *Game, e *encoder) {
	for _, p := range durabilityParts {
		p.encode(g, e)
	}
}

// decodeDurabilityParts reads what encodeDurabilityParts writes over a
// durability emptied of the built game's (its standing transfers' trees
// taken out of the flow's plan), part by part until one refuses the save;
// then, once, what derives from the parts: the transfers' trees in the
// flow's plan, in the visiting order, and the stored totals.
func decodeDurabilityParts(g *Game, d *decoder) {
	for _, f := range g.dur.flows {
		f.remove(&g.traffic)
	}
	g.dur = durabilityState{loss: make([]dataLoss, g.disk.DataCount())}
	for _, p := range durabilityParts {
		if p.decode(g, d); d.Err() != nil {
			return
		}
	}
	for n := range g.dur.transfers {
		g.dur.flows = append(g.dur.flows, g.transferTrees(n))
	}
	g.askHolders()
}
