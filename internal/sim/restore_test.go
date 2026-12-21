package sim

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/durability"
	"github.com/kluthen/arch_gm/internal/sim/market"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
)

// restorePolicies is a full copy of the main data to cloud object storage,
// a day old at the restore's start, and a continuous policy beside it.
const restorePolicies = `  - {id: main-full, what: data.main, kind: full, every: 1d, at: "23:00", where: [backups-1], retention: 14d,
      copies: [{at: "2027-01-03T00:00:00Z", target: backups-1}]}
`

// restoreGame is the six-box game with the restore button, a day-old copy of
// the 50 GB main data on object storage, run to 2027-01-04 02:00.
func restoreGame(t *testing.T, policies string, edits ...string) *Game {
	t.Helper()
	g := backupGame(t, policies, append([]string{"actions: [restart, resize, backup]", "actions: [restart, resize, backup, restore]"}, edits...)...)
	runTo(t, g, tickOf(t, g, "2027-01-04T02:00:00Z"))
	g.TakeNotices()
	return g
}

// restoreBlock checks restore's parameters as the session would.
func restoreBlock(t *testing.T, g *Game, fields map[string]string) registry.Block {
	t.Helper()
	e, err := g.set.Actions.Lookup("restore")
	if err != nil {
		t.Fatal(err)
	}
	raw := registry.Raw{Kind: registry.RawBlock, Fields: map[string]registry.Raw{}}
	for k, v := range fields {
		raw.Fields[k] = registry.Raw{Kind: registry.RawString, Text: v}
	}
	b, errs := e.Params.Check(raw)
	if len(errs) > 0 {
		t.Fatalf("restore's parameters: %v", errs[0])
	}
	return b
}

// fullOf is the parameters of a full restore of main-full's copy.
func fullOf(extra ...string) map[string]string {
	m := map[string]string{"what": "data.main", "policy": "main-full", "at": "2027-01-03T00:00:00Z", "from": "backups-1"}
	for i := 0; i+1 < len(extra); i += 2 {
		m[extra[i]] = extra[i+1]
	}
	return m
}

// startRestore presses restore on the box and steps one tick, giving the
// notices of the tick.
func startRestore(t *testing.T, g *Game, box string, fields map[string]string) []Notice {
	t.Helper()
	b := restoreBlock(t, g, fields)
	if r := g.CheckRestore(boxIndex(t, g, box), b); r != nil {
		t.Fatalf("restore refused: %+v", r)
	}
	g.Queue(Action{Kind: "restore", Target: box, Params: b})
	step(t, g, 1)
	return g.TakeNotices()
}

// runRestore steps until no restore runs on the box, giving the ticks it took
// from the tick before the call.
func runRestore(t *testing.T, g *Game, box string) int64 {
	t.Helper()
	from := g.tick - 1
	for i := boxIndex(t, g, box); g.front.Seam().Restores().At(i) >= 0; step(t, g, 1) {
		if g.tick-from > 100_000 {
			t.Fatalf("the restore into %s never ends", box)
		}
	}
	return g.tick - 1 - from
}

func noticeOf(ns []Notice, kind NoticeKind) (Notice, bool) {
	i := slices.IndexFunc(ns, func(n Notice) bool { return n.Kind == kind })
	if i < 0 {
		return Notice{}, false
	}
	return ns[i], true
}

func fieldOf(n Notice, name string) string {
	for _, f := range n.Fields {
		if f.Name == name {
			return f.Value
		}
	}
	return ""
}

