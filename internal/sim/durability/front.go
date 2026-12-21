package durability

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

	"github.com/kluthen/arch_gm/internal/sim/notice"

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

// Front is durability's front (MS v0.5.2 §8): its records, its types, each
// bound to its records and to the lower things it reads, the view, and the
// phases' order. Transfers hands back a leg moved whole, a leg failed, a run
// ended or the KB a standing transfer shipped, and the front hands it on to
// the copies, the transfers' next leg, the media and the policies, or the
// shipping, in today's order; it calls the restores, then the losses. It
// holds no game: what it asks of the coordinator goes through siteAsks.
//
// @spec-link [[specification_sim_durability_receivers]]
// @spec-link [[specification_sim_durability_front]]
type Front struct {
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
	view    View
	holders holders
	asks    frontAsks
	lo      Lower // the lower things the front reads
}

// Lower is the lower things durability's types read, each a concrete
// pointer into the game, each type keeping those it reads.
type Lower struct {
	Clock         *clock
	Tick          *int64
	Scenario      *scenario.Scenario
	Set           *registry.Set
	Disk          *disks.Disks
	Fleet         *boxes.Fleet
	Hardware      *site.Hardware
	Books         *books.Books
	Traffic       *traffic.Traffic
	TransferGroup *traffic.Group
	Boxlife       *boxlife.Boxlife
	Outbox        *noticeOutbox
}

// SiteAsks are what durability asks of the coordinator, the site joins it
// does not hold: whether a site box's console answers the player, and an
// action failed, said in the action's own wording.
type SiteAsks interface {
	ConsoleAnswers(i int) bool
	ActionFailed(kind string, i int, reason string)
}

