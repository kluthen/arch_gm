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
	"slices"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// durabilityState is the game's backups, each of durability's types' state
// side by side (MS v0.5.2 §8): its policies in creation order, the starting
// state's first; its copies in the order they were made; the transfers in
// progress in their visiting order, with their book. It is the front's, the
// coordinator's until the front is a type of its own.
type durabilityState struct {
	policies  policies
	copies    copies
	transfers transfers
	// book is the transfers' sequence number, the month's free egress used
	// and their trees in the flow's plan (transfers.go).
	book transferBook
	// ships are the continuous policies' logs, in the policies' order;
	// media the removable disks away from their plain state, in the part
	// list's order.
	ships shipping
	media media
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
		g.dur.policies.add(p.ID, set, 0)
		chain = g.addStartingCopies(p, set, chain)
	}
	for _, p := range g.dur.policies {
		if p.Set().Kind == registry.PolicyContinuous {
			g.startShipping(p.ID(), 0, sinceStart)
		}
	}
	g.askHolders()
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
		func(g *Game, e *encoder) { g.dur.book.encodeNext(e) },
		func(g *Game, d *decoder) { g.dur.book.decodeNext(d) },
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
		func(g *Game, e *encoder) { g.dur.book.encodeEgress(e) },
		func(g *Game, d *decoder) { g.dur.book.decodeEgress(d) },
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
	g.dur.book.removeTrees(&g.traffic)
	g.dur = durabilityState{loss: make([]dataLoss, g.disk.DataCount())}
	for _, p := range durabilityParts {
		if p.decode(g, d); d.Err() != nil {
			return
		}
	}
	g.describeTransfers()
	g.askHolders()
}

// durabilityPhase starts the runs due at t and settles what the state
// changes of the queue phase did to the transfers, before the flow: at a
// month's start, the egress moved before it is charged and the free GB
// start again; the couriers due arrive; each policy due at t starts a run,
// the ones whose run is still in progress skipped and reported so; a
// transfer whose source, way or target fails fails and says so, a
// continuous policy's standing transfer stopping its shipping instead. The
// run phase's layout follows (runPhase).
func (g *Game) durabilityPhase(t int64) {
	g.lossPhase(t)
	if len(g.dur.policies) == 0 && len(g.dur.transfers) == 0 && len(g.dur.media) == 0 && len(g.dur.restores) == 0 && !g.dur.book.layoutPending() && !g.boxlife.AnyReinstall() {
		return
	}
	if t > 0 && g.startsMonth(t) {
		for k := range g.dur.transfers {
			g.chargeEgress(&g.dur.transfers[k])
		}
		g.dur.book.resetEgress()
	}
	g.finishTransfers(t)
	g.arrivals(t)
	g.restorePhase(t)
	g.recoveryPhase(t)
	for k := range g.dur.policies {
		p := &g.dur.policies[k]
		switch {
		case !g.runDue(p.Set(), t):
		case g.dur.transfers.running(p.ID()):
			g.dur.policies.report(p.ID(), skippedRun(t))
		default:
			g.startRun(k, t)
		}
	}
	g.policyTests(t)
	g.settleWays()
}

// settleWays settles each transfer's way: a standing transfer's shipping, a
// restore's pause or resume, a run's failure, which may start the run's next
// leg anywhere in the order: the scan starts again, each check reading the
// same state.
func (g *Game) settleWays() {
	for k := 0; k < len(g.dur.transfers); {
		x := &g.dur.transfers[k]
		reason := g.wayFails(x)
		switch {
		case x.Phase() == transferShipping:
			g.shipWay(x, reason)
		case x.Phase() == transferRestoring || x.Phase() == transferReplaying:
			g.restoreWay(x, reason)
		case reason != "":
			g.failTransfer(k, reason)
			k = 0
			continue
		}
		k++
	}
}