// A full restore of an untested copy takes its 45 min start, then the 50 GB
// copy over the cloud line's 125 MB/s divided by 1.5: 51,200 MB at 83.33
// MB/s, 615 s: 3,315 s in all; its achieved RPO is the copy's age, 26 h,
// and 50 GB. The box is restoring while it runs, billed as up, and up
// again after; a proved copy takes the nominal 30 min and 410 s.
//
// @test-link [[rule_restore_phases_and_time]]
// @test-link [[rule_restore_outcomes]]
// @test-link [[rule_restoring_box_state]]
// @test-link [[specification_sim_restore]]
func TestFullRestoreTakesItsHandComputedTime(t *testing.T) {
	g := restoreGame(t, restorePolicies)
	db := boxIndex(t, g, "db-main-1")
	ns := startRestore(t, g, "db-main-1", fullOf())
	if n, ok := noticeOf(ns, NoticeRestoreStarted); !ok || fieldOf(n, "mode") != "full" || fieldOf(n, "box") != "db-main-1" {
		t.Fatalf("notices %+v; want restore_started", ns)
	}
	if g.fleet.State(db) != registry.BoxRestoring || g.BoxStatus(db).State != registry.BoxRestoring {
		t.Fatalf("the box is %v; want restoring", g.fleet.State(db))
	}
	if took := runRestore(t, g, "db-main-1"); took != 3315 {
		t.Errorf("the restore took %d s; want 3,315", took)
	}
	n, ok := noticeOf(g.TakeNotices(), NoticeRestoreFinished)
	if !ok || fieldOf(n, "rpo_hours") != "26.00" || fieldOf(n, "rpo_gb") != "50" || fieldOf(n, "rto") != "3315" {
		t.Errorf("restore_finished %+v; want RPO 26 h and 50 GB, RTO 3,315 s", n)
	}
	if g.fleet.State(db) != registry.BoxUp {
		t.Errorf("the box is %v after; want up", g.fleet.State(db))
	}

	p := restoreGame(t, restorePolicies)
	p.front.Seam().Copies().ForceEdit(0, func(c *durability.CopyRec) { c.Prove() })
	startRestore(t, p, "db-main-1", fullOf())
	if took := runRestore(t, p, "db-main-1"); took != 1800+410 {
		t.Errorf("a proved copy's restore took %d s; want 2,210", took)
	}
	if o := p.RestoreOutcomes(); len(o) != 1 || !o[0].Succeeded || o[0].RPOGB < 50 || o[0].RPOGB > 50.01 || o[0].RTOSecs != 2210 {
		t.Errorf("outcomes %+v", o)
	}
}

// A restoring box fails every class but the restore's, and serves again
// after; restoring encodes as 4, a save taken in each phase resumes to the
// same state, and a box restoring with no restore is refused.
//
// @test-link [[rule_restoring_box_state]]
// @test-link [[specification_sim_restore]]
// @test-link [[specification_state_durability_section]]
func TestRestoringBoxServesOnlyTheRestoreAndSavesResume(t *testing.T) {
	if boxes.StateCode(registry.BoxRestoring) != 4 || boxes.StateCode(registry.BoxResizing) != 3 || boxes.StateCode(registry.BoxUp) != 0 {
		t.Fatalf("codes: up %d, resizing %d, restoring %d", boxes.StateCode(registry.BoxUp), boxes.StateCode(registry.BoxResizing), boxes.StateCode(registry.BoxRestoring))
	}
	g := restoreGame(t, restorePolicies)
	db := boxIndex(t, g, "db-main-1")
	startRestore(t, g, "db-main-1", fullOf())
	unreached := func() (n int) {
		for i := range market.SeamOf(&g.market).SegCount() {
			for jk := range market.SeamOf(&g.market).Seg(i).JourneyCount() {
				j := market.SeamOf(&g.market).Seg(i).Journey(jk)
				if g.place(j.Tree()) < 0 {
					continue
				}
				for k, box := range j.Boxes() {
					if box == db && g.traffic.Input().Journeys[g.place(j.Tree())].Path[k].Unreached {
						n++
					}
				}
			}
		}
		return n
	}
	if unreached() == 0 {
		t.Error("no call class at the restoring box is unreached")
	}
	for _, phase := range []int64{10, 2700 - 10, 5, 400} { // in its start, at the copy, in it
		step(t, g, phase)
		back, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
		if err != nil {
			t.Fatalf("phase %s at tick %d: %v", g.front.Seam().Restores().Recs()[0].Phase, g.tick, err)
		}
		if !bytes.Equal(back.Encode(), g.Encode()) {
			t.Fatalf("the restored game differs at tick %d, phase %s", g.tick, g.front.Seam().Restores().Recs()[0].Phase)
		}
		step(t, back, 30)
		step(t, g, 30)
		if !bytes.Equal(back.Encode(), g.Encode()) {
			t.Fatalf("the restored game differs 30 s after tick %d", g.tick-30)
		}
	}
	runRestore(t, g, "db-main-1")
	if unreached() != 0 {
		t.Error("a class stays unreached after the restore")
	}
	g.forceBoxState(db, registry.BoxRestoring)
	if _, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs()); err == nil {
		t.Error("a box restoring with no restore in progress was accepted")
	}
}