// Build binds each type to its records, the lower things lo, the siblings
// it calls down to and its asks (the front's), then takes the starting
// state's policies and their copies: each copy full, a chain of its own, its
// size the file's or that of what it protects at the start.
func (f *Front) Build(lo Lower, site SiteAsks) {
	f.lo = lo
	rec := &f.records
	f.asks = frontAsks{restores: &f.restores, shipping: &f.shipping, losses: &f.losses, recovery: &f.recovery, site: site}
	f.view = View{f: f}
	f.holders = holders{disk: lo.Disk, copies: &f.copies, transfers: &f.transfers, tests: &f.restores, logs: &f.shipping}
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
	rec.loss = make([]dataLoss, lo.Disk.DataCount())
	var chain int64
	for _, p := range lo.Scenario.Policies {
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
func (f *Front) handOn(o legOutcome) {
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
func (f *Front) finishTransfers(t int64) {
	for o := f.transfers.takeMoved(t); o.kind == outLegMoved; o = f.transfers.takeMoved(t) {
		f.handOn(o)
	}
}

// BackupNow runs policy id at t, as the backup action does in the queue
// phase: a policy deleted or running since the action was checked is not
// run.
func (f *Front) BackupNow(id string, t int64) {
	if k, ok := f.policies.runnable(id); ok {
		f.handOn(f.transfers.startRun(k, t))
	}
}

// Resave applies set_policy's checked parameters b to policy id, as the
// action does in the queue phase: a re-save ends the revealed broken backups
// on what the policy protects (the losses'), once the policies applied it.
func (f *Front) Resave(id string, b registry.Block) {
	if what := f.policies.apply(id, b); what != "" {
		f.losses.endBroken(what)
	}
}

// Move moves each transfer after the flow (transfers.Move), then hands
// each standing transfer's KB shipped to the shipping, in the visiting
// order, a broken backup on what its policy protects breaking its segments;
// the shipping then says the logs caught up.
func (f *Front) Move(t int64) error {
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

// Phase is the run Phase's durability (MS v0.5 §14.1, §19): at t, the
// region's outage whose time has passed ended and the losses due settled,
// every tick; then, when durability has work, at a month's start the egress
// moved before it is charged and the free GB start again; the transfers
// moved whole ended, the couriers due arrive, the restores' phases, the
// reinstalls due; each policy due at t starts a run, the ones whose run is
// still in progress skipped and reported so; the restore tests due; and
// each transfer's way settled. The run Phase's layout follows (runPhase).
func (f *Front) Phase(t int64) {
	f.lo.Boxlife.EndRegionOutage(t)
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
func (f *Front) hasWork() bool {
	return len(f.records.policies) > 0 || len(f.records.transfers) > 0 || len(f.records.media) > 0 || len(f.records.restores) > 0 ||
		f.book.layoutPending() || f.lo.Boxlife.AnyReinstall()
}

// settleWays settles each transfer's way: a standing transfer's shipping, a
// restore's pause or resume, a run's failure, which may start the run's next
// leg anywhere in the order: the scan starts again, each check reading the
// same state.
func (f *Front) settleWays() {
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

// Ransomware is the attacker with credentials (MS v0.5 §17), a routine of
// durability: every copy lost but those under an object lock and the
// removable disks carried off, every data lost, every server and database
// box encrypted and down, a restore or a test on it failed, reason
// Ransomware. It tells whether it had an effect.
//
// @spec-link [[rule_ransomware_event]]
func (f *Front) Ransomware() bool {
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
	for i := range lo.Fleet.Count() {
		if !f.recovery.hasImage(i) {
			continue
		}
		wasEncrypted := lo.Boxlife.Encrypt(i)
		if f.restores.at(i) >= 0 || lo.Boxlife.Reinstalling(i) {
			effect = true
		}
		f.recovery.failInto(i, reasonRansomware)
		if wasEncrypted {
			continue
		}
		effect = true
		if lo.Fleet.State(i) != registry.BoxDown {
			lo.Boxlife.Change(i, registry.BoxChange{To: registry.BoxDown}, *lo.Tick, false)
		}
		lo.Outbox.Notify(*lo.Tick, NoticeBoxEncrypted, notice.Critical, fmt.Sprintf("Box %s is encrypted: pay or restore. Ransom note: your files are gone.", lo.Fleet.ID(i)),
			notice.Field{Name: "box", Value: lo.Fleet.ID(i)})
	}
	for k := range lo.Disk.DataCount() {
		f.losses.lose(k, 1, true, causeRansomware)
		effect = true
	}
	f.holders.ask()
	return effect
}

// spared tells whether copy c survives ransomware: under an object lock
// still in force, or on a removable disk carried away from its box.
func (f *Front) spared(c copyState) bool {
	if c.LockEnd() > *f.lo.Tick {
		return true
	}
	if _, _, removable := registry.SplitRef(c.Target(), registry.WhereRemovable); removable {
		d := f.choices.copyDisk(c)
		return d >= 0 && !f.media.at(d).home()
	}
	return false
}

// cloudBox tells whether box i is rented in the cloud: it stands on no site.
func (f *Front) cloudBox(i int) bool { return f.lo.Hardware.Power().Place(i) == outside }

// RegionOutage starts a cloud region's outage until end (MS v0.5 §17), a
// routine of durability, the outage's state boxlife's: every cloud box stops
// serving and cannot be reached until it ends, its state unchanged, a
// restore it reaches failed; with dataLost their data and copies are gone.
// It tells whether it had an effect.
//
// @spec-link [[rule_region_outage_event]]
func (f *Front) RegionOutage(end int64, dataLost bool) bool {
	lo := f.lo
	effect := false
	if lo.Boxlife.StartRegionOutage(end) {
		effect = true
		lo.Outbox.Notify(*lo.Tick, NoticeRegionOutage, notice.Warning, fmt.Sprintf("The cloud region is out until about %s.", registry.InstantText(lo.Clock.Instant(end))),
			notice.Field{Name: "until", Value: registry.InstantText(lo.Clock.Instant(end))})
	}
	for i := range lo.Fleet.Count() {
		if f.cloudBox(i) {
			f.recovery.failInto(i, reasonRegionOutage)
		}
	}
	if !dataLost {
		return effect
	}
	for k := range lo.Disk.DataCount() {
		if f.cloudBox(lo.Disk.DataBox(k)) {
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
	site     SiteAsks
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
func (a *frontAsks) ConsoleAnswers(i int) bool                    { return a.site.ConsoleAnswers(i) }
func (a *frontAsks) reinstallView(i int) RestoreView              { return a.recovery.reinstallView(i) }
func (a *frontAsks) ActionFailed(kind string, i int, reason string) {
	a.site.ActionFailed(kind, i, reason)
}
func (a *frontAsks) beginReinstall(i int, t int64)              { a.recovery.beginReinstall(i, t) }
func (a *frontAsks) enterRestoring(i int)                       { a.recovery.enterRestoring(i) }
func (a *frontAsks) leaveRestoring(i int, to registry.BoxState) { a.recovery.leaveRestoring(i, to) }
func (a *frontAsks) bootAfterRecovery(i int)                    { a.recovery.bootAfterRecovery(i) }
func (a *frontAsks) cover(c lossCover)                          { a.losses.cover(c) }
func (a *frontAsks) uncover(c lossCover)                        { a.losses.uncover(c) }
func (a *frontAsks) coverLosses(c lossCover, rpo, rto int64)    { a.losses.coverLosses(c, rpo, rto) }
func (a *frontAsks) revealBroken(what string)                   { a.losses.revealBroken(what) }
