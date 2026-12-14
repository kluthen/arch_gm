package sim

import (
	"bytes"
	"reflect"
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
)

// The main data's full copy and its continuous log, both to cloud object
// storage.
const mainPITR = mainToCloud + `  - {id: main-pitr, what: data.main, kind: continuous, where: [backups-1], retention: 7d}
`

// shipOf is the continuous policy's log.
func shipOf(t *testing.T, g *Game, id string) *shipState {
	t.Helper()
	k := g.shipIndex(id)
	if k < 0 {
		t.Fatalf("no log for %s", id)
	}
	return &g.dur.ships[k]
}

// noticed tells whether a notice of that kind was given since the last
// take.
func noticed(g *Game, kind string) bool {
	return slices.ContainsFunc(g.TakeNotices(), func(n Notice) bool { return n.Kind == kind })
}

// A continuous policy's window starts at its data's full copy and advances
// as its log segments ship; when its target cannot be reached shipping
// stops, said once, the window stands still and the log piles up on the
// source's disk; once the way is back the log drains, said, and the window
// moves again.
//
// @test-link [[rule_continuous_backup]]
// @test-link [[rule_backup_notices]]
// @test-link [[specification_sim_transfers]]
func TestContinuousWindowStopsAndPilesUp(t *testing.T) {
	g := backupGame(t, mainPITR)
	db, backups := boxIndex(t, g, "db-main-1"), boxIndex(t, g, "backups-1")
	if _, _, ok := g.Window("main-pitr"); ok {
		t.Fatal("a window before any full copy")
	}
	runTo(t, g, tickOf(t, g, "2027-01-04T08:00:00Z"))
	runBackup(t, g, "main-full")
	runTo(t, g, tickOf(t, g, "2027-01-04T10:00:00Z"))
	from, to, ok := g.Window("main-pitr")
	if !ok || !from.Equal(g.clock.instant(g.Copies()[0].At.Unix()-g.clock.start)) || g.clock.ticksTo(to) < g.tick-2*secondsPerMinute {
		t.Fatalf("the window %v to %v (%v) at %v; want from the full copy to within two minutes", from, to, ok, g.clock.instant(g.tick))
	}
	if s := shipOf(t, g, "main-pitr"); len(s.waiting) > 1 || s.logGB() <= 0 {
		t.Fatalf("waiting %v, log %v GB; want shipped as it goes", s.waiting, s.logGB())
	}
	if rs := g.Runs(); len(rs) != 0 {
		t.Errorf("runs %+v; a continuous policy has none", rs)
	}

	g.TakeNotices()
	used := g.usedGB(db)
	g.boxes[backups].state = registry.BoxDown
	step(t, g, 1)
	if !noticed(g, NoticeShippingStopped) {
		t.Fatal("no shipping_stopped when the target went down")
	}
	_, stoppedAt, _ := g.Window("main-pitr")
	step(t, g, 30*secondsPerMinute)
	if noticed(g, NoticeShippingStopped) {
		t.Error("shipping_stopped said twice")
	}
	s := shipOf(t, g, "main-pitr")
	if _, end, _ := g.Window("main-pitr"); !end.Equal(stoppedAt) || len(s.waiting) < 29 || s.waitingKB() <= 0 {
		t.Fatalf("window end %v (stopped at %v), %d segments waiting, %v KB; want it still and the log piling up",
			end, stoppedAt, len(s.waiting), s.waitingKB())
	}
	if got := g.usedGB(db) - used; got < s.waitingKB()/kbPerGB {
		t.Errorf("the source's disk grew %v GB; want at least the %v GB waiting", got, s.waitingKB()/kbPerGB)
	}

	g.boxes[backups].state = registry.BoxUp
	for n := 0; !noticed(g, NoticeShippingCaughtUp); n++ {
		if n > 600 {
			t.Fatal("never caught up")
		}
		step(t, g, 1)
	}
	if _, end, _ := g.Window("main-pitr"); !end.After(stoppedAt) || len(s.waiting) != 0 {
		t.Errorf("after catching up, window end %v, %d waiting; want it past %v, none waiting", end, len(s.waiting), stoppedAt)
	}
}

// A save taken while the log piles up resumes to the same state as the
// game run uninterrupted.
//
// @test-link [[specification_state_durability_section]]
// @test-link [[rule_saves_resume_with_backups_in_flight]]
func TestSaveWithAContinuousBacklogResumesIdentically(t *testing.T) {
	g := backupGame(t, mainPITR)
	runTo(t, g, tickOf(t, g, "2027-01-04T09:00:00Z"))
	g.boxes[boxIndex(t, g, "backups-1")].state = registry.BoxDown
	step(t, g, 10*secondsPerMinute+17)
	back, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(back.Encode(), g.Encode()) {
		t.Fatal("the restored game differs")
	}
	for _, x := range []*Game{g, back} {
		x.boxes[boxIndex(t, x, "backups-1")].state = registry.BoxUp
		step(t, x, 20*secondsPerMinute)
	}
	if !bytes.Equal(back.Encode(), g.Encode()) || !reflect.DeepEqual(back.dur.ships, g.dur.ships) {
		t.Error("after catching up, the restored game differs")
	}
}

// Changing a continuous policy keeps its log, waiting and shipped, unless the
// change is to what it protects or to its target, which starts it again; a
// re-save unchanged keeps the restorable window (D519); deleting it drops
// its log and its standing transfer.
//
// @test-link [[rule_continuous_backup]]
func TestContinuousChangedAndDeleted(t *testing.T) {
	g := backupGame(t, mainPITR, "actions: [restart, resize, backup]", "actions: [restart, resize, backup, set_policy]")
	runTo(t, g, tickOf(t, g, "2027-01-04T09:00:00Z"))
	where := func(id string) map[string]registry.Raw {
		return map[string]registry.Raw{
			"what": {Kind: registry.RawString, Text: "data.main"}, "kind": {Kind: registry.RawString, Text: "continuous"},
			"where":     {Kind: registry.RawList, Items: []registry.Raw{{Kind: registry.RawString, Text: id}}},
			"retention": {Kind: registry.RawString, Text: "3d"}}
	}
	before := shipOf(t, g, "main-pitr")
	since, days := before.since, len(before.log)
	if days == 0 {
		t.Fatal("no log to keep")
	}
	g.Queue(Action{Kind: "set_policy", Target: "main-pitr", Params: setPolicyBlock(t, g, where("backups-1"))})
	step(t, g, 1)
	if s := shipOf(t, g, "main-pitr"); s.since != since || len(s.log) < days {
		t.Errorf("after a retention change, the log since %d with %d days; want since %d with %d", s.since, len(s.log), since, days)
	}
	g.Queue(Action{Kind: "set_policy", Target: "main-pitr", Params: setPolicyBlock(t, g, where("db-auth-1"))})
	step(t, g, 1)
	if s := shipOf(t, g, "main-pitr"); s.since != g.tick-1 || len(s.log) != 0 {
		t.Errorf("after a change of target, the log since %d with %d days; want since the change, empty", s.since, len(s.log))
	}
	g.Queue(Action{Kind: "set_policy", Target: "main-pitr", Params: setPolicyBlock(t, g, map[string]registry.Raw{
		"delete": {Kind: registry.RawBool, Text: "true"}})})
	step(t, g, 1)
	if len(g.dur.ships) != 0 || slices.ContainsFunc(g.dur.transfers, func(x transfer) bool { return x.phase == transferShipping }) {
		t.Errorf("after a delete: logs %+v, transfers %+v", g.dur.ships, g.dur.transfers)
	}
}