// A restore is refused with its reason on its path: restore_running on the
// target, box_down on the target, no_room on a test's into; a parameter the
// offer does not list is invalid_params on it; a copy gone when it applies
// fails the action copy_gone.
//
// @test-link [[rule_restore_button]]
// @test-link [[specification_sim_restore]]
func TestRestoreRefusals(t *testing.T) {
	g := restoreGame(t, restorePolicies)
	db := boxIndex(t, g, "db-main-1")
	for _, c := range []struct {
		fields map[string]string
		code   string
		path   string
	}{
		{fullOf("what", "data.nope"), registry.RefusalInvalidParams, "params.what"},
		{fullOf("policy", "nope"), registry.RefusalInvalidParams, "params.policy"},
		{fullOf("from", "db-auth-1"), registry.RefusalInvalidParams, "params.from"},
		{fullOf("at", "2027-01-02T00:00:00Z"), registry.RefusalInvalidParams, "params.at"},
		{fullOf("mode", "partial"), registry.RefusalInvalidParams, "params.mode"},
		{fullOf("mode", "point_in_time"), registry.RefusalInvalidParams, "params.policy"},
		{fullOf("into", "app-1"), registry.RefusalInvalidParams, "params.into"},
	} {
		r := g.CheckRestore(db, restoreBlock(t, g, c.fields))
		if r == nil || r.Code != c.code || (r.Path != "" && r.Path != c.path) || (r.Path == "" && "params."+r.Param != c.path) {
			t.Errorf("%v: refusal %+v; want %s on %s", c.fields, r, c.code, c.path)
		}
	}
	good := restoreBlock(t, g, fullOf())
	g.forceBoxState(db, registry.BoxDown)
	if r := g.CheckRestore(db, good); r == nil || r.Code != registry.RefusalBoxDown || r.Path != "target" {
		t.Errorf("a box down: %+v", r)
	}
	g.forceBoxState(db, registry.BoxUp)
	g.front.Seam().Copies().ForceEdit(0, func(c *durability.CopyRec) { c.GB = 120 })
	if r := g.CheckRestore(db, good); r == nil || r.Code != registry.RefusalNoRoom || r.Path != "target" {
		t.Errorf("no room: %+v", r)
	}
	g.front.Seam().Copies().ForceEdit(0, func(c *durability.CopyRec) { c.GB = 50 })
	into := restoreBlock(t, g, fullOf("into", "db-auth-1"))
	g.front.Seam().Copies().ForceEdit(0, func(c *durability.CopyRec) { c.GB = 120 })
	if r := g.CheckRestore(db, into); r == nil || r.Code != registry.RefusalNoRoom || r.Param != "into" || r.Path != "" {
		t.Errorf("no room for a test: %+v", r)
	}
	g.front.Seam().Copies().ForceEdit(0, func(c *durability.CopyRec) { c.GB = 50 })
	startRestore(t, g, "db-main-1", fullOf())
	if r := g.CheckRestore(db, good); r == nil || r.Code != registry.RefusalRestoreRunning || r.Path != "target" || !g.RestoreRunning(db) {
		t.Errorf("a restore running: %+v", r)
	}

	// A copy gone when the action applies fails it, copy_gone.
	h := restoreGame(t, restorePolicies)
	b := restoreBlock(t, h, fullOf())
	h.Queue(Action{Kind: "restore", Target: "db-main-1", Params: b})
	h.front.Seam().Copies().ForceSet()
	step(t, h, 1)
	if n, ok := noticeOf(h.TakeNotices(), NoticeActionFailed); !ok || fieldOf(n, "reason") != registry.ReasonCopyGone || h.RestoreRunning(db) {
		t.Errorf("a copy gone: %+v", n)
	}
}

