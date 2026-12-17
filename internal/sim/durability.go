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
	"github.com/kluthen/arch_gm/internal/sim/books"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/boxlife"
	"github.com/kluthen/arch_gm/internal/sim/disks"
	"github.com/kluthen/arch_gm/internal/sim/site"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// durabilityState is the game's backups, each of durability's types' state
// side by side (MS v0.5.2 §8): its policies in creation order, the starting
// state's first; its copies in the order they were made; the transfers in
// progress in their visiting order, with their book. It is the front's, the
// coordinator's until the front is a type of its own.
type durabilityState struct {
	policies  policyList
	copies    copyList
	transfers transferList
	// book is the transfers' sequence number, the month's free egress used
	// and their trees in the flow's plan (transfers.go).
	book transferBook
	// ships are the continuous policies' logs, in the policies' order;
	// media the removable disks away from their plain state, in the part
	// list's order.
	ships shipList
	media mediumList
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

// front is durability's six types, each bound to its records and to the
// lower things it reads, and the front's hand-on of a run's outcomes (MS
// v0.5.2 §8; the coordinator's until the front is a type of its own):
// transfers hands back a leg moved whole, a leg failed or a run ended, and
// the front hands it on to the copies, the transfers' next leg, or the media
// and the policies, in today's order.
//
// @spec-link [[specification_sim_durability_receivers]]
type front struct {
	policies  policies
	copies    copies
	estimates estimates
	transfers transfers
	media     media
	shipping  shipping
	// choices are the restore choices, restores the restores and tests.
	choices  restoreChoices
	restores restores
	// holders are the stored totals' holders, asked by whichever changes.
	holders holders
}

// lower is the lower things durability's types read, each a concrete
// pointer into the game; each type keeps those it reads.
type lower struct {
	clock    *clock
	tick     *int64
	sc       *scenario.Scenario
	set      *registry.Set
	disk     *disks.Disks
	fleet    *boxes.Fleet
	hardware *site.Hardware
	books    *books.Books
	traffic  *traffic.Traffic
	groups   *flowGroups
	boxlife  *boxlife.Boxlife
	outbox   *noticeOutbox
}

// bind hands each type its records in dur, the lower things lo, its
// siblings it calls down to, the transfers their asks and the restores and
// restore choices theirs, rasks; the restores are the restore tests' holder.
func (f *front) bind(lo lower, dur *durabilityState, asks transferAsks, rasks restoreAsks) {
	f.holders = holders{disk: lo.disk, copies: &f.copies, transfers: &f.transfers, tests: &f.restores, logs: &f.shipping}
	f.estimates.bind(lo, &dur.policies, &dur.copies)
	f.media.bind(lo, &dur.media, &dur.policies, &dur.copies)
	f.copies.bind(lo, &dur.copies, &dur.policies, &f.estimates, &f.media, &f.holders)
	f.transfers.bind(lo, &dur.transfers, &dur.book, &dur.policies, &dur.copies, &f.estimates, &f.media, &f.holders, asks)
	f.shipping.bind(lo, &dur.ships, &dur.policies, &dur.copies, &dur.transfers, &f.transfers, &f.estimates, &f.holders)
	f.policies.bind(lo, &dur.policies, &dur.ships, &dur.transfers, &dur.copies, &f.transfers, &f.shipping, &f.media)
	f.choices.bind(lo, dur, &f.shipping, &f.estimates, &f.media, rasks)
	f.restores.bind(lo, dur, &f.choices, &f.transfers, &f.estimates, &f.media, &f.holders, rasks)
}

// handOn hands a run's outcome on until the run goes on with a leg or ends
// (MS v0.5 §14.1): a leg moved whole keeps its copy, then starts the next
// leg, or fails when no disk takes the copy; a failed leg goes on to the
// next target from the first, or ends the run; an ended run sends its
// couriers, then reports.
func (f *front) handOn(o legOutcome) {
	for {
		switch o.kind {
		case outLegMoved:
			if reason := f.copies.make(o.x, o.t); reason != "" {
				o = f.transfers.failed(o.x, reason, o.t)
			} else {
				o = f.transfers.nextLeg(o.x, o.t)
			}
		case outLegFailed:
			o = f.transfers.legFailed(o.x, o.t)
		case outRunEnded:
			f.media.carryRun(o.x.Policy(), o.x.Point(), o.t)
			f.policies.endRun(o.x, o.t)
			return
		default:
			return
		}
	}
}

// finishTransfers ends, at t, the transfers moved whole, each handed on as
// it ends: a new leg may land anywhere in the order, so the scan starts
// again after each.
func (f *front) finishTransfers(t int64) {
	for o := f.transfers.takeMoved(t); o.kind == outLegMoved; o = f.transfers.takeMoved(t) {
		f.handOn(o)
	}
}

// backupNow runs policy id at t, as the backup action does in the queue
// phase: a policy deleted or running since the action was checked is not
// run.
func (f *front) backupNow(id string, t int64) {
	if k, ok := f.policies.runnable(id); ok {
		f.handOn(f.transfers.startRun(k, t))
	}
}

// durAsks answer the transfers' asks of what they do not hold, through the
// coordinator until the front and the losses are types of their own: a
// restore leg's asked rate and read class (the restores'), a continuous
// policy's log (its asked rate, what it shipped), and whether a policy's
// backup is broken.
type durAsks struct{ g *Game }

func (a durAsks) restoreAsked(x *transfer, to int, crossing map[lineKey]int) float64 {
	return a.g.front.restores.asked(x, to, crossing)
}

func (a durAsks) restoreRead(x *transfer) (pathStep, bool) { return a.g.front.restores.read(x) }

func (a durAsks) shipAsked(x *transfer, asked float64) float64 {
	return a.g.front.shipping.asked(x, asked)
}

func (a durAsks) ship(x *transfer, kb float64, t int64) {
	a.g.front.shipping.ship(x, kb, t, a.g.backupBroken(x.Policy()))
}

func (a durAsks) shipped() { a.g.front.shipping.shipped() }

func (a durAsks) broken(policy string) bool { return a.g.backupBroken(policy) }

// restoreAdapter answers the restores' and the restore choices' asks
// (restoreAsks) through the coordinator until the losses and the recovery
// are types of their own (19c): reads of the recovery and a site box's
// console; writes: actionFailed, beginReinstall, enterRestoring,
// leaveRestoring, bootAfterRecovery (the recovery's and the site's), cover,
// uncover, coverLosses and revealBroken (the losses').
type restoreAdapter struct{ g *Game }

func (a restoreAdapter) hasImage(i int) bool                        { return a.g.hasImage(i) }
func (a restoreAdapter) downForRecovery(i int) bool                 { return a.g.downForRecovery(i) }
func (a restoreAdapter) needsSwap(i int) bool                       { return a.g.needsSwap(i) }
func (a restoreAdapter) consoleAnswers(i int) bool                  { return a.g.consoleAnswers(i) }
func (a restoreAdapter) reinstallView(i int) RestoreView            { return a.g.reinstallView(i) }
func (a restoreAdapter) beginReinstall(i int, t int64)              { a.g.beginReinstall(i, t) }
func (a restoreAdapter) enterRestoring(i int)                       { a.g.enterRestoring(i) }
func (a restoreAdapter) bootAfterRecovery(i int)                    { a.g.bootAfterRecovery(i) }
func (a restoreAdapter) cover(r *restoreState)                      { a.g.cover(r) }
func (a restoreAdapter) uncover(r *restoreState)                    { a.g.uncover(r) }
func (a restoreAdapter) revealBroken(what string)                   { a.g.revealBroken(what) }
func (a restoreAdapter) leaveRestoring(i int, to registry.BoxState) { a.g.leaveRestoring(i, to) }

func (a restoreAdapter) actionFailed(kind string, i int, reason string) {
	a.g.actionFailed(kind, i, reason)
}

func (a restoreAdapter) coverLosses(r *restoreState, o restoreOutcome, t int64) {
	a.g.coverLosses(r, o, t)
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
	lo := lower{clock: &g.clock, tick: &g.tick, sc: g.sc, set: g.set, disk: &g.disk, fleet: &g.fleet, hardware: &g.hardware,
		books: &g.books, traffic: &g.traffic, groups: &g.groups, boxlife: &g.boxlife, outbox: &g.outbox}
	g.front.bind(lo, &g.dur, durAsks{g}, restoreAdapter{g})
	g.dur.loss = make([]dataLoss, g.disk.DataCount())
	var chain int64
	for _, p := range g.sc.Policies {
		set := p.Settings()
		g.dur.policies.add(p.ID, set, 0)
		chain = g.front.copies.addStarting(p, set, chain)
	}
	for _, p := range g.dur.policies {
		if p.Set().Kind == registry.PolicyContinuous {
			g.front.shipping.start(p.ID(), 0, sinceStart)
		}
	}
	g.front.holders.ask()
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
	{ // restores, group 10
		func(g *Game, e *encoder) { g.front.restores.encode(e) },
		func(g *Game, d *decoder) { g.front.restores.decode(d) },
	},
	{ // transfers, group 4, each checked against its source's records
		func(g *Game, e *encoder) { g.front.transfers.encode(e) },
		func(g *Game, d *decoder) {
			g.front.transfers.decode(d, func(x *transfer, leg int64, from string, box int, fromOK bool) {
				checkTransferSource(g, d, x, leg, from, box, fromOK)
			})
		},
	},
	{(*Game).encodeLosses, (*Game).decodeLosses}, // losses, group 5 (the coordinator's)
	{ // shipping, group 6
		func(g *Game, e *encoder) { g.front.shipping.encode(e) },
		func(g *Game, d *decoder) { g.front.shipping.decode(d) },
	},
	{ // media, group 7
		func(g *Game, e *encoder) { g.front.media.encode(e) },
		func(g *Game, d *decoder) { g.front.media.decode(d) },
	},
	{(*Game).encodeBroken, (*Game).decodeBroken}, // losses, group 8 (the coordinator's)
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
	g.front.transfers.describe()
	g.front.holders.ask()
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
	if t > 0 && g.front.transfers.startsMonth(t) {
		g.front.transfers.chargeMonth()
	}
	g.front.finishTransfers(t)
	g.front.media.arrivals(t)
	g.front.restores.phase(t)
	g.recoveryPhase(t)
	for k := range g.dur.policies {
		p := &g.dur.policies[k]
		switch {
		case !g.front.policies.runDue(p.Set(), t):
		case g.dur.transfers.running(p.ID()):
			g.dur.policies.report(p.ID(), skippedRun(t))
		default:
			g.front.handOn(g.front.transfers.startRun(k, t))
		}
	}
	g.front.restores.tests(t)
	g.settleWays()
}

// settleWays settles each transfer's way: a standing transfer's shipping, a
// restore's pause or resume, a run's failure, which may start the run's next
// leg anywhere in the order: the scan starts again, each check reading the
// same state.
func (g *Game) settleWays() {
	for k := 0; k < len(g.dur.transfers); {
		x := &g.dur.transfers[k]
		reason := g.front.transfers.wayFails(x)
		switch {
		case x.Phase() == transferShipping:
			g.front.shipping.way(x, reason)
		case x.Phase() == transferRestoring || x.Phase() == transferReplaying:
			g.front.restores.way(x, reason)
		case reason != "":
			g.front.handOn(g.front.transfers.fail(k, reason))
			k = 0
			continue
		}
		k++
	}
}
