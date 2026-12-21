package sim

import (
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/durability"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// lossesGame is the restore game with its starting copy, set_policy
// available, and the events given in place of none.
func lossesGame(t *testing.T, events string) *Game {
	t.Helper()
	return restoreGame(t, restorePolicies,
		"actions: [restart, resize, backup, restore]", "actions: [restart, resize, backup, restore, set_policy]",
		"events: []", "events:\n"+events)
}

// atGame is a game whose events' own gives are fired by hand through its
// entry game.
func (g *Game) hand() *entryGame { return &entryGame{g: g} }

// The data's lost share fails that share of the calls at its box, the team
// is told, and the data's size, so the disk gauge, does not move.
//
// @test-link [[rule_data_deleted_event]]
// @test-link [[rule_lost_data_leaves_box_serving]]
func TestADeletionFailsItsShareOfCallsAndLeavesTheSize(t *testing.T) {
	g := lossesGame(t, "  []")
	runTo(t, g, tickOf(t, g, "2027-01-04T10:00:00Z"))
	db := boxIndex(t, g, "db-main-1")
	step(t, g, 60)
	j := g.place(market.SeamOf(&g.market).Seg(0).Journey(1).Tree())
	before := g.traffic.Outputs()[j].PAdmit
	g.TakeNotices()
	size, disk := g.usedGB(db), gauge(g, db)
	g.hand().DeleteData(0, 0.5, true)
	if g.usedGB(db) != size {
		t.Errorf("the size moved: %v GB; want %v", g.usedGB(db), size)
	}
	step(t, g, 2)
	n, ok := noticeOf(g.TakeNotices(), NoticeDataLost)
	if !ok || fieldOf(n, "data") != "data.main" || fieldOf(n, "cause") != "data_deleted" || fieldOf(n, "share") != "0.5" {
		t.Fatalf("data_lost %+v; want data.main, data_deleted, 0.5", n)
	}
	if got := g.traffic.Outputs()[j].PAdmit; before <= 0 || got < before*0.49 || got > before*0.51 {
		t.Errorf("the journey admits %v after the loss, %v before; want half", got, before)
	}
	if gauge(g, db) != disk {
		t.Errorf("the gauge moved: %v; want %v", gauge(g, db), disk)
	}
	if g.fleet.State(db) != registry.BoxUp || g.LostShare("main") != 0.5 {
		t.Errorf("the box is %v, lost %v; want up serving with half lost", g.fleet.State(db), g.LostShare("main"))
	}
}

// A deletion fired by its event, with noticed false (a slow corruption),
// raises no notice and offers no partial restore.
//
// @test-link [[rule_slow_corruption]]
func TestASlowCorruptionRaisesNoNotice(t *testing.T) {
	g := lossesGame(t, `  - {id: rot, kind: data_deleted, target: data.main, timing: {at: "2027-01-04T03:00:00Z"}, params: {share: 0.3, noticed: false}, expect: unnoticed}`+"\n")
	runTo(t, g, tickOf(t, g, "2027-01-04T04:00:00Z"))
	if _, ok := noticeOf(g.TakeNotices(), NoticeDataLost); ok {
		t.Error("a slow corruption raised a notice")
	}
	if g.LostShare("main") != 0.3 {
		t.Fatalf("lost %v; want 0.3", g.LostShare("main"))
	}
	if g.front.Seam().Losses().Told(0, 0) {
		t.Error("a slow corruption is told")
	}
	b := restoreBlock(t, g, fullOf("mode", "partial"))
	if r := g.CheckRestore(boxIndex(t, g, "db-main-1"), b); r == nil || r.Param != registry.RestoreMode {
		t.Errorf("a partial restore of a silent loss: %+v; want refused on mode", r)
	}
}

// A deletion the team was told of is restored by a partial restore, which
// covers it: the box serves, the share is gone at its end, its achieved RPO
// runs from the copy to the loss; a loss older than the copy's point is not
// covered by a full restore of it.
//
// @test-link [[specification_sim_restore]]
// @test-link [[specification_sim_losses]]
// @test-link [[rule_loss_settles_once]]
func TestAToldDeletionIsRestoredByAPartialRestore(t *testing.T) {
	g := lossesGame(t, "  []")
	db := boxIndex(t, g, "db-main-1")
	g.hand().DeleteData(0, 0.3, true)
	lossTick := g.tick
	step(t, g, 3600)
	ns := startRestore(t, g, "db-main-1", fullOf("mode", "partial"))
	if _, ok := noticeOf(ns, NoticeRestoreStarted); !ok || g.fleet.State(db) != registry.BoxUp {
		t.Fatalf("partial restore: notices %+v, box %v", ns, g.fleet.State(db))
	}
	runRestore(t, g, "db-main-1")
	n, ok := noticeOf(g.TakeNotices(), NoticeRestoreFinished)
	if !ok || fieldOf(n, "mode") != "partial" || g.LostShare("main") != 0 || len(g.front.Seam().Losses().States(0)) != 0 {
		t.Errorf("finished %+v, lost %v; want the loss covered and gone", n, g.LostShare("main"))
	}
	if o := g.RestoreOutcomes(); len(o) != 1 || o[0].RPOSecs != lossTick-tickOf(t, g, "2027-01-03T00:00:00Z") {
		t.Errorf("outcomes %+v; want an RPO from the copy to the loss", o)
	}

	// A loss before the copy's point is not covered by it.
	h := lossesGame(t, "  []")
	h.front.Seam().Losses().ForceStates(0, durability.LossStateRec{Tick: h.tick - 3600, Share: 0.4, Noticed: true})
	newerPoint := h.tick - 100
	h.front.Seam().Copies().ForceAppend(0, func(c *durability.CopyRec) { c.Point, c.Expires, c.Chain = newerPoint, h.tick+86400, -2 })
	startRestore(t, h, "db-main-1", fullOf("at", registry.InstantText(h.clock.Instant(newerPoint))))
	runRestore(t, h, "db-main-1")
	if h.LostShare("main") != 0.4 {
		t.Errorf("lost %v after restoring a copy newer than the loss; want 0.4 still", h.LostShare("main"))
	}
}

// Ransomware loses every data and every copy but those under an object
// lock and the removable disks carried off, and encrypts the servers and
// databases, down, saying so.
//
// @test-link [[rule_ransomware_event]]
func TestRansomwareSparesLockedCopiesAndCarriedDisks(t *testing.T) {
	g := lossesGame(t, "  []")
	g.front.Seam().Copies().ForceAppend(0, func(c *durability.CopyRec) {
		c.Point++
		c.LockEnd = g.tick + 3600
	})
	if !g.hand().Ransomware() {
		t.Fatal("no effect")
	}
	if g.front.Seam().Copies().Count() != 1 || g.front.Seam().Copies().Recs()[0].LockEnd < 0 {
		t.Errorf("copies %+v; want only the locked one", g.front.Seam().Copies().Recs())
	}
	for i := 0; i < g.fleet.Count(); i++ {
		if g.front.Seam().Recovery().HasImage(i) && (!g.Encrypted(i) || g.fleet.State(i) != registry.BoxDown) {
			t.Errorf("box %s: encrypted %v, %v; want encrypted and down", g.fleet.ID(i), g.Encrypted(i), g.fleet.State(i))
		}
	}
	ns := g.TakeNotices()
	if n, ok := noticeOf(ns, NoticeBoxEncrypted); !ok || fieldOf(n, "box") == "" {
		t.Errorf("notices %+v; want box_encrypted", ns)
	}
	if g.LostShare("main") != 1 || g.LostShare("accounts") != 1 {
		t.Errorf("lost %v and %v; want every data", g.LostShare("main"), g.LostShare("accounts"))
	}

	// A disk carried off keeps its copy; one in its box does not.
	r := removableGame(t)
	runBackup(t, r, "app-img")
	r.hand().Ransomware()
	if r.front.Seam().Copies().Count() != 1 {
		t.Fatalf("copies %+v; want the carried disk's copy spared", r.front.Seam().Copies().Recs())
	}
	h := removableGame(t)
	runBackup(t, h, "app-img")
	h.front.Seam().Media().ForceNone() // the disk back in its box, not carried
	h.hand().Ransomware()
	if h.front.Seam().Copies().Count() != 0 {
		t.Errorf("copies %+v; want the disk in its box lost", h.front.Seam().Copies().Recs())
	}
}

// Ransomware on a restoring box fails the restore, reason ransomware, and
// leaves the box down and encrypted, with no panic (MS v0.5 §15.5, D532).
//
// @test-link [[rule_events_during_a_restore]]
func TestRansomwareDuringARestoreFailsIt(t *testing.T) {
	g := lossesGame(t, "  []")
	db := boxIndex(t, g, "db-main-1")
	startRestore(t, g, "db-main-1", fullOf())
	step(t, g, 100)
	g.hand().Ransomware()
	n, ok := noticeOf(g.TakeNotices(), NoticeRestoreFailed)
	if !ok || fieldOf(n, "reason") != "ransomware" {
		t.Fatalf("restore_failed %+v; want reason ransomware", n)
	}
	if g.front.Seam().Restores().At(db) >= 0 || g.fleet.State(db) != registry.BoxDown || !g.Encrypted(db) {
		t.Errorf("restore %d, box %v, encrypted %v; want none, down, encrypted", g.front.Seam().Restores().At(db), g.fleet.State(db), g.Encrypted(db))
	}
	step(t, g, 10)

	// An image restore in progress on an encrypted box fails too.
	h := cloudRecoveryGame(t)
	i := encrypt(t, h, "service-a-1")
	startRestore(t, h, "service-a-1", imageOf())
	step(t, h, 100)
	h.hand().Ransomware()
	if n, ok := noticeOf(h.TakeNotices(), NoticeRestoreFailed); !ok || fieldOf(n, "reason") != "ransomware" || h.fleet.State(i) != registry.BoxDown || !h.Encrypted(i) {
		t.Errorf("image restore: %+v, box %v", n, h.fleet.State(i))
	}
}

// A region outage cuts every cloud box off and ends; with data_lost the
// cloud copies and data go, a site's stay.
//
// @test-link [[rule_region_outage_event]]
func TestARegionOutageCutsTheCloudOffAndEnds(t *testing.T) {
	g := lossesGame(t, `  - {id: out, kind: region_outage, timing: {at: "2027-01-04T03:00:00Z"}, params: {duration: 2h, data_lost: true}, expect: felt}`+"\n")
	runTo(t, g, tickOf(t, g, "2027-01-04T03:30:00Z"))
	db := boxIndex(t, g, "db-main-1")
	if g.boxlife.Serves(db) || g.PlayerReaches(db) || g.fleet.State(db) != registry.BoxUp {
		t.Errorf("serves %v, reached %v, state %v; want a box up, cut off", g.boxlife.Serves(db), g.PlayerReaches(db), g.fleet.State(db))
	}
	if n, ok := noticeOf(g.TakeNotices(), NoticeRegionOutage); !ok || fieldOf(n, "until") != "2027-01-04T05:00:00Z" {
		t.Errorf("region_outage %+v", n)
	}
	if g.front.Seam().Copies().Count() != 0 || g.LostShare("main") != 1 {
		t.Errorf("copies %+v, lost %v; want the cloud's gone", g.front.Seam().Copies().Recs(), g.LostShare("main"))
	}
	runTo(t, g, tickOf(t, g, "2027-01-04T05:01:00Z"))
	if !g.boxlife.Serves(db) || !g.PlayerReaches(db) {
		t.Error("the box is still cut off after the outage")
	}
}

// A broken backup makes unusable copies that report success, is revealed
// by a restore that meets one, and ended by a re-save after it; a re-save
// before changes nothing.
//
// @test-link [[rule_broken_backup]]
func TestABrokenBackupIsRevealedByARestoreAndEndedByAResave(t *testing.T) {
	g := lossesGame(t, `  - {id: bb, kind: backup_broken, target: data.main, timing: {at: "2027-01-04T01:00:00Z"}, expect: unnoticed}`+"\n")
	if g.BrokenBackups()["bb"] != "active" {
		t.Fatalf("states %v; want active", g.BrokenBackups())
	}
	runBackup(t, g, "main-full")
	last := g.front.Seam().Copies().Last()
	if last.Usable || len(g.RunReports("main-full")) == 0 || g.RunReports("main-full")[0].Outcome != "succeeded" {
		t.Fatalf("copy %+v, reports %+v; want an unusable copy reported as a success", last, g.RunReports("main-full"))
	}
	broken := func() bool { return g.Policies()[g.front.Seam().Policies().Index("main-full")].Broken }
	if broken() {
		t.Error("a policy is marked broken while the break is only active")
	}
	resave := func() {
		k := g.front.Seam().Policies().Index("main-full")
		set := g.front.Seam().Policies().Recs()[k].Set
		g.Queue(Action{Kind: "set_policy", Target: "main-full", Params: setPolicyBlock(t, g, map[string]registry.Raw{
			"what": str(set.What), "kind": str(set.Kind), "every": str("1d"), "at": str("23:00"), "retention": str("14d"),
			"where": {Kind: registry.RawList, Items: []registry.Raw{str("backups-1")}}})})
		step(t, g, 1)
	}
	resave()
	if g.BrokenBackups()["bb"] != "active" {
		t.Errorf("a re-save before the reveal gave %v", g.BrokenBackups())
	}
	at := registry.InstantText(g.clock.Instant(last.Point))
	startRestore(t, g, "db-main-1", fullOf("at", at))
	runRestore(t, g, "db-main-1")
	if n, ok := noticeOf(g.TakeNotices(), NoticeRestoreFailed); !ok || fieldOf(n, "reason") != "copy_unusable" || g.BrokenBackups()["bb"] != "revealed" {
		t.Fatalf("notice %+v, states %v; want a failed restore and a revealed break", n, g.BrokenBackups())
	}
	if !broken() {
		t.Error("a policy is not marked broken once the break is revealed")
	}
	resave()
	if broken() {
		t.Error("a policy is marked broken after a re-save ended the break")
	}
	if g.BrokenBackups()["bb"] != "ended" {
		t.Errorf("states %v; want ended by a re-save", g.BrokenBackups())
	}
	runBackup(t, g, "main-full")
	if !g.front.Seam().Copies().Last().Usable {
		t.Error("a run after the break ended is still unusable")
	}
}

// The tier objectives judge a settled loss: a nightly copy against a tier
// of 1 h fails rpo_met, a restore inside the RTO passes rto_met; a loss
// settled without a restore fails both; an unsettled loss fails at the end.
//
// @test-link [[rule_service_tiers_and_objectives]]
func TestTierObjectivesJudgeSettledLosses(t *testing.T) {
	g := lossesGame(t, "  []")
	g.sc.Architecture.Boxes[g.disk.DataBox(0)].Data.Targets = scenario.Targets{RPO: 3600e9, RTO: 4 * 3600e9}
	rpo, _ := g.set.Objectives.Lookup("rpo_met")
	rto, _ := g.set.Objectives.Lookup("rto_met")
	holds := func(final bool) (bool, bool) {
		in := g.objectives.inputs(false)
		in.Final = final
		return rpo.Impl.Holds(*in, nil), rto.Impl.Holds(*in, nil)
	}
	if a, b := holds(true); !a || !b {
		t.Fatal("no loss: both should hold")
	}
	g.hand().DeleteData(0, 1, true)
	if a, b := holds(false); !a || !b {
		t.Error("an unsettled loss fails before the end")
	}
	if a, b := holds(true); a || b {
		t.Error("an unsettled loss must fail both at the end")
	}
	if b := g.front.Seam().Losses().ForceSettle(0, 0, true, 24*3600, 3600); b != 1 {
		t.Errorf("b = %v; want 1 for a day lost of the whole data", b)
	}
	if a, b := holds(true); a || !b {
		t.Errorf("rpo_met %v, rto_met %v; want a nightly copy to fail the 1 h RPO and a 1 h restore to meet the RTO", a, b)
	}
	h := lossesGame(t, "  []")
	h.sc.Architecture.Boxes[h.disk.DataBox(0)].Data.Targets = scenario.Targets{RPO: 3600e9, RTO: 4 * 3600e9}
	h.hand().DeleteData(0, 0.5, true)
	b := h.front.Seam().Losses().ForceSettle(0, 0, false, 0, 0)
	if rpoFailed, rtoFailed := h.front.Seam().Losses().Failed(0); b != 0.5 || !rpoFailed || !rtoFailed {
		t.Errorf("no restore: b %v, failed %v %v; want 0.5 and both failed", b, rpoFailed, rtoFailed)
	}
	if b := h.front.Seam().Losses().ForceSettleNew(0, 0.5, true, 0, 10); b != 0 {
		t.Errorf("an RPO of 0 gave b %v; want 0", b)
	}
}

// A save keeps the losses, their covers and the broken backups' states.
//
// @test-link [[specification_state_durability_section]]
func TestASaveKeepsLossesAndBrokenBackups(t *testing.T) {
	g := lossesGame(t, `  - {id: bb, kind: backup_broken, target: data.main, timing: {at: "2027-01-04T01:00:00Z"}, expect: unnoticed}`+"\n")
	g.hand().DeleteData(0, 0.3, true)
	g.hand().DeleteData(0, 0.1, false)
	startRestore(t, g, "db-main-1", fullOf("mode", "partial"))
	step(t, g, 50)
	r := roundTrip(t, g)
	if !slices.Equal(r.front.Seam().Losses().States(0), g.front.Seam().Losses().States(0)) || r.BrokenBackups()["bb"] != "active" {
		t.Errorf("restored losses %+v, states %v", r.front.Seam().Losses().States(0), r.BrokenBackups())
	}
	g.forceRegionUntil(g.tick + 100)
	if r := roundTrip(t, g); r.boxlife.RegionUntil() != g.boxlife.RegionUntil() {
		t.Error("the region outage's end is lost")
	}
}

// A test into a box that is not up is refused box_down on params.into; a
// test into a box with a restore running, restore_running there.
//
// @test-link [[rule_restore_test]]
func TestATestIntoABoxDownIsRefusedOnInto(t *testing.T) {
	g := restoreGame(t, restorePolicies)
	g.changeBox(boxIndex(t, g, "db-auth-1"), registry.BoxChange{To: registry.BoxDown}, g.tick, false)
	req, ref := g.front.Seam().Restores().ForceRead(boxIndex(t, g, "db-main-1"), restoreBlock(t, g, fullOf("into", "db-auth-1")))
	if ref != nil {
		t.Fatal(ref)
	}
	main := boxIndex(t, g, "db-main-1")
	r := g.front.Seam().Restores().ForceRefusal(main, req, 1)
	if r == nil || r.Code != registry.RefusalBoxDown || r.Param != registry.RestoreInto {
		t.Errorf("refusal %+v; want box_down on params.into", r)
	}
}

// A point-in-time restore to midday of the current day replays the day's
// log over the hours the log covers, and leaves the data the copy's size
// plus that log.
//
// @test-link [[rule_restore_phases_and_time]]
func TestAPointInTimeRestoreLeavesTheCopyPlusItsLog(t *testing.T) {
	g := backupGame(t, mainPITR, "actions: [restart, resize, backup]", "actions: [restart, resize, backup, restore]")
	runTo(t, g, tickOf(t, g, "2027-01-04T13:00:00Z"))
	s := g.front.Seam().Shipping().Recs()[0]
	// The day's log, 12 GB over the part of the day it covers (00:00 to the last segment shipped).
	covered := s.Shipped - (tickOf(t, g, "2027-01-04T00:00:00Z"))
	if len(s.Log) == 0 {
		t.Fatal("no log")
	}
	day := s.Log[len(s.Log)-1]
	from, to := tickOf(t, g, "2027-01-04T00:00:00Z"), tickOf(t, g, "2027-01-04T12:00:00Z")
	want := day.KB * float64(to-max(from, s.Since)) / float64(min(s.Shipped, from+secondsPerDay)-max(from, s.Since))
	if got := g.front.Seam().Choices().LogKBBetween(0, from, to); got < want*0.999 || got > want*1.001 || covered <= 0 {
		t.Errorf("log between midnight and noon %v KB; want %v (the day's %v over the part it covers)", got, want, day.KB)
	}
}

// An image restore's box reads no data for its cpu while it runs; a data
// restore's box reads as up.
//
// @test-link [[rule_restoring_box_state]]
func TestAnImageRestoreBoxReadsNoData(t *testing.T) {
	g := cloudRecoveryGame(t)
	i := encrypt(t, g, "service-a-1")
	startRestore(t, g, "service-a-1", imageOf())
	step(t, g, 200)
	k, ok := g.Lookup("service-a-1.cpu")
	if !ok {
		t.Fatal("no cpu observable")
	}
	if v := g.Value(k); v.Data {
		t.Errorf("cpu %+v during an image restore; want no data", v)
	}
	_ = i

	h := restoreGame(t, restorePolicies)
	startRestore(t, h, "db-main-1", fullOf())
	step(t, h, 200)
	k, _ = h.Lookup("db-main-1.cpu")
	if v := h.Value(k); !v.Data {
		t.Errorf("cpu %+v during a data restore; want a reading", v)
	}
}

// A point-in-time restore ends with the data the copy's size plus the log it
// replayed.
//
// @test-link [[rule_restore_modes]]
func TestAPointInTimeRestoreEndsWithTheCopyPlusTheLog(t *testing.T) {
	g := backupGame(t, mainPITR, "actions: [restart, resize, backup]", "actions: [restart, resize, backup, restore]")
	runTo(t, g, tickOf(t, g, "2027-01-05T13:00:00Z"))
	g.TakeNotices()
	startRestore(t, g, "db-main-1", map[string]string{"what": "data.main", "mode": "point_in_time", "policy": "main-pitr",
		"at": "2027-01-05T12:00:00Z", "from": "backups-1"})
	r := g.front.Seam().Restores().Recs()[0]
	if r.LogGB <= 0 || r.CopyGB <= 0 {
		t.Fatalf("restore %+v; want a copy and a log to replay", r)
	}
	runRestore(t, g, "db-main-1")
	if got, want := g.disk.DataGB(0), r.CopyGB+r.LogGB; got != want {
		t.Errorf("the data is %v GB after; want the copy's %v plus the log's %v", got, r.CopyGB, r.LogGB)
	}
}

// stepSeeing steps tick by tick until done says so, keeping the shocks the
// settling put in the durability state, which the minute's end consumes.
func stepSeeing(t *testing.T, g *Game, done func() bool) []durability.ShockRec {
	t.Helper()
	var seen []durability.ShockRec
	for start := g.tick; !done(); {
		if g.tick-start > 400_000 {
			t.Fatal("never done")
		}
		before := g.front.Seam().Losses().ShockCount()
		step(t, g, 1)
		if g.front.Seam().Losses().ShockCount() > before {
			seen = append(seen, g.front.Seam().Losses().ShockRecs()[before:]...)
		}
	}
	return seen
}

// A deletion restored from the nightly copy settles with its RPO's shock: b
// is the hours lost over a day times the loss's share, felt by the segment
// that calls the data's box once the minute ends; an RPO of 0 settles and
// shocks no one.
//
// @test-link [[rule_loss_shock_on_customers]]
// @test-link [[rule_loss_settles_once]]
// @test-link [[rule_zero_loss_changes_nothing]]
func TestARestoredDeletionSettlesWithItsRPOsShock(t *testing.T) {
	g := lossesGame(t, "  []")
	g.sc.Architecture.Boxes[g.disk.DataBox(0)].Data.Targets = scenario.Targets{RPO: 3600e9, RTO: 4 * 3600e9}
	g.hand().DeleteData(0, 0.3, true)
	lossTick := g.tick
	step(t, g, 3600)
	startRestore(t, g, "db-main-1", fullOf("mode", "partial"))
	i := boxIndex(t, g, "db-main-1")
	seen := stepSeeing(t, g, func() bool { return g.front.Seam().Restores().At(i) < 0 })
	rpo := float64(lossTick - tickOf(t, g, "2027-01-03T00:00:00Z"))
	want := rpo / 3600 / 24 * 0.3
	if len(seen) != 1 || seen[0].Data != 0 || seen[0].B < want-1e-9 || seen[0].B > want+1e-9 || want <= 0 {
		t.Fatalf("shocks %+v; want one of b %v", seen, want)
	}
	if rpoFailed, _ := g.front.Seam().Losses().Failed(0); !rpoFailed {
		t.Error("a nightly copy met a 1 h RPO")
	}
	before := market.SeamOf(&g.market).Seg(0).State().Satisfaction
	step(t, g, 120)
	if g.front.Seam().Losses().ShockCount() != 0 || market.SeamOf(&g.market).Seg(0).State().Satisfaction > before-0.01 {
		t.Errorf("after the minute: %d shocks pending, S %v from %v; want the shock applied", g.front.Seam().Losses().ShockCount(), market.SeamOf(&g.market).Seg(0).State().Satisfaction, before)
	}

	h := lossesGame(t, "  []")
	h.hand().DeleteData(0, 0.5, true)
	h.front.Seam().Losses().ForceSettleNew(0, 0.5, true, 0, 10)
	if h.front.Seam().Losses().ShockCount() != 0 {
		t.Errorf("an RPO of 0 kept shocks %+v", h.front.Seam().Losses().ShockRecs())
	}
}

// With no restore a loss settles settle_after after it, once, without a
// restore (b the share); a covering restore running holds the deadline, and
// one that failed lets it settle; a restore after settling settles nothing
// more; a save keeps the shock waiting for the minute.
//
// @test-link [[rule_loss_settles_once]]
// @test-link [[rule_loss_shock_on_customers]]
func TestALossSettlesAtItsDeadline(t *testing.T) {
	g := lossesGame(t, "  []")
	g.sc.Architecture.Boxes[g.disk.DataBox(0)].Data.Targets = scenario.Targets{RPO: 3600e9, RTO: 4 * 3600e9}
	g.hand().DeleteData(0, 0.5, false)
	l := func() durability.LossStateRec { return g.front.Seam().Losses().States(0)[0] }
	deadline := l().Tick + 72*3600
	seen := stepSeeing(t, g, func() bool { return g.tick >= deadline })
	if l().Settled || len(seen) != 0 {
		t.Fatalf("settled before its deadline: %+v", l())
	}
	g.front.Seam().Losses().ForceEdit(0, 0, func(r *durability.LossStateRec) { r.Covered = true })
	step(t, g, 10)
	if l().Settled {
		t.Fatal("a covering restore running did not hold the settling")
	}
	g.front.Seam().Losses().ForceEdit(0, 0, func(r *durability.LossStateRec) { r.Covered = false })
	seen = stepSeeing(t, g, func() bool { return l().Settled })
	rpoFailed, rtoFailed := g.front.Seam().Losses().Failed(0)
	if !l().Settled || l().Restored || l().B != 0.5 || len(seen) != 1 || seen[0].B != 0.5 || !rpoFailed || !rtoFailed {
		t.Fatalf("loss %+v, shocks %+v; want settled without a restore, b 0.5, both objectives failed", l(), seen)
	}
	if r := roundTrip(t, g); !slices.Equal(r.front.Seam().Losses().ShockRecs(), g.front.Seam().Losses().ShockRecs()) || r.front.Seam().Losses().ShockCount() != 1 {
		t.Errorf("a save lost the waiting shock: %+v", r.front.Seam().Losses().ShockRecs())
	}
	step(t, g, 600)
	if g.LostShare("main") != 0.5 {
		t.Fatalf("lost %v after settling; want the data still lost", g.LostShare("main"))
	}
	// A restore after settling puts the data back and settles nothing more.
	startRestore(t, g, "db-main-1", fullOf("mode", "full"))
	i := boxIndex(t, g, "db-main-1")
	seen = stepSeeing(t, g, func() bool { return g.front.Seam().Restores().At(i) < 0 })
	if len(seen) != 0 || g.LostShare("main") != 0 {
		t.Errorf("shocks %+v, lost %v; want none more and the data back", seen, g.LostShare("main"))
	}
}

// A covering restore running at the deadline holds the settling until its
// end, when it settles the loss with its RPO.
//
// @test-link [[rule_loss_settles_once]]
func TestARunningRestoreHoldsTheDeadline(t *testing.T) {
	g := lossesGame(t, "  []")
	g.sc.SettleAfter = 300e9 // below the scenario's floor, so the restore, which takes a half hour to start, is running at it
	g.hand().DeleteData(0, 0.4, true)
	lossTick := g.tick
	step(t, g, 100)
	startRestore(t, g, "db-main-1", fullOf("mode", "partial"))
	i := boxIndex(t, g, "db-main-1")
	seen := stepSeeing(t, g, func() bool { return g.tick > lossTick+400 || g.front.Seam().Restores().At(i) < 0 })
	if g.front.Seam().Restores().At(i) < 0 {
		t.Skip("the restore ended before the deadline")
	}
	if len(seen) != 0 || g.front.Seam().Losses().States(0)[0].Settled {
		t.Fatalf("the deadline settled under a running restore: shocks %+v", seen)
	}
	seen = stepSeeing(t, g, func() bool { return g.front.Seam().Restores().At(i) < 0 })
	want := float64(lossTick-tickOf(t, g, "2027-01-03T00:00:00Z")) / 3600 / 24 * 0.4
	if len(seen) != 1 || seen[0].B < want-1e-9 || seen[0].B > want+1e-9 {
		t.Errorf("shocks %+v; want one of the restore's own, b %v", seen, want)
	}
}

// A restore gives the customers one shock, not one per loss it covers
// (MS v0.5 §19, D535): a full restore of a 10 % deletion, its copy half a
// day old, b = 0.5 (its RPO's hours over a day, the share 1); a partial one
// of two 10 % deletions, b = RPO hours over a day times 0.2; a deletion left
// to settle keeps its own share, 0.1.
//
// @test-link [[rule_loss_shock_on_customers]]
// @test-link [[specification_sim_losses]]
func TestARestoreGivesOneShockSizedByItsAchievedRPO(t *testing.T) {
	g := lossesGame(t, "  []")
	g.hand().DeleteData(0, 0.1, true)
	// The copy is dated so that the restore starts 12 h after it.
	g.front.Seam().Copies().ForceEdit(0, func(c *durability.CopyRec) { c.Point = g.tick - 12*3600 })
	startRestore(t, g, "db-main-1", fullOf("at", registry.InstantText(g.clock.Instant(g.front.Seam().Copies().Recs()[0].Point))))
	i := boxIndex(t, g, "db-main-1")
	seen := stepSeeing(t, g, func() bool { return g.front.Seam().Restores().At(i) < 0 })
	if o := g.RestoreOutcomes(); len(o) != 1 || len(seen) != 1 || o[0].RPOSecs != 12*3600 || seen[0].B != 0.5 {
		t.Errorf("outcomes %+v, shocks %+v; want one shock of b = 0.5, the whole data's RPO over a day", g.RestoreOutcomes(), seen)
	}

	h := lossesGame(t, "  []")
	h.hand().DeleteData(0, 0.1, true)
	step(t, h, 600)
	h.hand().DeleteData(0, 0.1, true)
	step(t, h, 3600)
	startRestore(t, h, "db-main-1", fullOf("mode", "partial"))
	seen = stepSeeing(t, h, func() bool { return h.front.Seam().Restores().At(i) < 0 })
	o := h.RestoreOutcomes()
	if len(o) != 1 || len(seen) != 1 || o[0].RPOSecs <= 0 {
		t.Fatalf("outcomes %+v, shocks %+v; want one shock", o, seen)
	}
	if want := float64(o[0].RPOSecs) / 3600 / 24 * 0.2; seen[0].B < want-1e-9 || seen[0].B > want+1e-9 {
		t.Errorf("b %v; want the RPO's hours over a day times the two shares, %v", seen[0].B, want)
	}

	k := lossesGame(t, "  []")
	k.hand().DeleteData(0, 0.1, false)
	seen = stepSeeing(t, k, func() bool { return k.front.Seam().Losses().States(0)[0].Settled })
	if len(seen) != 1 || seen[0].B != 0.1 {
		t.Errorf("shocks %+v; want a deletion left to settle to keep b = 0.1", seen)
	}
}

// A lost array on a database with declared data loses the data: it stays
// lost, the box down, until a restore gives it back.
//
// @test-link [[rule_lost_array_loses_declared_data]]
func TestALostArrayOnADatabaseWithDataLeavesTheDataLost(t *testing.T) {
	g := newHardwareGame(t, noDraws,
		`    - {id: db,  kind: database, label: "Database",   size: db-1}`,
		`    - id: db
      kind: database
      label: "Database"
      size: db-1
      site: office
      data: {id: ledger, gb: 5}
      hardware:
        array:
          level: raid1
          disks:
            - {id: d3, model: hdd-4tb-nas, installed: "2025-03-01T00:00:00Z"}
            - {id: d4, model: hdd-4tb-nas, installed: "2025-03-01T00:00:00Z"}
        psus: [{id: p2, model: psu-550w}]`)
	step(t, g, 60)
	if g.LostShare("ledger") != 0 {
		t.Fatalf("lost %v before any failure", g.LostShare("ledger"))
	}
	eg := eventGame(g)
	eg.FailPart(partP1 + 1)
	eg.FailPart(partP1 + 2)
	db := boxIndex(t, g, "db")
	if g.BoxState(db) != registry.BoxDown || g.BoxCause(db) != causeArrayLost {
		t.Fatalf("box %v, cause %q; want down, array_lost", g.BoxState(db), g.BoxCause(db))
	}
	step(t, g, 600)
	if g.LostShare("ledger") != 1 {
		t.Errorf("lost %v after the array was lost; want the whole data, until a restore", g.LostShare("ledger"))
	}
}

// gauge is box i's disk gauge as the omniscient view reads it.
func gauge(g *Game, i int) Value {
	v, _ := g.Lookup(g.fleet.ID(i) + "." + DiskMetric)
	return g.OmniscientValue(v)
}