// A restore from an unusable copy spends its whole time and fails at its
// end, the data still lost and the box up; a test of it fails the copy and
// says the copy is unusable, a test of a good one proves it and measures its
// time, the box tested into serving all along and the source untouched; the
// test's copy uses its room while it runs.
//
// @test-link [[rule_unusable_copy_fails_restore_at_end]]
// @test-link [[rule_restore_test]]
func TestUnusableCopyFailsAtTheEndAndTestsProve(t *testing.T) {
	g := restoreGame(t, restorePolicies)
	g.front.Seam().Copies().ForceEdit(0, func(c *durability.CopyRec) { c.Usable = false })
	size := g.disk.DataGB(0)
	startRestore(t, g, "db-main-1", fullOf())
	cp := g.Copies()[0]
	at := registry.InstantText(cp.At)
	if v := g.Restores(); len(v) != 1 || v[0].Policy != cp.Policy || v[0].From != cp.Target || !v[0].At.Equal(cp.At) {
		t.Errorf("the restore in progress %+v; want the copy %+v named", v, cp)
	}
	if took := runRestore(t, g, "db-main-1"); took != 3315 {
		t.Errorf("the failing restore took %d s; want its whole 3,315", took)
	}
	ns := g.TakeNotices()
	if n, ok := noticeOf(ns, NoticeRestoreFailed); !ok || fieldOf(n, "reason") != "copy_unusable" ||
		fieldOf(n, "policy") != cp.Policy || fieldOf(n, "from") != cp.Target || fieldOf(n, "at") != at {
		t.Errorf("notices %+v; want restore_failed, copy_unusable, with the copy %+v", ns, cp)
	}
	if o := g.RestoreOutcomes(); len(o) != 1 || o[0].Policy != cp.Policy || o[0].From != cp.Target || o[0].At != g.clock.TicksTo(cp.At) {
		t.Errorf("outcomes %+v; want the copy %+v named", o, cp)
	}
	if g.fleet.State(boxIndex(t, g, "db-main-1")) != registry.BoxUp || g.disk.DataGB(0) != size || g.Copies()[0].Failed != true {
		t.Errorf("after: box %v, data %v GB, copy %+v", g.fleet.State(0), g.disk.DataGB(0), g.Copies()[0])
	}

	// A test of a good copy.
	h := restoreGame(t, restorePolicies)
	auth, main := boxIndex(t, h, "db-auth-1"), boxIndex(t, h, "db-main-1")
	before := h.disk.StoredOn(auth)
	startRestore(t, h, "db-main-1", fullOf("into", "db-auth-1"))
	if h.fleet.State(auth) != registry.BoxUp || h.fleet.State(main) != registry.BoxUp || h.disk.StoredOn(auth) != before+50 {
		t.Errorf("during a test: auth %v, main %v, auth's copies %v GB", h.fleet.State(auth), h.fleet.State(main), h.disk.StoredOn(auth))
	}
	if !h.RestoreRunning(auth) || h.RestoreRunning(main) {
		t.Error("the test runs on the box tested into, not the source")
	}
	runRestore(t, h, "db-auth-1")
	n, ok := noticeOf(h.TakeNotices(), NoticeTestFinished)
	if !ok || fieldOf(n, "usable") != "true" || fieldOf(n, "duration") != "3315" || !h.Copies()[0].Proved {
		t.Errorf("test_finished %+v, copy %+v", n, h.Copies()[0])
	}
	if h.disk.StoredOn(auth) != before || h.disk.DataGB(0) < 50 || h.disk.DataGB(0) > 50.01 {
		t.Errorf("after a test: auth's copies %v GB, main %v GB; want the copy discarded, the data untouched", h.disk.StoredOn(auth), h.disk.DataGB(0))
	}
	// The same copy, now proved, restores at the nominal pace.
	startRestore(t, h, "db-main-1", fullOf())
	if took := runRestore(t, h, "db-main-1"); took != 1800+410 {
		t.Errorf("a proved copy's restore took %d s; want 2,210", took)
	}
}

