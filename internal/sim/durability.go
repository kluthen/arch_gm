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

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/books"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/boxlife"
	"github.com/kluthen/arch_gm/internal/sim/disks"
	"github.com/kluthen/arch_gm/internal/sim/site"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// records are the game's backups, each of durability's types' records side
// by side (MS v0.5.2 §8), the front's: its policies in creation order, the
// starting state's first; its copies in the order they were made; the
// transfers in progress in their visiting order, with their book.
type records struct {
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

// front is durability's front (MS v0.5.2 §8): its records, its types, each
// bound to its records and to the lower things it reads, the view, and the
// phases' order. Transfers hands back a leg moved whole, a leg failed, a run
// ended or the KB a standing transfer shipped, and the front hands it on to
// the copies, the transfers' next leg, the media and the policies, or the
// shipping, in today's order; it calls the restores, then the losses. It
// holds no game: what it asks of the coordinator goes through siteAsks.
//
// @spec-link [[specification_sim_durability_receivers]]
// @spec-link [[specification_sim_durability_front]]
type front struct {
	records
	policies  policies
	copies    copies
	estimates estimates
	transfers transfers
	media     media
	shipping  shipping
	// choices are the restore choices, restores the restores and tests.
	choices  restoreChoices
	restores restores
	losses   losses
	recovery recovery
	// view is the reads, holders the stored totals' holders, asked by
	// whichever changes; asks answer the transfers' and the restores' asks.
	view    durabilityView
	holders holders
	asks    frontAsks
	lo      lower // the lower things the front reads
}

// lower is the lower things durability's types read, each a concrete
// pointer into the game, each type keeping those it reads.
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

// siteAsks are what durability asks of the coordinator, the site joins it
// does not hold: whether a site box's console answers the player, and an
// action failed, said in the action's own wording.
type siteAsks interface {
	consoleAnswers(i int) bool
	actionFailed(kind string, i int, reason string)
}

// build binds each type to its records, the lower things lo, the siblings
// it calls down to and its asks (the front's), then takes the starting
// state's policies and their copies: each copy full, a chain of its own, its
// size the file's or that of what it protects at the start.
func (f *front) build(lo lower, site siteAsks) {
	f.lo = lo
	rec := &f.records
	f.asks = frontAsks{restores: &f.restores, shipping: &f.shipping, losses: &f.losses, recovery: &f.recovery, site: site}
	f.view = durabilityView{f: f}
	f.holders = holders{disk: lo.disk, copies: &f.copies, transfers: &f.transfers, tests: &f.restores, logs: &f.shipping}
	f.estimates.bind(lo, &rec.policies, &rec.copies)
	f.media.bind(lo, &rec.media, &rec.policies, &rec.copies)
	f.copies.bind(lo, &rec.copies, &rec.policies, &f.estimates, &f.media, &f.holders)
	f.transfers.bind(lo, &rec.transfers, &rec.book, &rec.policies, &rec.copies, &f.estimates, &f.media, &f.holders, &f.asks)
	f.shipping.bind(lo, &rec.ships, &rec.policies, &rec.copies, &rec.transfers, &f.transfers, &f.estimates, &f.holders)
	f.policies.bind(lo, &rec.policies, &rec.ships, &rec.transfers, &rec.copies, &f.transfers, &f.shipping, &f.media)
	f.choices.bind(lo, rec, &f.shipping, &f.estimates, &f.media, &f.asks)
	f.restores.bind(lo, rec, &f.choices, &f.transfers, &f.estimates, &f.media, &f.holders, &f.asks)
	f.recovery.bind(lo, &f.restores)
	f.losses.bind(lo, rec, &f.recovery)
	rec.loss = make([]dataLoss, lo.disk.DataCount())
	var chain int64
	for _, p := range lo.sc.Policies {
		set := p.Settings()
		rec.policies.add(p.ID, set, 0)
		chain = f.copies.addStarting(p, set, chain)
	}
	for _, p := range rec.policies {
		if p.Set().Kind == registry.PolicyContinuous {
			f.shipping.start(p.ID(), 0, sinceStart)
		}
	}
	f.holders.ask()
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

// resave applies set_policy's checked parameters b to policy id, as the
// action does in the queue phase: a re-save ends the revealed broken backups
// on what the policy protects (the losses'), once the policies applied it.
func (f *front) resave(id string, b registry.Block) {
	if what := f.policies.apply(id, b); what != "" {
		f.losses.endBroken(what)
	}
}

// move moves each transfer after the flow (transfers.move), then hands
// each standing transfer's KB shipped to the shipping, in the visiting
// order, a broken backup on what its policy protects breaking its segments;
// the shipping then says the logs caught up.
func (f *front) move(t int64) error {
	if err := f.transfers.move(t); err != nil {
		return err
	}
	for k := range f.records.transfers {
		if x, kb, ok := f.transfers.shippedKB(k); ok {
			f.shipping.ship(x, kb, t, f.losses.backupBroken(x.Policy()))
		}
	}
	f.shipping.shipped()
	return nil
}

// phase is the run phase's durability (MS v0.5 §14.1, §19): at t, the
// region's outage whose time has passed ended and the losses due settled,
// every tick; then, when durability has work, at a month's start the egress
// moved before it is charged and the free GB start again; the transfers
// moved whole ended, the couriers due arrive, the restores' phases, the
// reinstalls due; each policy due at t starts a run, the ones whose run is
// still in progress skipped and reported so; the restore tests due; and
// each transfer's way settled. The run phase's layout follows (runPhase).
func (f *front) phase(t int64) {
	f.lo.boxlife.EndRegionOutage(t)
	f.losses.settleDue(t)
	if !f.hasWork() {
		return
	}
	if t > 0 && f.transfers.startsMonth(t) {
		f.transfers.chargeMonth()
	}
	f.finishTransfers(t)
	f.media.arrivals(t)
	f.restores.phase(t)
	f.recovery.phase(t)
	for k := range f.records.policies {
		p := &f.records.policies[k]
		switch {
		case !f.policies.runDue(p.Set(), t):
		case f.records.transfers.running(p.ID()):
			f.records.policies.report(p.ID(), skippedRun(t))
		default:
			f.handOn(f.transfers.startRun(k, t))
		}
	}
	f.restores.tests(t)
	f.settleWays()
}

// hasWork tells whether durability has work this tick: a policy, a
// transfer, a removable disk, a restore, a layout pending or a reinstall.
func (f *front) hasWork() bool {
	return len(f.records.policies) > 0 || len(f.records.transfers) > 0 || len(f.records.media) > 0 || len(f.records.restores) > 0 ||
		f.book.layoutPending() || f.lo.boxlife.AnyReinstall()
}

// settleWays settles each transfer's way: a standing transfer's shipping, a
// restore's pause or resume, a run's failure, which may start the run's next
// leg anywhere in the order: the scan starts again, each check reading the
// same state.
func (f *front) settleWays() {
	for k := 0; k < len(f.records.transfers); {
		x := &f.records.transfers[k]
		reason := f.transfers.wayFails(x)
		switch {
		case x.Phase() == transferShipping:
			f.shipping.way(x, reason)
		case x.Phase() == transferRestoring || x.Phase() == transferReplaying:
			f.restores.way(x, reason)
		case reason != "":
			f.handOn(f.transfers.fail(k, reason))
			k = 0
			continue
		}
		k++
	}
}

// ransomware is the attacker with credentials (MS v0.5 §17), a routine of
// durability: every copy lost but those under an object lock and the
// removable disks carried off, every data lost, every server and database
// box encrypted and down, a restore or a test on it failed, reason
// ransomware. It tells whether it had an effect.
//
// @spec-link [[rule_ransomware_event]]
func (f *front) ransomware() bool {
	lo := f.lo
	effect := false
	kept := f.records.copies[:0:0]
	for _, c := range f.records.copies {
		if f.spared(c) {
			kept = append(kept, c)
		} else {
			effect = true
		}
	}
	f.records.copies = kept
	if f.shipping.ransom() {
		effect = true
	}
	for i := range lo.fleet.Count() {
		if !f.recovery.hasImage(i) {
			continue
		}
		wasEncrypted := lo.boxlife.Encrypt(i)
		if f.restores.at(i) >= 0 || lo.boxlife.Reinstalling(i) {
			effect = true
		}
		f.recovery.failInto(i, reasonRansomware)
		if wasEncrypted {
			continue
		}
		effect = true
		if lo.fleet.State(i) != registry.BoxDown {
			lo.boxlife.Change(i, registry.BoxChange{To: registry.BoxDown}, *lo.tick, false)
		}
		lo.outbox.Notify(*lo.tick, NoticeBoxEncrypted, Critical, fmt.Sprintf("Box %s is encrypted: pay or restore. Ransom note: your files are gone.", lo.fleet.ID(i)),
			Field{Name: "box", Value: lo.fleet.ID(i)})
	}
	for k := range lo.disk.DataCount() {
		f.losses.lose(k, 1, true, causeRansomware)
		effect = true
	}
	f.holders.ask()
	return effect
}

// spared tells whether copy c survives ransomware: under an object lock
// still in force, or on a removable disk carried away from its box.
func (f *front) spared(c copyState) bool {
	if c.LockEnd() > *f.lo.tick {
		return true
	}
	if _, _, removable := registry.SplitRef(c.Target(), registry.WhereRemovable); removable {
		d := f.choices.copyDisk(c)
		return d >= 0 && !f.media.at(d).home()
	}
	return false
}

// cloudBox tells whether box i is rented in the cloud: it stands on no site.
func (f *front) cloudBox(i int) bool { return f.lo.hardware.Place(i) == outside }

// regionOutage starts a cloud region's outage until end (MS v0.5 §17), a
// routine of durability, the outage's state boxlife's: every cloud box stops
// serving and cannot be reached until it ends, its state unchanged, a
// restore it reaches failed; with dataLost their data and copies are gone.
// It tells whether it had an effect.
//
// @spec-link [[rule_region_outage_event]]
func (f *front) regionOutage(end int64, dataLost bool) bool {
	lo := f.lo
	effect := false
	if lo.boxlife.StartRegionOutage(end) {
		effect = true
		lo.outbox.Notify(*lo.tick, NoticeRegionOutage, Warning, fmt.Sprintf("The cloud region is out until about %s.", registry.InstantText(lo.clock.Instant(end))),
			Field{Name: "until", Value: registry.InstantText(lo.clock.Instant(end))})
	}
	for i := range lo.fleet.Count() {
		if f.cloudBox(i) {
			f.recovery.failInto(i, reasonRegionOutage)
		}
	}
	if !dataLost {
		return effect
	}
	for k := range lo.disk.DataCount() {
		if f.cloudBox(lo.disk.DataBox(k)) {
			f.losses.lose(k, 1, true, causeRegion)
			effect = true
		}
	}
	kept := f.records.copies[:0:0]
	for _, c := range f.records.copies {
		if _, _, removable := registry.SplitRef(c.Target(), registry.WhereRemovable); removable || !f.cloudBox(f.estimates.targetBox(c.Target())) {
			kept = append(kept, c)
		} else {
			effect = true
		}
	}
	f.records.copies = kept
	if f.shipping.region() {
		effect = true
	}
	f.holders.ask()
	return effect
}

// frontAsks answer, for the front, what its types ask of what they do not
// hold: the transfers' (transferAsks: a restore leg's asked rate and read
// class, the restores'; a standing transfer's asked rate, the shipping's;
// whether a broken backup is on what a policy protects, the losses') and the
// restores' and the restore choices' (restoreAsks: the recovery's and the
// losses', and the two site joins, the coordinator's through siteAsks).
type frontAsks struct {
	restores *restores
	shipping *shipping
	losses   *losses
	recovery *recovery
	site     siteAsks
}

func (a *frontAsks) restoreAsked(x *transfer, to int, crossing map[lineKey]int) float64 {
	return a.restores.asked(x, to, crossing)
}

func (a *frontAsks) restoreRead(x *transfer) (pathStep, bool)     { return a.restores.read(x) }
func (a *frontAsks) shipAsked(x *transfer, asked float64) float64 { return a.shipping.asked(x, asked) }
func (a *frontAsks) broken(policy string) bool                    { return a.losses.backupBroken(policy) }
func (a *frontAsks) hasImage(i int) bool                          { return a.recovery.hasImage(i) }
func (a *frontAsks) downForRecovery(i int) bool                   { return a.recovery.downForRecovery(i) }
func (a *frontAsks) needsSwap(i int) bool                         { return a.recovery.needsSwap(i) }
func (a *frontAsks) consoleAnswers(i int) bool                    { return a.site.consoleAnswers(i) }
func (a *frontAsks) reinstallView(i int) RestoreView              { return a.recovery.reinstallView(i) }
func (a *frontAsks) actionFailed(kind string, i int, reason string) {
	a.site.actionFailed(kind, i, reason)
}
func (a *frontAsks) beginReinstall(i int, t int64)              { a.recovery.beginReinstall(i, t) }
func (a *frontAsks) enterRestoring(i int)                       { a.recovery.enterRestoring(i) }
func (a *frontAsks) leaveRestoring(i int, to registry.BoxState) { a.recovery.leaveRestoring(i, to) }
func (a *frontAsks) bootAfterRecovery(i int)                    { a.recovery.bootAfterRecovery(i) }
func (a *frontAsks) cover(c lossCover)                          { a.losses.cover(c) }
func (a *frontAsks) uncover(c lossCover)                        { a.losses.uncover(c) }
func (a *frontAsks) coverLosses(c lossCover, rpo, rto int64)    { a.losses.coverLosses(c, rpo, rto) }
func (a *frontAsks) revealBroken(what string)                   { a.losses.revealBroken(what) }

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
		return g.fleet.AnyStores() || policyActionReachable(g.sc, g.set)
	},
	encode: encodeDurabilityParts,
	decode: decodeDurabilityParts,
}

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

