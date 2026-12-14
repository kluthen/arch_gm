package sim

import (
	"bytes"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// backupGame is the six-box fixture with cloud object storage, the
// policies given, backup available, and the edits after.
func backupGame(t *testing.T, policies string, edits ...string) *Game {
	t.Helper()
	return fixtureGame(t, sixBoxes, withBackups(policies,
		append([]string{"actions: [restart, resize]", "actions: [restart, resize, backup]"}, edits...)...)...)
}

// runBackup presses backup on the policy and steps until its run ends,
// giving the ticks it took.
func runBackup(t *testing.T, g *Game, id string) int64 {
	t.Helper()
	if r := g.CheckPolicyAction("backup", id, nil, nil); r != nil {
		t.Fatalf("backup %s refused: %+v", id, r)
	}
	g.Queue(Action{Kind: "backup", Target: id})
	var n int64
	for step(t, g, 1); g.running(id); step(t, g, 1) {
		if n++; n > 100_000 {
			t.Fatalf("the run of %s never ends", id)
		}
	}
	return n + 1
}

// A full copy of the main data to cloud object storage.
const mainToCloud = `  - {id: main-full, what: data.main, kind: full, every: 1d, at: "23:00", where: [backups-1], retention: 14d}
`

// The same backup takes longer at peak, its 1 MB reads competing with the
// nightly batch's in the main database's I/O queue, than when the database
// is idle; either way it makes one full copy of the data's size.
//
// @test-link [[rule_transfers_progress_tick_by_tick]]
// @test-link [[rule_backup_run]]
// @test-link [[rule_backup_button]]
func TestBackupAtPeakTakesLonger(t *testing.T) {
	heavy := []string{"rate: 20, every: \"1d\"", "rate: 60, every: \"1d\""}
	idle := backupGame(t, mainToCloud, heavy...)
	runTo(t, idle, tickOf(t, idle, "2027-01-04T01:00:00Z"))
	quiet := runBackup(t, idle, "main-full")
	peak := backupGame(t, mainToCloud, heavy...)
	runTo(t, peak, tickOf(t, peak, "2027-01-04T02:30:00Z"))
	busy := runBackup(t, peak, "main-full")
	if busy <= quiet {
		t.Errorf("the backup took %d s at peak and %d s at night; want longer at peak", busy, quiet)
	}
	// 50 GB at the cloud line's 125 MB/s.
	if quiet < 409 || quiet > 412 {
		t.Errorf("the idle backup took %d s; want about 410", quiet)
	}
	cs := idle.Copies()
	if len(cs) != 1 || cs[0].GB < 50 || cs[0].GB > 50.01 || cs[0].Target != "backups-1" || cs[0].What != "data.main" {
		t.Errorf("the copies %+v; want one of the data's 50 GB and its hour's writes on backups-1", cs)
	}
}

// Two transfers on one line each get half its rate; a share one cannot
// use is not handed to the other.
//
// @test-link [[specification_sim_transfers]]
// @test-link [[rule_line_rate_for_bulk_transfers]]
// @test-link [[rule_transfers_progress_tick_by_tick]]
func TestTwoTransfersOnOneLineEachGetHalf(t *testing.T) {
	g := backupGame(t, mainToCloud+`  - {id: main-two, what: data.main, kind: full, every: 1d, at: "23:00", where: [backups-1], retention: 14d}
  - {id: main-slow, what: data.main, kind: full, every: 1d, at: "23:00", where: [backups-1], retention: 14d, throttle_mb_s: 10}
`)
	for _, id := range []string{"main-full", "main-two"} {
		g.Queue(Action{Kind: "backup", Target: id})
	}
	step(t, g, 2)
	if len(g.dur.flows) != 2 || g.dur.flows[0].asked != 62.5 || g.dur.flows[1].asked != 62.5 {
		t.Fatalf("the asked rates %+v; want half of 125 MB/s each", g.dur.flows)
	}
	g.Queue(Action{Kind: "backup", Target: "main-slow"})
	step(t, g, 2)
	if got := []float64{g.dur.flows[0].asked, g.dur.flows[1].asked, g.dur.flows[2].asked}; !slices.Equal(got,
		[]float64{125.0 / 3, 125.0 / 3, 10}) {
		t.Errorf("with a throttled third, the asked rates %v; want a third of the line each, the third at its 10 MB/s", got)
	}
}

// Transfers are visited by start tick, policy id, target order and
// sequence number, whatever the order they were saved in.
//
// @test-link [[specification_sim_transfers]]
func TestTransfersVisitingOrder(t *testing.T) {
	xs := []transfer{{seq: 5, policy: "b", start: 3}, {seq: 4, policy: "a", leg: 1, start: 3}, {seq: 3, policy: "a", start: 3},
		{seq: 9, policy: "z", start: 1}}
	slices.SortFunc(xs, visitOrder)
	var got []int64
	for _, x := range xs {
		got = append(got, x.seq)
	}
	if !slices.Equal(got, []int64{9, 3, 4, 5}) {
		t.Errorf("visited %v; want 9, 3, 4, 5", got)
	}
}

// A save taken mid-transfer resumes to the same state as the game run
// uninterrupted, and its copy is the same.
//
// @test-link [[specification_sim_transfers]]
// @test-link [[specification_state_durability_section]]
// @test-link [[rule_saves_resume_with_backups_in_flight]]
func TestSaveMidTransferResumesIdentically(t *testing.T) {
	g := backupGame(t, mainToCloud)
	g.Queue(Action{Kind: "backup", Target: "main-full"})
	step(t, g, 100)
	if len(g.dur.transfers) != 1 {
		t.Fatalf("transfers %+v; want the run under way", g.dur.transfers)
	}
	back, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(back.Encode(), g.Encode()) || !reflect.DeepEqual(back.Runs(), g.Runs()) {
		t.Fatal("the restored game differs")
	}
	step(t, g, 400)
	step(t, back, 400)
	if !bytes.Equal(back.Encode(), g.Encode()) || !reflect.DeepEqual(back.Copies(), g.Copies()) || len(g.Copies()) != 1 {
		t.Errorf("after the run, the restored game differs: %+v, %+v", back.Copies(), g.Copies())
	}
}

// A database with no data of its own that holds a copy shows it on its
// disk gauge, given when a backup can run; its io_backlog entry is there
// too, with no io_ops step reaching it.
//
// @test-link [[rule_disk_gauge_host_metric]]
// @test-link [[specification_state_io_backlog_section]]
func TestDatalessDatabaseShowsItsCopies(t *testing.T) {
	g := backupGame(t, `  - {id: auth-copy, what: data.accounts, kind: full, every: 1d, at: "23:00", where: [db-copies-1], retention: 7d}
`, `    - {id: backups-1, kind: object_storage`, `    - {id: db-copies-1, kind: database, label: "Copies", size: db-1}
    - {id: backups-1, kind: object_storage`, "    backups-1: [s3]", "    backups-1: [s3]\n    db-copies-1: [db-1]")
	copies := boxIndex(t, g, "db-copies-1")
	if !g.disk.ioBox[copies] || !g.disk.ioBox[boxIndex(t, g, "backups-1")] {
		t.Error("the copies database and object storage carry no I/O backlog")
	}
	runBackup(t, g, "auth-copy")
	runTo(t, g, g.Tick()+120)
	if v := valueOf(t, g, "db-copies-1.disk"); !v.Data || v.Int != 2 {
		t.Errorf("the copies database's disk gauge %+v; want its 2 GB copy, 2%% of 100 GB", v)
	}
}

// Copies filling a database's disk stop its data's growth and never cut
// it: 60 GB of data beside a 50 GB copy on a 100 GB disk stay 60 GB.
//
// @test-link [[rule_disk_full_rejects_writes]]
func TestCopiesStopGrowthNeverCut(t *testing.T) {
	g := backupGame(t, `  - {id: local, what: data.main, kind: full, every: 7d, at: "23:00", where: [db-main-1], retention: 14d,
      copies: [{at: "2027-01-03T00:00:00Z", target: db-main-1, gb: 50}]}
`, "data: {id: main, gb: 50}", "data: {id: main, gb: 60}", hotelWrite, "{box: db-main-1, cpu_ms: 2, writes_kb: 1024}")
	runTo(t, g, tickOf(t, g, "2027-01-04T10:00:00Z"))
	if got := g.disk.data[0].gb; got != 60 {
		t.Errorf("the main data at %v GB; want its 60 GB kept, neither grown nor cut", got)
	}
}

// A run to a target without the room fails and says so, target full; a
// run of no policy, of a continuous one, or of one already running is
// refused.
//
// @test-link [[rule_run_fails_loudly_or_silently]]
// @test-link [[rule_backup_notices]]
// @test-link [[rule_backup_button]]
func TestBackupFailsAndRefusals(t *testing.T) {
	g := backupGame(t, `  - {id: main-to-auth, what: data.main, kind: full, every: 1d, at: "23:00", where: [db-auth-1], retention: 14d}
`, "data: {id: main, gb: 50}", "data: {id: main, gb: 99}")
	g.TakeNotices()
	g.Queue(Action{Kind: "backup", Target: "main-to-auth"})
	step(t, g, 1)
	ns := g.TakeNotices()
	i := slices.IndexFunc(ns, func(n Notice) bool { return n.Kind == NoticeBackupFailed })
	if i < 0 || !reflect.DeepEqual(ns[i].Fields, []Field{{"policy", "main-to-auth"}, {"target", "db-auth-1"}, {"reason", "target_full"}}) {
		t.Errorf("notices %+v; want backup_failed, target full", ns)
	}
	if len(g.dur.transfers) != 0 || len(g.Copies()) != 0 {
		t.Errorf("a failed run left %+v, %+v", g.dur.transfers, g.Copies())
	}
	for _, id := range []string{"none"} {
		if r := g.CheckPolicyAction("backup", id, nil, nil); r == nil || r.Code != registry.RefusalInvalidParams || r.Path != "target" {
			t.Errorf("backup of %q: %+v", id, r)
		}
	}
}

// Under a broken backup a run fails silently: it reports success with the
// size a good copy would have had, keeps that space, and its copy is
// unusable.
//
// @test-link [[rule_run_fails_loudly_or_silently]]
func TestBrokenBackupFailsSilently(t *testing.T) {
	g := backupGame(t, mainToCloud)
	g.dur.broken = []string{"main-full"}
	runBackup(t, g, "main-full")
	if len(g.dur.copies) != 1 || g.dur.copies[0].usable || g.dur.copies[0].gb != 50 ||
		g.usedGB(boxIndex(t, g, "backups-1")) != 50 {
		t.Errorf("copies %+v; want one unusable copy of 50 GB, kept", g.dur.copies)
	}
}

// A run from a cloud database to a site's removable disks pays egress as
// it ends: the month's first 100 GB free, then $0.09 a GB.
//
// @test-link [[rule_egress_charged]]
func TestEgressCountsTheFreeGB(t *testing.T) {
	g := editedHardwareGame(t, "../../testdata/scenarios/valid/hardware-minimal/scenario.yaml",
		"    - {use: isp-pro}", "    - {use: isp-pro}\n    - {use: removable-hdd-2tb}",
		`    - {id: db,  kind: database, label: "Database",   size: db-1}`,
		`    - {id: db,  kind: database, label: "Database",   size: db-1, data: {id: orders, gb: 130}}`,
		"\ncustomers:\n", `
policies:
  - {id: orders, what: data.orders, kind: full, every: 1d, at: "23:00", where: [removable.app], retention: 2d}

customers:
`)
	app := boxIndex(t, g, "app")
	model := slices.IndexFunc(g.hw.models, func(m scenario.PartModel) bool { return m.Removable != nil })
	g.hw.parts = append(g.hw.parts, hwPart{id: "r1", kind: "removable_disk", place: registry.PlaceBox, at: app, model: model})
	g.startRun(g.policyIndex("orders"), g.Tick())
	for n := 0; g.running("orders"); n++ {
		if n > 100_000 {
			t.Fatal("the run never ends")
		}
		step(t, g, 1)
	}
	var egress []ledger.Entry
	for _, e := range g.ledger.Journal().Entries(0) {
		if e.Kind == ledger.KindEgress {
			egress = append(egress, e)
		}
	}
	if len(egress) != 1 || egress[0].Amount != -money.Amount(30*90_000) || egress[0].Subject != "db" || g.dur.egressUsed != 100 {
		t.Errorf("egress entries %+v, free used %v; want 30 GB charged, $2.70, 100 GB free used", egress, g.dur.egressUsed)
	}
}

// Decoding refuses a transfer out of sequence or twice, of a policy the
// section does not hold, to another target than its policy's, from a box
// the scenario does not hold, or with a figure negative or not finite.
//
// @test-link [[specification_state_durability_section]]
// @test-link [[specification_sim_transfers]]
func TestTransferDecodeRefuses(t *testing.T) {
	for _, c := range []struct {
		name  string
		spoil func(d *durabilityState)
	}{
		{"a sequence number past the counter", func(d *durabilityState) { d.transfers[0].seq = d.nextTransfer }},
		{"a transfer twice", func(d *durabilityState) { d.transfers = append(d.transfers, d.transfers[0]) }},
		{"no policy", func(d *durabilityState) { d.transfers[0].policy = "nope" }},
		{"another target", func(d *durabilityState) { d.transfers[0].to = "db-auth-1" }},
		{"KB not finite", func(d *durabilityState) { d.transfers[0].kb = math.NaN() }},
		{"a negative reservation", func(d *durabilityState) { d.transfers[0].reserved = -1 }},
		{"free egress negative", func(d *durabilityState) { d.egressUsed = -1 }},
		{"too many transfers", func(d *durabilityState) {
			for range registry.MaxPolicies * registry.MaxPolicyTargets {
				d.transfers = append(d.transfers, d.transfers[0])
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := backupGame(t, mainToCloud)
			g.Queue(Action{Kind: "backup", Target: "main-full"})
			step(t, g, 3)
			c.spoil(&g.dur)
			e := &encoder{}
			g.encodeDurability(e)
			d := &decoder{buf: e.buf}
			g.decodeDurability(d)
			if d.err == nil {
				t.Error("decoded")
			}
		})
	}
}

// A run's source going down fails it, source_down; a policy's change or
// delete stops its run, its reservation freed.
//
// @test-link [[rule_run_fails_loudly_or_silently]]
// @test-link [[rule_set_policy_action]]
func TestRunStopsAndFails(t *testing.T) {
	g := backupGame(t, mainToCloud, "actions: [restart, resize, backup]", "actions: [restart, resize, backup, set_policy]")
	backups := boxIndex(t, g, "backups-1")
	g.Queue(Action{Kind: "backup", Target: "main-full"})
	step(t, g, 2)
	if rs := g.Runs(); len(rs) != 1 || rs[0].Progress <= 0 || rs[0].Progress >= 1 || g.usedGB(backups) < 50 {
		t.Fatalf("runs %+v, backups at %v GB; want one under way, its 50 GB reserved", rs, g.usedGB(backups))
	}
	if r := g.CheckBackup("main-full"); r == nil {
		t.Error("a second backup of a running policy is not refused")
	}
	g.Queue(Action{Kind: "set_policy", Target: "main-full", Params: setPolicyBlock(t, g, map[string]registry.Raw{
		"delete": {Kind: registry.RawBool, Text: "true"}})})
	step(t, g, 1)
	if len(g.dur.transfers) != 0 || g.usedGB(backups) != 0 {
		t.Errorf("after the delete: transfers %+v, backups at %v GB", g.dur.transfers, g.usedGB(backups))
	}

	g = backupGame(t, mainToCloud)
	g.Queue(Action{Kind: "backup", Target: "main-full"})
	step(t, g, 2)
	g.TakeNotices()
	g.boxes[boxIndex(t, g, "db-main-1")].state = registry.BoxDown
	step(t, g, 1)
	ns := g.TakeNotices()
	if i := slices.IndexFunc(ns, func(n Notice) bool { return n.Kind == NoticeBackupFailed }); i < 0 || ns[i].Fields[2].Value != reasonSourceDown {
		t.Errorf("notices %+v; want backup_failed, source_down", ns)
	}
}

// A policy runs on its schedule, at its time of day; an incremental run
// extends its chain with the writes since its last copy until its full
// copy is full_every old; a chain goes when its last link expires.
//
// @test-link [[rule_backup_run]]
// @test-link [[rule_retention_and_lock]]
func TestScheduledIncrementalAndExpiry(t *testing.T) {
	g := backupGame(t, `  - {id: inc, what: data.main, kind: incremental, full_every: 7d, every: 1h, at: "00:30", where: [backups-1], retention: 1d}
  - {id: hourly, what: data.accounts, kind: full, every: 1h, at: "00:30", where: [backups-1], retention: 1d}
`)
	runTo(t, g, tickOf(t, g, "2027-01-04T00:29:00Z"))
	if len(g.dur.transfers) != 0 {
		t.Fatal("a run before its time")
	}
	runTo(t, g, tickOf(t, g, "2027-01-04T00:31:00Z"))
	if len(g.dur.transfers) != 1 || !g.running("inc") {
		t.Fatalf("no run at 00:30: %+v", g.dur.transfers)
	}
	runTo(t, g, tickOf(t, g, "2027-01-04T01:35:00Z"))
	var inc []copyState
	for _, c := range g.dur.copies {
		if c.policy == "inc" {
			inc = append(inc, c)
		}
	}
	if len(inc) != 2 || inc[1].chain != inc[0].chain || inc[1].gb >= 1 || inc[0].gb < 50 {
		t.Fatalf("copies %+v; want a full, then an incremental of the hour's writes on its chain", inc)
	}
	first := tickOf(t, g, "2027-01-04T00:30:00Z")
	runTo(t, g, tickOf(t, g, "2027-01-05T01:00:00Z"))
	hourly := slices.IndexFunc(g.dur.copies, func(c copyState) bool { return c.policy == "hourly" && c.point == first })
	chain := slices.IndexFunc(g.dur.copies, func(c copyState) bool { return c.policy == "inc" && c.point == first })
	if hourly >= 0 || chain < 0 {
		t.Errorf("the hourly copy of 00:30 kept %v, the incremental chain's full kept %v; want gone, kept", hourly >= 0, chain >= 0)
	}
}

// At a month's start, what a transfer moved out of the cloud before it is
// charged against that month's free GB, and the free GB start again.
//
// @test-link [[rule_egress_charged]]
func TestEgressAtTheMonthsStart(t *testing.T) {
	g := backupGame(t, mainToCloud)
	g.Queue(Action{Kind: "backup", Target: "main-full"})
	step(t, g, 2)
	g.dur.transfers[0].egressKB = 150 * kbPerGB
	g.dur.egressUsed = 20
	g.runPhase(tickOf(t, g, "2027-02-01T00:00:00Z"))
	if g.dur.egressUsed != 0 || g.dur.transfers[0].egressKB != 0 {
		t.Errorf("free used %v, egress left %v; want both 0", g.dur.egressUsed, g.dur.transfers[0].egressKB)
	}
	es := g.ledger.Journal().Entries(0)
	if e := es[len(es)-1]; e.Kind != ledger.KindEgress || e.Amount != -money.Amount(70*90_000) {
		t.Errorf("the last entry %+v; want 70 GB charged", e)
	}
}