// A line or the copy's target down pauses the copy, which moves nothing, and
// its return resumes it; a crash event leaves a restoring box as it is; any
// other leaving of restoring fails the restore, power_lost.
//
// @test-link [[rule_restoring_box_state]]
// @test-link [[specification_sim_restore]]
func TestRestorePausesAndResumesAndFailsOnARegionOutage(t *testing.T) {
	g := restoreGame(t, restorePolicies)
	startRestore(t, g, "db-main-1", fullOf())
	step(t, g, 2700+100)
	x := g.front.Seam().Restores().TransferAt(boxIndex(t, g, "db-main-1"))
	if x < 0 {
		t.Fatal("no copy transfer in the copy phase")
	}
	left := g.front.Seam().Transfers().Recs()[x].KB
	g.forceBoxState(boxIndex(t, g, "backups-1"), registry.BoxDown)
	step(t, g, 60)
	ns := g.TakeNotices()
	if n, ok := noticeOf(ns, NoticeRestorePaused); !ok || fieldOf(n, "reason") != "unreachable" {
		t.Fatalf("notices %+v; want restore_paused, unreachable", ns)
	}
	if got := g.front.Seam().Transfers().Recs()[g.front.Seam().Restores().TransferAt(boxIndex(t, g, "db-main-1"))].KB; got < left-83.4*1024 {
		t.Errorf("a paused copy moved %v KB", left-got)
	}
	g.forceBoxState(boxIndex(t, g, "backups-1"), registry.BoxUp)
	step(t, g, 5)
	if _, ok := noticeOf(g.TakeNotices(), NoticeRestoreResumed); !ok || g.front.Seam().Restores().Recs()[0].Paused {
		t.Error("the way back did not resume the restore")
	}

	// The crash event's guard leaves the box alone: BoxUp only.
	crash, err := g.set.EventKinds.Lookup("crash")
	if err != nil {
		t.Fatal(err)
	}
	if crash.Impl.Fire(eventGame(g), boxIndex(t, g, "db-main-1"), registry.Block{}) || !g.RestoreRunning(boxIndex(t, g, "db-main-1")) {
		t.Error("a crash touched a restoring box")
	}
	// A restart queued over it fails as restoring and leaves the restore be.
	if n := only(t, act(t, g, Action{Kind: "restart", Target: "db-main-1", Params: registry.Block{}})); n.Kind != NoticeActionFailed ||
		field(n, "reason") != registry.ReasonRestoring || !g.RestoreRunning(boxIndex(t, g, "db-main-1")) {
		t.Errorf("a restart over a restore: %+v", n)
	}
	// A region's outage reaching the box fails the restore, the box back up.
	g.front.Seam().Recovery().ForceRegionOutage(boxIndex(t, g, "db-main-1"))
	ns = g.TakeNotices()
	if n, ok := noticeOf(ns, NoticeRestoreFailed); !ok || fieldOf(n, "reason") != "region_outage" || g.RestoreRunning(boxIndex(t, g, "db-main-1")) ||
		g.front.Seam().Transfers().Count() != 0 || g.fleet.State(boxIndex(t, g, "db-main-1")) != registry.BoxUp {
		t.Errorf("notices %+v, restores %+v, transfers %+v; want restore_failed region_outage, the box up and nothing left", ns, g.front.Seam().Restores().Recs(), g.front.Seam().Transfers().Recs())
	}
}

