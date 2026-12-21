package sim

import (
	"bytes"
	"reflect"
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/durability"
)

// The main data's full copy and its continuous log, both to cloud object
// storage.
const mainPITR = mainToCloud + `  - {id: main-pitr, what: data.main, kind: continuous, where: [backups-1], retention: 7d}
`

// shipOf is the continuous policy's log.
func shipOf(t *testing.T, g *Game, id string) durability.ShipRec {
	t.Helper()
	k := g.front.Seam().Shipping().Index(id)
	if k < 0 {
		t.Fatalf("no log for %s", id)
	}
	return g.front.Seam().Shipping().Recs()[k]
}

// noticed tells whether a notice of that kind was given since the last
// take.
func noticed(g *Game, kind NoticeKind) bool {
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
	if !ok || !from.Equal(g.clock.Instant(g.Copies()[0].At.Unix()-g.clock.Start())) || g.clock.TicksTo(to) < g.tick-2*secondsPerMinute {
		t.Fatalf("the window %v to %v (%v) at %v; want from the full copy to within two minutes", from, to, ok, g.clock.Instant(g.tick))
	}
	if s := shipOf(t, g, "main-pitr"); len(s.Waiting) > 1 || s.LogGB() <= 0 {
		t.Fatalf("waiting %v, log %v GB; want shipped as it goes", s.Waiting, s.LogGB())
	}
	if rs := g.Runs(); len(rs) != 0 {
		t.Errorf("runs %+v; a continuous policy has none", rs)
	}

	shipping := func() string {
		for _, p := range g.Policies() {
			if p.ID == "main-pitr" {
				return p.Shipping
			}
			if p.Shipping != "" {
				t.Errorf("policy %s is not continuous and shows shipping %q", p.ID, p.Shipping)
			}
		}
		return "?"
	}
	if got := shipping(); got != ShippingOn {
		t.Errorf("shipping %q; want %q", got, ShippingOn)
	}
	g.TakeNotices()
	used := g.usedGB(db)
	g.forceBoxState(backups, registry.BoxDown)
	step(t, g, 1)
	if !noticed(g, NoticeShippingStopped) {
		t.Fatal("no shipping_stopped when the target went down")
	}
	if got := shipping(); got != ShippingStopped {
		t.Errorf("shipping %q; want %q once stopped", got, ShippingStopped)
	}
	_, stoppedAt, _ := g.Window("main-pitr")
	step(t, g, 30*secondsPerMinute)
	if noticed(g, NoticeShippingStopped) {
		t.Error("shipping_stopped said twice")
	}
	s := shipOf(t, g, "main-pitr")
	if _, end, _ := g.Window("main-pitr"); !end.Equal(stoppedAt) || len(s.Waiting) < 29 || s.WaitingKB() <= 0 {
		t.Fatalf("window end %v (stopped at %v), %d segments waiting, %v KB; want it still and the log piling up",
			end, stoppedAt, len(s.Waiting), s.WaitingKB())
	}
	if got := g.usedGB(db) - used; got < s.WaitingKB()/kbPerGB {
		t.Errorf("the source's disk grew %v GB; want at least the %v GB waiting", got, s.WaitingKB()/kbPerGB)
	}

	g.forceBoxState(backups, registry.BoxUp)
	for n := 0; !noticed(g, NoticeShippingCaughtUp); n++ {
		if n > 600 {
			t.Fatal("never caught up")
		}
		step(t, g, 1)
	}
	s = shipOf(t, g, "main-pitr")
	if _, end, _ := g.Window("main-pitr"); !end.After(stoppedAt) || len(s.Waiting) != 0 {
		t.Errorf("after catching up, window end %v, %d waiting; want it past %v, none waiting", end, len(s.Waiting), stoppedAt)
	}
	if got := shipping(); got != ShippingOn {
		t.Errorf("shipping %q; want %q after catching up", got, ShippingOn)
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
	g.forceBoxState(boxIndex(t, g, "backups-1"), registry.BoxDown)
	step(t, g, 10*secondsPerMinute+17)
	back, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(back.Encode(), g.Encode()) {
		t.Fatal("the restored game differs")
	}
	for _, x := range []*Game{g, back} {
		x.forceBoxState(boxIndex(t, x, "backups-1"), registry.BoxUp)
		step(t, x, 20*secondsPerMinute)
	}
	if !bytes.Equal(back.Encode(), g.Encode()) || !reflect.DeepEqual(back.front.Seam().Shipping().Recs(), g.front.Seam().Shipping().Recs()) {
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
	since, days := before.Since, len(before.Log)
	if days == 0 {
		t.Fatal("no log to keep")
	}
	g.Queue(Action{Kind: "set_policy", Target: "main-pitr", Params: setPolicyBlock(t, g, where("backups-1"))})
	step(t, g, 1)
	if s := shipOf(t, g, "main-pitr"); s.Since != since || len(s.Log) < days {
		t.Errorf("after a retention change, the log since %d with %d days; want since %d with %d", s.Since, len(s.Log), since, days)
	}
	g.Queue(Action{Kind: "set_policy", Target: "main-pitr", Params: setPolicyBlock(t, g, where("db-auth-1"))})
	step(t, g, 1)
	if s := shipOf(t, g, "main-pitr"); s.Since != g.tick-1 || len(s.Log) != 0 {
		t.Errorf("after a change of target, the log since %d with %d days; want since the change, empty", s.Since, len(s.Log))
	}
	g.Queue(Action{Kind: "set_policy", Target: "main-pitr", Params: setPolicyBlock(t, g, map[string]registry.Raw{
		"delete": {Kind: registry.RawBool, Text: "true"}})})
	step(t, g, 1)
	if g.front.Seam().Shipping().Count() != 0 || slices.ContainsFunc(g.front.Seam().Transfers().Recs(), func(x durability.TransferRec) bool { return x.Shipping }) {
		t.Errorf("after a delete: logs %+v, transfers %+v", g.front.Seam().Shipping().Recs(), g.front.Seam().Transfers().Recs())
	}
}

// pitrLocked is the main data's full copy and continuous log to cloud
// object storage, each under a one-day object lock.
const pitrLocked = `  - {id: main-full, what: data.main, kind: full, every: 1d, at: "23:00", where: [backups-1], retention: 14d, object_lock: 1d}
  - {id: main-pitr, what: data.main, kind: continuous, where: [backups-1], retention: 7d, object_lock: 1d}
`

// pitrGame is a game with a continuous policy, a full copy taken and its
// log shipped, at 2027-01-05 13:00.
func pitrGame(t *testing.T, policies string, events string) *Game {
	t.Helper()
	g := backupGame(t, policies, "actions: [restart, resize, backup]", "actions: [restart, resize, backup, restore]",
		"events: []", "events:\n"+events)
	runTo(t, g, tickOf(t, g, "2027-01-04T08:00:00Z"))
	runBackup(t, g, "main-full")
	runTo(t, g, tickOf(t, g, "2027-01-05T13:00:00Z"))
	return g
}

// pointInTimeAt is whether a point-in-time restore of the main data to the
// instant is found: the refusal the request meets, nil when none.
func pointInTimeAt(t *testing.T, g *Game, at string) *registry.Refusal {
	t.Helper()
	return g.front.Seam().Choices().FindPointInTime("main-pitr", "backups-1", "data.main", tickOf(t, g, at))
}

// After ransomware a continuous policy with no object lock has no window
// and a restore to before the attack is refused; one with a one-day lock
// keeps the last day's log, its window starting there, and the log waiting
// at the source is gone.
//
// @test-link [[rule_ransomware_event]]
// @test-link [[rule_continuous_backup]]
func TestRansomwareLosesTheShippedLogExceptWithinTheLock(t *testing.T) {
	g := pitrGame(t, mainPITR, "  []")
	if _, _, ok := g.Window("main-pitr"); !ok || pointInTimeAt(t, g, "2027-01-05T12:00:00Z") != nil {
		t.Fatal("no window before the attack")
	}
	g.hand().Ransomware()
	if s := shipOf(t, g, "main-pitr"); len(s.Log) != 0 || len(s.Waiting) != 0 || s.Since != g.tick {
		t.Errorf("log %+v, waiting %v, since %d; want it lost, starting again now", s.Log, s.Waiting, s.Since)
	}
	if _, _, ok := g.Window("main-pitr"); ok {
		t.Error("a window after ransomware with no lock")
	}
	if r := pointInTimeAt(t, g, "2027-01-05T12:00:00Z"); r == nil {
		t.Error("a restore to before the attack is not refused")
	}

	h := pitrGame(t, pitrLocked, "  []")
	before := shipOf(t, h, "main-pitr").LogGB()
	attack := h.tick
	h.hand().Ransomware()
	s := shipOf(t, h, "main-pitr")
	if s.Since != attack-86400 || s.LogGB() <= 0 || s.LogGB() >= before {
		t.Errorf("since %d (want %d), log %v GB of %v; want the last day kept", s.Since, attack-86400, s.LogGB(), before)
	}
	from, to, ok := h.Window("main-pitr")
	if !ok || h.clock.TicksTo(from) < attack-86400 || h.clock.TicksTo(to) != s.Shipped {
		t.Fatalf("window %v to %v (%v); want it inside the last day", from, to, ok)
	}
	if r := pointInTimeAt(t, h, "2027-01-05T12:00:00Z"); r != nil {
		t.Errorf("a restore within the lock refused: %+v", r)
	}
	if r := pointInTimeAt(t, h, "2027-01-04T20:00:00Z"); r == nil {
		t.Error("a restore to before the lock's start is not refused")
	}
}

// A region outage with data_lost loses a log shipped to a cloud target and
// the full copy with it, and one waiting at a cloud source.
//
// @test-link [[rule_region_outage_event]]
func TestRegionOutageWithDataLostEmptiesTheCloudLog(t *testing.T) {
	g := pitrGame(t, mainPITR, `  - {id: out, kind: region_outage, timing: {at: "2027-01-05T14:00:00Z"}, params: {duration: 1h, data_lost: true}, expect: felt}`+"\n")
	if s := shipOf(t, g, "main-pitr"); len(s.Log) == 0 {
		t.Fatal("no log before the outage")
	}
	runTo(t, g, tickOf(t, g, "2027-01-05T14:01:00Z"))
	s := shipOf(t, g, "main-pitr")
	if len(s.Log) != 0 || len(s.Waiting) > 2 || s.Since > g.tick {
		t.Errorf("log %+v, waiting %d; want the log lost", s.Log, len(s.Waiting))
	}
	if _, _, ok := g.Window("main-pitr"); ok {
		t.Error("a window after the outage")
	}
}

// Under a broken backup the log's segments shipped are broken ranges; the
// window the tool reports runs over them, and a test whose replay crosses
// one fails copy_unusable and reveals the break.
//
// @test-link [[rule_broken_backup]]
// @test-link [[rule_continuous_backup]]
func TestBrokenLogRangesAreHiddenInTheWindowAndFailAReplay(t *testing.T) {
	g := pitrGame(t, mainPITR, `  - {id: bb, kind: backup_broken, target: data.main, timing: {at: "2027-01-05T09:00:00Z"}, expect: unnoticed}`+"\n")
	s := shipOf(t, g, "main-pitr")
	if len(s.Broken) != 1 || s.Broken[0][0] > tickOf(t, g, "2027-01-05T09:02:00Z") || s.Broken[0][1] != s.Shipped {
		t.Fatalf("broken ranges %v, shipped %d; want one from 09:00 to the window's end", s.Broken, s.Shipped)
	}
	if _, to, ok := g.Window("main-pitr"); !ok || g.clock.TicksTo(to) != s.Shipped {
		t.Errorf("window end %v (%v); want it over the broken range, at %d", to, ok, s.Shipped)
	}
	if g.BrokenBackups()["bb"] != "active" {
		t.Fatalf("states %v; want active", g.BrokenBackups())
	}
	startRestore(t, g, "db-main-1", map[string]string{"what": "data.main", "mode": "point_in_time", "policy": "main-pitr",
		"at": "2027-01-05T12:00:00Z", "from": "backups-1", "into": "db-auth-1"})
	runRestore(t, g, "db-auth-1")
	if n, ok := noticeOf(g.TakeNotices(), NoticeTestFinished); !ok || fieldOf(n, "usable") != "false" || g.BrokenBackups()["bb"] != "revealed" {
		t.Errorf("notice %+v, states %v; want a test finding the copy unusable, and a revealed break", n, g.BrokenBackups())
	}
}