// policyActionReachable tells whether scenario sc makes a policy action
// available, or an offer can unlock one.
func policyActionReachable(sc *scenario.Scenario, set *registry.Set) bool {
	isPolicy := func(kind string) bool {
		e, err := set.Actions.Lookup(kind)
		if err != nil {
			return false
		}
		_, restore := e.Impl.(registry.RestoreAction)
		return registry.RouteOf(e.Impl) == registry.RoutePolicy || restore
	}
	found := slices.ContainsFunc(sc.Availability.Actions, isPolicy)
	sc.OfferEffects(func(_, _ int, ev registry.EffectValue) {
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
		func(g *Game, e *encoder) { encodePolicies(e, g.front.records.policies) },
		func(g *Game, d *decoder) { g.front.records.policies = decodePolicies(d, g.sc, g.set) },
	},
	{ // copies, group 2
		func(g *Game, e *encoder) { encodeCopies(e, g.front.records.copies) },
		func(g *Game, d *decoder) { g.front.records.copies = decodeCopies(d, &g.fleet) },
	},
	{ // transfers, group 3: the next sequence number
		func(g *Game, e *encoder) { g.front.book.encodeNext(e) },
		func(g *Game, d *decoder) { g.front.book.decodeNext(d) },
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
	{ // losses, group 5
		func(g *Game, e *encoder) { g.front.losses.encode(e) },
		func(g *Game, d *decoder) { g.front.losses.decode(d) },
	},
	{ // shipping, group 6
		func(g *Game, e *encoder) { g.front.shipping.encode(e) },
		func(g *Game, d *decoder) { g.front.shipping.decode(d) },
	},
	{ // media, group 7
		func(g *Game, e *encoder) { g.front.media.encode(e) },
		func(g *Game, d *decoder) { g.front.media.decode(d) },
	},
	{ // losses, group 8
		func(g *Game, e *encoder) { g.front.losses.encodeBroken(e) },
		func(g *Game, d *decoder) { g.front.losses.decodeBroken(d) },
	},
	{ // boxlife: the region's outage
		func(g *Game, e *encoder) { g.boxlife.EncodeRegion(e) },
		func(g *Game, d *decoder) { g.boxlife.DecodeRegion(d) },
	},
	{ // transfers, group 9: the month's free egress used
		func(g *Game, e *encoder) { g.front.book.encodeEgress(e) },
		func(g *Game, d *decoder) { g.front.book.decodeEgress(d) },
	},
	{ // boxlife: the recovery records
		func(g *Game, e *encoder) { g.boxlife.EncodeRecovery(e) },
		func(g *Game, d *decoder) { g.boxlife.DecodeRecovery(d, g.front.recovery.hasImage) },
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
	g.front.book.removeTrees(&g.traffic)
	g.front.records = records{loss: make([]dataLoss, g.disk.DataCount())}
	for _, p := range durabilityParts {
		if p.decode(g, d); d.Err() != nil {
			return
		}
	}
	g.front.transfers.describe()
	g.front.holders.ask()
}