// A point-in-time restore reads the latest full copy at or before the
// chosen time, then the log from the copy to that time, then replays it at
// 100 MB/s asked of the box's I/O: its phases in order, its achieved RPO the
// time from the chosen time to the start; a partial restore leaves its box
// serving, moves its share of the copy, and reports its RPO from the copy to
// the loss over the share.
//
// @test-link [[rule_restore_modes]]
// @test-link [[rule_restore_phases_and_time]]
// @test-link [[rule_restore_outcomes]]
func TestPointInTimeAndPartialRestores(t *testing.T) {
	g := restoreGame(t, restorePolicies+`  - {id: main-pitr, what: data.main, kind: continuous, where: [backups-1], retention: 7d}
`, hotelWrite, "{box: db-main-1, cpu_ms: 2, writes_kb: 1024}")
	g.TakeNotices()
	if s := shipOf(t, g, "main-pitr"); len(s.Log) == 0 {
		t.Fatal("no log shipped")
	}
	pit := map[string]string{"what": "data.main", "mode": "point_in_time", "policy": "main-pitr", "from": "backups-1", "at": "2027-01-04T01:00:00Z"}
	if r := g.CheckRestore(boxIndex(t, g, "db-main-1"), restoreBlock(t, g, pit)); r != nil {
		t.Fatalf("point in time refused: %+v", r)
	}
	r, refuse := func() (durability.RestoreRec, *registry.Refusal) {
		req, ref := g.front.Seam().Restores().ForceRead(boxIndex(t, g, "db-main-1"), restoreBlock(t, g, pit))
		if ref != nil {
			t.Fatalf("%+v", ref)
		}
		main := boxIndex(t, g, "db-main-1")
		return g.front.Seam().Restores().ForcePlan(main, req, g.tick)
	}()
	if refuse != nil || r.LogGB <= 0 || r.CopyGB != 50 || r.At != tickOf(t, g, "2027-01-04T01:00:00Z") {
		t.Fatalf("plan %+v, refusal %+v; want 50 GB of copy, a log, the chosen time", r, refuse)
	}
	startRestore(t, g, "db-main-1", pit)
	seen := map[string]bool{}
	for i := boxIndex(t, g, "db-main-1"); g.front.Seam().Restores().At(i) >= 0; step(t, g, 1) {
		seen[g.front.Seam().Restores().Recs()[0].Phase] = true
	}
	for _, p := range []string{"start", "copy", "log", "replay"} {
		if !seen[p] {
			t.Errorf("phase %s never ran: %v", p, seen)
		}
	}
	n, ok := noticeOf(g.TakeNotices(), NoticeRestoreFinished)
	if !ok || fieldOf(n, "rpo_hours") != "1.00" || fieldOf(n, "mode") != "point_in_time" {
		t.Errorf("restore_finished %+v; want an RPO of 1 h from the chosen time to the start", n)
	}

	// A partial restore, its loss told: the box serves, a share is moved.
	p := restoreGame(t, restorePolicies)
	db := boxIndex(t, p, "db-main-1")
	req, ref := p.front.Seam().Restores().ForceRead(db, restoreBlock(t, p, fullOf()))
	if ref != nil {
		t.Fatal(ref)
	}
	req.ForcePartial()
	loss := p.tick - 3600
	p.front.Seam().Losses().ForceStates(0, durability.LossStateRec{Tick: loss, Share: 0.2, Noticed: true})
	plan, ref := p.front.Seam().Restores().ForcePlan(db, req, p.tick)
	if ref != nil {
		t.Fatal(ref)
	}
	plan.Share, plan.CopyGB, plan.LossAt = 0.2, plan.CopyGB*0.2, loss
	p.front.Seam().Restores().ForceBegin(plan)
	if p.fleet.State(db) != registry.BoxUp || p.front.Seam().Restores().At(db) < 0 {
		t.Fatalf("a partial restore: box %v", p.fleet.State(db))
	}
	runRestore(t, p, "db-main-1")
	o := p.RestoreOutcomes()
	if len(o) != 1 || o[0].RPOSecs != loss-tickOf(t, p, "2027-01-03T00:00:00Z") || o[0].RPOGB < 10 || o[0].RPOGB > 10.01 {
		t.Errorf("outcomes %+v; want an RPO from the copy to the loss and 0.2 × 50 GB", o)
	}
	if got := p.disk.DataGB(0); got < 50 {
		t.Errorf("a partial restore changed the data to %v GB", got)
	}
}

// A policy's test_every restores its latest copy into test_into at its
// schedule, a test that proves the copy.
//
// @test-link [[rule_restore_test]]
func TestPolicyTestsItsLatestCopy(t *testing.T) {
	g := backupGame(t, `  - {id: main-full, what: data.main, kind: full, every: 1d, at: "23:00", where: [backups-1], retention: 14d,
      test_every: 1d, test_into: db-auth-1, copies: [{at: "2027-01-03T00:00:00Z", target: backups-1}]}
`)
	runTo(t, g, tickOf(t, g, "2027-01-04T23:00:30Z"))
	if !g.RestoreRunning(boxIndex(t, g, "db-auth-1")) {
		t.Fatal("no test started at the policy's schedule")
	}
	runRestore(t, g, "db-auth-1")
	if !g.Copies()[0].Proved {
		t.Errorf("copy %+v; want it proved by the test", g.Copies()[0])
	}
}

// dbRemovableGame is removableGame with its database on the office site,
// holding 8 GB of data and two removable disks, its data copied nightly to
// them, carried to the vault, and on to the box itself.
func dbRemovableGame(t *testing.T, where string, edits ...string) *Game {
	t.Helper()
	return removableGame(t, append([]string{
		"        removable_disks: [{id: r1, model: removable-hdd-2tb}, {id: r2, model: removable-hdd-2tb}]\n", "",
		`    - {id: db,  kind: database, label: "Database",   size: db-1}`, `    - id: db
      kind: database
      label: "Database"
      size: db-1
      site: office
      data: {id: dbdata, gb: 8}
      hardware:
        array:
          level: raid1
          disks:
            - {id: d3, model: hdd-4tb-nas, installed: "2025-03-01T00:00:00Z"}
            - {id: d4, model: hdd-4tb-nas, installed: "2025-03-01T00:00:00Z"}
        psus: [{id: p2, model: psu-550w}]
        removable_disks: [{id: r1, model: removable-hdd-2tb}, {id: r2, model: removable-hdd-2tb}]`,
		`  - {id: app-img, what: image.app, kind: full, every: 1d, at: "23:00", where: [removable.app], retention: 14d, carry_to: vault}`,
		`  - {id: db-img, what: data.dbdata, kind: full, every: 1d, at: "23:00", where: ` + where + `, retention: 14d, carry_to: vault}`,
		"actions: [restart, backup, set_policy, order_part, install_part]", "actions: [restart, backup, set_policy, restore, order_part, install_part]",
	}, edits...)...)
}

// A run to a removable disk then to the box itself sends its courier only
// once the second copy is made (the run's end), so the second leg reads the
// copy from the disk in its box (D519).
//
// @test-link [[rule_removable_media_and_courier]]
func TestCourierLeavesAtTheRunsEnd(t *testing.T) {
	g := dbRemovableGame(t, "[removable.db, db]")
	g.Queue(Action{Kind: "backup", Target: "db-img"})
	step(t, g, 1)
	for g.front.Seam().Transfers().Running("db-img") {
		if d := diskInfo(t, g, "r1"); d.Policy != "" && d.Carried {
			t.Fatalf("r1 %+v carried while the run's second copy is still being made", d)
		}
		step(t, g, 1)
	}
	if d := diskInfo(t, g, "r1"); d.Policy != "db-img" || !d.Carried || d.CarriedTo != "vault" {
		t.Errorf("r1 %+v; want it carried to the vault once the run ended", d)
	}
}

// A restore from a carried disk starts its copy only once the courier has
// brought the disk back: after its start, the courier's two hours, and then
// the copy at the disk's own rate.
//
// @test-link [[rule_removable_media_and_courier]]
// @test-link [[rule_restore_phases_and_time]]
// @test-link [[specification_sim_restore]]
func TestRestoreFromACarriedDiskFetchesIt(t *testing.T) {
	g := dbRemovableGame(t, "[removable.db]")
	g.Queue(Action{Kind: "backup", Target: "db-img"})
	step(t, g, 1)
	for g.front.Seam().Transfers().Running("db-img") {
		step(t, g, 1)
	}
	step(t, g, 2*3600+1)
	copyAt := g.Copies()[0].At.UTC().Format("2006-01-02T15:04:05Z")
	if d := diskInfo(t, g, "r1"); d.At != "vault" {
		t.Fatalf("r1 %+v; want it at the vault", d)
	}
	start := g.tick
	fields := map[string]string{"what": "data.dbdata", "policy": "db-img", "at": copyAt, "from": "removable.db"}
	startRestore(t, g, "db", fields)
	var copying int64 = -1
	for i := boxIndex(t, g, "db"); g.front.Seam().Restores().At(i) >= 0; step(t, g, 1) {
		if g.front.Seam().Restores().Recs()[0].Phase == "copy" && copying < 0 {
			copying = g.tick - 1
		}
		if g.tick-start > 100_000 {
			t.Fatalf("restore stuck: %+v disk %+v transfers %+v", g.front.Seam().Restores().Recs()[0], diskInfo(t, g, "r1"), g.front.Seam().Transfers().Recs())
		}
	}
	if want := start + 2700 + clk.Seconds(g.sc.Hardware.Sites[g.hardware.Power().Place(boxIndex(t, g, "db"))].Travel.Time); copying != want {
		t.Errorf("the copy phase began at tick %d; want %d, after the start and the courier's trip back to the box's site", copying, want)
	}
	if d := diskInfo(t, g, "r1"); d.Offline || d.At != "" {
		t.Errorf("r1 %+v; want it back in its box", d)
	}
	if _, ok := noticeOf(g.TakeNotices(), NoticeRestoreFinished); !ok {
		t.Error("the restore did not finish")
	}
}

// A test that finds an unusable copy raises a critical test_finished, a usable
// one an info one; every restore_failed is critical; restore_started tells a
// test from a restore.
//
// @test-link [[specification_restore_expected_end]]
// @test-link [[rule_backup_notices]]
func TestRestoreNoticesAreCriticalWhenBrokenAndMarkTests(t *testing.T) {
	g := restoreGame(t, restorePolicies)
	ns := startRestore(t, g, "db-main-1", fullOf("into", "db-auth-1"))
	if n, ok := noticeOf(ns, NoticeRestoreStarted); !ok || fieldOf(n, "test") != "true" {
		t.Errorf("a test's restore_started %+v; want test true", n)
	}
	runRestore(t, g, "db-auth-1")
	if n, ok := noticeOf(g.TakeNotices(), NoticeTestFinished); !ok || n.Severity != Info {
		t.Errorf("a usable test's test_finished %+v; want info", n)
	}

	b := restoreGame(t, restorePolicies)
	b.front.Seam().Copies().ForceEdit(0, func(c *durability.CopyRec) { c.Usable = false })
	startRestore(t, b, "db-main-1", fullOf("into", "db-auth-1"))
	runRestore(t, b, "db-auth-1")
	if n, ok := noticeOf(b.TakeNotices(), NoticeTestFinished); !ok || n.Severity != Critical || fieldOf(n, "usable") != "false" {
		t.Errorf("an unusable test's test_finished %+v; want critical", n)
	}

	r := restoreGame(t, restorePolicies)
	r.front.Seam().Copies().ForceEdit(0, func(c *durability.CopyRec) { c.Usable = false })
	ns = startRestore(t, r, "db-main-1", fullOf())
	if n, ok := noticeOf(ns, NoticeRestoreStarted); !ok || fieldOf(n, "test") != "false" {
		t.Errorf("a restore's restore_started %+v; want test false", n)
	}
	runRestore(t, r, "db-main-1")
	if n, ok := noticeOf(r.TakeNotices(), NoticeRestoreFailed); !ok || n.Severity != Critical {
		t.Errorf("restore_failed %+v; want critical", n)
	}

	o := restoreGame(t, restorePolicies)
	startRestore(t, o, "db-main-1", fullOf())
	o.front.Seam().Recovery().ForceRegionOutage(boxIndex(t, o, "db-main-1"))
	if n, ok := noticeOf(o.TakeNotices(), NoticeRestoreFailed); !ok || n.Severity != Critical {
		t.Errorf("an aborted restore's restore_failed %+v; want critical", n)
	}
}

// A restore's expected end, read on its first tick, is the start notice's;
// it holds as the copy moves and moves later while the restore is paused.
//
// @test-link [[specification_restore_expected_end]]
func TestRestoreExpectedEndIsWorkedOutOnEachRead(t *testing.T) {
	g := restoreGame(t, restorePolicies)
	ns := startRestore(t, g, "db-main-1", fullOf())
	n, _ := noticeOf(ns, NoticeRestoreStarted)
	at := func() int64 {
		v := g.Restores()
		if len(v) != 1 {
			t.Fatalf("restores %+v", v)
		}
		return v[0].ExpectedEnd
	}
	first := at()
	if got := registry.InstantText(g.clock.Instant(first)); got != fieldOf(n, "expected_end") {
		t.Errorf("expected end %s on the first tick; the notice says %s", got, fieldOf(n, "expected_end"))
	}
	step(t, g, 2700+100)
	if got := at(); got != first {
		t.Errorf("expected end %d during the copy; want %d, unmoved at nominal rates", got, first)
	}
	g.forceBoxState(boxIndex(t, g, "backups-1"), registry.BoxDown)
	step(t, g, 60)
	p := at()
	step(t, g, 600)
	if got := at(); got <= p || got < first+600 {
		t.Errorf("expected end %d after a pause of 600 s from %d (first %d); want it later", got, p, first)
	}
}

// A restore with a phase still to run that has no rate has no expected end:
// −1 in the engine, "none" in the start notice, left out of the view.
//
// @test-link [[specification_restore_expected_end]]
func TestRestoreWithNoRateHasNoExpectedEnd(t *testing.T) {
	g := dbRemovableGame(t, "[removable.db]")
	runBackup(t, g, "db-img")
	// the copy's source has no rate: the disk it is read from reads at none
	g.forceNoRemovableRate()
	g.TakeNotices()
	copyAt := g.Copies()[0].At.UTC().Format("2006-01-02T15:04:05Z")
	ns := startRestore(t, g, "db", map[string]string{"what": "data.dbdata", "policy": "db-img", "at": copyAt, "from": "removable.db"})
	n, ok := noticeOf(ns, NoticeRestoreStarted)
	if !ok {
		t.Fatal("no restore_started notice")
	}
	if got := fieldOf(n, "expected_end"); got != "none" {
		t.Errorf("expected_end field %q; want none", got)
	}
	if !strings.Contains(n.Text, "its end is not known yet") {
		t.Errorf("notice %q; want it to say the end is not known", n.Text)
	}
	if v := g.Restores(); len(v) != 1 || v[0].ExpectedEnd != -1 {
		t.Errorf("restores %+v; want ExpectedEnd -1", v)
	}
}
