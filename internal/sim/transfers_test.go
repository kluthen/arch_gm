package sim

import (
	"bytes"
	"math"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/codec"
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
	for step(t, g, 1); g.front.records.transfers.running(id); step(t, g, 1) {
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
	if len(g.front.records.book.flows) != 2 || g.front.records.book.flows[0].asked != 62.5 || g.front.records.book.flows[1].asked != 62.5 {
		t.Fatalf("the asked rates %+v; want half of 125 MB/s each", g.front.records.book.flows)
	}
	g.Queue(Action{Kind: "backup", Target: "main-slow"})
	step(t, g, 2)
	if got := []float64{g.front.records.book.flows[0].asked, g.front.records.book.flows[1].asked, g.front.records.book.flows[2].asked}; !slices.Equal(got,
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

// The transfers' trees sit in the flow's plan in the visiting order, never
// the order they were added in (spec D606): three policies due on one
// morning tick, declared in the reverse of their ids' order, and a further
// leg starting on the tick a later policy's run was pressed, ahead of it; a
// save taken then resumes to the run kept going, state hash for state hash,
// while their classes share the main database's queues with the morning's
// calls. Laid out in the order they were added, the resumed game sums the
// database's classes in another order from the next tick.
//
// @test-link [[specification_sim_traffic_transfers]]
// @test-link [[specification_sim_transfers]]
// @test-link [[rule_saves_resume_with_backups_in_flight]]
func TestTransfersLaidOutInVisitingOrder(t *testing.T) {
	g := backupGame(t, `  - {id: c-auth, what: data.accounts, kind: full, every: 1d, at: "10:00", where: [db-main-1, backups-1], retention: 14d}
  - {id: b-main, what: data.main, kind: full, every: 1d, at: "10:00", where: [backups-1], retention: 14d}
  - {id: a-main, what: data.main, kind: full, every: 1d, at: "10:00", where: [backups-1], retention: 14d}
  - {id: d-auth, what: data.accounts, kind: full, every: 1d, at: "05:00", where: [db-main-1], retention: 14d}
`)
	runTo(t, g, tickOf(t, g, "2027-01-05T10:00:00Z"))
	step(t, g, 1)
	order := func() string {
		var b []byte
		for _, x := range g.front.records.transfers {
			b = append(b, x.policy...)
			b = strconv.AppendInt(append(b, '/'), int64(x.leg), 10)
			b = append(b, ' ')
		}
		return string(b)
	}
	if got := order(); got != "a-main/0 b-main/0 c-auth/0 " {
		t.Fatalf("visited %q; want a-main, b-main, c-auth", got)
	}
	for n := 0; g.front.records.transfers[2].kb > 0; n++ {
		if n > 3600 {
			t.Fatal("c-auth's first leg never moves whole")
		}
		step(t, g, 1)
	}
	// The next tick presses d-auth's run in its queue phase, then ends
	// c-auth's first leg and starts its second in the run phase.
	g.Queue(Action{Kind: "backup", Target: "d-auth"})
	step(t, g, 1)
	if got := order(); got != "a-main/0 b-main/0 c-auth/1 d-auth/0 " {
		t.Fatalf("visited %q; want c-auth's second leg ahead of d-auth's run", got)
	}
	var trees []handle
	for _, f := range g.front.records.book.flows {
		trees = append(trees, f.src, f.dst)
	}
	if got := g.traffic.GroupTrees(g.groups.transfers); !slices.Equal(got, trees) {
		t.Fatalf("the transfers' trees %v; want %v, the visiting order", got, trees)
	}
	step(t, g, 5)
	back, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	shared := 0 // ticks compared with two transfers or more
	for n := 0; len(g.front.records.transfers) > 0; n++ {
		if n > 7200 {
			t.Fatal("the runs never end")
		}
		if len(g.front.records.transfers) > 1 {
			shared++
		}
		step(t, g, 1)
		step(t, back, 1)
		if g.Hash() != back.Hash() {
			t.Fatalf("tick %d: the resumed game's state hash %s, the game kept going %s", g.Tick(), back.Hash(), g.Hash())
		}
	}
	if shared < 60 {
		t.Errorf("%d ticks compared with the runs sharing the queues; want a minute at least", shared)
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
	if len(g.front.records.transfers) != 1 {
		t.Fatalf("transfers %+v; want the run under way", g.front.records.transfers)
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
	if !g.disk.IOBox(copies) || !g.disk.IOBox(boxIndex(t, g, "backups-1")) {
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
	if got := g.disk.DataGB(0); got != 60 {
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
	if i < 0 || !reflect.DeepEqual(ns[i].Fields, []Field{{Name: "policy", Value: "main-to-auth"}, {Name: "target", Value: "db-auth-1"}, {Name: "reason", Value: "target_full"}}) {
		t.Errorf("notices %+v; want backup_failed, target full", ns)
	}
	if len(g.front.records.transfers) != 0 || len(g.Copies()) != 0 {
		t.Errorf("a failed run left %+v, %+v", g.front.records.transfers, g.Copies())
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
	g.front.records.broken = []brokenState{{event: 0, target: "data.main", state: brokenActive}}
	runBackup(t, g, "main-full")
	if len(g.front.records.copies) != 1 || g.front.records.copies[0].usable || g.front.records.copies[0].gb != 50 ||
		g.usedGB(boxIndex(t, g, "backups-1")) != 50 {
		t.Errorf("copies %+v; want one unusable copy of 50 GB, kept", g.front.records.copies)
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
	g.forceAddRemovable("r1", app)
	g.front.handOn(g.front.transfers.startRun(g.front.records.policies.index("orders"), g.Tick()))
	for n := 0; g.front.records.transfers.running("orders"); n++ {
		if n > 100_000 {
			t.Fatal("the run never ends")
		}
		step(t, g, 1)
	}
	var egress []ledger.Entry
	for _, e := range g.books.Ledger().Journal().Entries(0) {
		if e.Kind == ledger.KindEgress {
			egress = append(egress, e)
		}
	}
	if len(egress) != 1 || egress[0].Amount != -money.Amount(30*90_000) || egress[0].Subject != "db" || g.front.records.book.egressUsed != 100 {
		t.Errorf("egress entries %+v, free used %v; want 30 GB charged, $2.70, 100 GB free used", egress, g.front.records.book.egressUsed)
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
		spoil func(d *records)
	}{
		{"a sequence number past the counter", func(d *records) { d.transfers[0].seq = d.book.next }},
		{"a transfer twice", func(d *records) { d.transfers = append(d.transfers, d.transfers[0]) }},
		{"no policy", func(d *records) { d.transfers[0].policy = "nope" }},
		{"another target", func(d *records) { d.transfers[0].to = "db-auth-1" }},
		{"KB not finite", func(d *records) { d.transfers[0].kb = math.NaN() }},
		{"a negative reservation", func(d *records) { d.transfers[0].reserved = -1 }},
		{"free egress negative", func(d *records) { d.book.egressUsed = -1 }},
		{"too many transfers", func(d *records) {
			for range registry.MaxPolicies * registry.MaxPolicyTargets {
				d.transfers = append(d.transfers, d.transfers[0])
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := backupGame(t, mainToCloud)
			g.Queue(Action{Kind: "backup", Target: "main-full"})
			step(t, g, 3)
			c.spoil(&g.front.records)
			e := &encoder{}
			durabilitySection.encode(g, e)
			d := codec.NewDecoder(e.Bytes())
			durabilitySection.decode(g, d)
			if d.Err() == nil {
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
	if len(g.front.records.transfers) != 0 || g.usedGB(backups) != 0 {
		t.Errorf("after the delete: transfers %+v, backups at %v GB", g.front.records.transfers, g.usedGB(backups))
	}

	g = backupGame(t, mainToCloud)
	g.Queue(Action{Kind: "backup", Target: "main-full"})
	step(t, g, 2)
	g.TakeNotices()
	g.forceBoxState(boxIndex(t, g, "db-main-1"), registry.BoxDown)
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
	if len(g.front.records.transfers) != 0 {
		t.Fatal("a run before its time")
	}
	runTo(t, g, tickOf(t, g, "2027-01-04T00:31:00Z"))
	if len(g.front.records.transfers) != 1 || !g.front.records.transfers.running("inc") {
		t.Fatalf("no run at 00:30: %+v", g.front.records.transfers)
	}
	runTo(t, g, tickOf(t, g, "2027-01-04T01:35:00Z"))
	var inc []copyState
	for _, c := range g.front.records.copies {
		if c.policy == "inc" {
			inc = append(inc, c)
		}
	}
	if len(inc) != 2 || inc[1].chain != inc[0].chain || inc[1].gb >= 1 || inc[0].gb < 50 {
		t.Fatalf("copies %+v; want a full, then an incremental of the hour's writes on its chain", inc)
	}
	first := tickOf(t, g, "2027-01-04T00:30:00Z")
	runTo(t, g, tickOf(t, g, "2027-01-05T01:00:00Z"))
	hourly := slices.IndexFunc(g.front.records.copies, func(c copyState) bool { return c.policy == "hourly" && c.point == first })
	chain := slices.IndexFunc(g.front.records.copies, func(c copyState) bool { return c.policy == "inc" && c.point == first })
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
	g.front.records.transfers[0].egressKB = 150 * kbPerGB
	g.front.records.book.egressUsed = 20
	g.runPhase(tickOf(t, g, "2027-02-01T00:00:00Z"))
	if g.front.records.book.egressUsed != 0 || g.front.records.transfers[0].egressKB != 0 {
		t.Errorf("free used %v, egress left %v; want both 0", g.front.records.book.egressUsed, g.front.records.transfers[0].egressKB)
	}
	es := g.books.Ledger().Journal().Entries(0)
	if e := es[len(es)-1]; e.Kind != ledger.KindEgress || e.Amount != -money.Amount(70*90_000) {
		t.Errorf("the last entry %+v; want 70 GB charged", e)
	}
}

// removableGame is first-server-hardware with a vault site two hours away,
// two removable disks in the app server, and a nightly image of it written
// to them and carried to the vault; backup, set_policy and the part
// actions available.
func removableGame(t *testing.T, edits ...string) *Game {
	t.Helper()
	return newHardwareGame(t, Options{}, append([]string{
		"    - {use: isp-pro}\n", "    - {use: isp-pro}\n    - {use: removable-hdd-2tb}\n",
		"        - {id: line1, model: isp-pro}\n", "        - {id: line1, model: isp-pro}\n" + `    - id: vault
      kind: office
      label: "The vault"
      utc_offset: "+01:00"
      travel: {time: 2h, cost: "30.00"}
      parts:
        - {id: line2, model: isp-pro}
`,
		"        psus: [{id: p1, model: psu-550w}]\n", "        psus: [{id: p1, model: psu-550w}]\n" +
			"        removable_disks: [{id: r1, model: removable-hdd-2tb}, {id: r2, model: removable-hdd-2tb}]\n",
		"\ncustomers:\n", "\npolicies:\n" +
			`  - {id: app-img, what: image.app, kind: full, every: 1d, at: "23:00", where: [removable.app], retention: 14d, carry_to: vault}` +
			"\n\ncustomers:\n",
		"actions: [restart]", "actions: [restart, backup, set_policy, order_part, install_part]",
	}, edits...)...)
}

// diskInfo is removable disk id as the backup tool reports it.
func diskInfo(t *testing.T, g *Game, id string) DiskInfo {
	t.Helper()
	for _, d := range g.Disks() {
		if d.Part == id {
			return d
		}
	}
	t.Fatalf("no disk %s in %+v", id, g.Disks())
	return DiskInfo{}
}

// A written disk is carried to its policy's site by a courier, at that
// site's travel cost, and reaches it after its travel time, offline; the
// next run writes the blank disk, and when it lands the courier brings the
// oldest back, so that the rotation goes on, one copy per disk.
//
// @test-link [[rule_removable_media_and_courier]]
// @test-link [[specification_part_kind_removable_disk]]
// @test-link [[rule_backup_run]]
func TestCarriedDiskReachesItsSite(t *testing.T) {
	g := removableGame(t)
	runBackup(t, g, "app-img")
	written := g.tick - 1
	d := diskInfo(t, g, "r1")
	if d.Policy != "app-img" || !d.Carried || d.CarriedTo != "vault" || d.Arrives != written+2*3600 {
		t.Fatalf("r1 %+v; want its copy, carried to the vault, arriving two hours after %d", d, written)
	}
	var courier []ledger.Entry
	for _, e := range g.books.Ledger().Journal().Entries(0) {
		if e.Kind == ledger.KindCourier {
			courier = append(courier, e)
		}
	}
	if len(courier) != 1 || courier[0].Amount != -money.Amount(30_000_000) || courier[0].Subject != "vault" {
		t.Fatalf("courier entries %+v; want one of the vault's 30.00", courier)
	}
	step(t, g, d.Arrives-g.tick)
	if d := diskInfo(t, g, "r1"); !d.Carried {
		t.Fatalf("r1 %+v landed before its travel time", d)
	}
	step(t, g, 1)
	if d := diskInfo(t, g, "r1"); d.Carried || d.At != "vault" || !d.Offline {
		t.Fatalf("r1 %+v; want it at the vault, offline", d)
	}

	runBackup(t, g, "app-img")
	if d := diskInfo(t, g, "r2"); d.Policy != "app-img" || d.CarriedTo != "vault" {
		t.Fatalf("r2 %+v; want the blank disk written and carried", d)
	}
	step(t, g, diskInfo(t, g, "r2").Arrives-g.tick+1)
	if d := diskInfo(t, g, "r1"); d.CarriedTo != "office" {
		t.Fatalf("r1 %+v; want it brought back to the office when r2 lands", d)
	}
	step(t, g, diskInfo(t, g, "r1").Arrives-g.tick+1)
	runBackup(t, g, "app-img")
	if d := diskInfo(t, g, "r1"); d.Point != g.front.records.copies[len(g.front.records.copies)-1].point || len(g.Copies()) != 2 {
		t.Errorf("r1 %+v, copies %+v; want r1 rewritten, one copy per disk", d, g.Copies())
	}
	back, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(back.Encode(), g.Encode()) || !reflect.DeepEqual(back.Disks(), g.Disks()) {
		t.Errorf("the restored game's disks differ: %+v, %+v", back.Disks(), g.Disks())
	}
}

// With every disk away, a run to them is unreachable; a policy with one
// disk carried has none left to write.
//
// @test-link [[rule_removable_media_and_courier]]
// @test-link [[rule_run_fails_loudly_or_silently]]
func TestRemovableWithNoDiskHomeFails(t *testing.T) {
	g := removableGame(t, "        removable_disks: [{id: r1, model: removable-hdd-2tb}, {id: r2, model: removable-hdd-2tb}]\n",
		"        removable_disks: [{id: r1, model: removable-hdd-2tb}]\n")
	runBackup(t, g, "app-img")
	g.TakeNotices()
	runBackup(t, g, "app-img")
	ns := g.TakeNotices()
	if i := slices.IndexFunc(ns, func(n Notice) bool { return n.Kind == NoticeBackupFailed }); i < 0 || ns[i].Fields[2].Value != reasonUnreachable {
		t.Errorf("notices %+v; want backup_failed, unreachable", ns)
	}
}

// A removable disk goes only in a site box, at most 8 in one: install_part
// offers none for a cloud box, nor a ninth.
//
// @test-link [[specification_part_kind_removable_disk]]
// @test-link [[rule_removable_media_and_courier]]
func TestNinthOrCloudRemovableDiskRefused(t *testing.T) {
	g := removableGame(t)
	app, db := boxIndex(t, g, "app"), boxIndex(t, g, "db")
	if got := g.Free(registry.TargetBox, app, kindRemovable); got != 6 {
		t.Errorf("the app server takes %d more removable disks; want 6", got)
	}
	if got := g.Free(registry.TargetBox, db, kindRemovable); got != 0 {
		t.Errorf("the cloud database takes %d removable disks; want none", got)
	}
	rm, _ := g.hardware.Reads().ModelIndex("removable-hdd-2tb")
	g.forceSpares(0, rm, 3)
	e, err := g.set.Actions.Lookup("install_part")
	if err != nil {
		t.Fatal(err)
	}
	ma := e.Impl.(registry.ModelAction)
	offers := func() bool {
		return slices.ContainsFunc(ma.ModelChoices(g, registry.TargetBox, app), func(c registry.ModelChoice) bool {
			return c.Model == "removable-hdd-2tb"
		})
	}
	if !offers() || ma.AvailableOn(g, registry.TargetBox, db) {
		t.Fatal("install_part does not offer a third disk in the app server, or offers the cloud database a part")
	}
	for n := 3; n <= 8; n++ {
		(&entryGame{g: g}).InstallPart("r"+strconv.Itoa(n), registry.PlaceBox, app, "removable-hdd-2tb")
	}
	if g.Free(registry.TargetBox, app, kindRemovable) != 0 || offers() {
		t.Error("a ninth removable disk is offered")
	}
	if got := len(g.front.media.removable(app)); got != 8 {
		t.Errorf("%d removable disks in the app server; want 8", got)
	}
}

// outcomes are a policy's reports' outcomes, oldest first.
func outcomes(g *Game, id string) []string {
	var out []string
	for _, r := range g.RunReports(id) {
		out = append(out, r.Outcome)
	}
	return out
}

// Each policy reports its runs (spec D516): a success with its size, a
// failure with its reason and target, a scheduled run skipped while one is
// under way at its scheduled time, a run stopped by a change; at most 32
// kept, a deleted policy's gone with it; a save with them resumes
// identically.
//
// @test-link [[rule_backup_run]]
// @test-link [[rule_run_fails_loudly_or_silently]]
// @test-link [[specification_state_durability_section]]
// @test-link [[rule_saves_resume_with_backups_in_flight]]
func TestRunReports(t *testing.T) {
	slow := `  - {id: main-slow, what: data.main, kind: full, every: 1d, at: "23:00", where: [backups-1], retention: 14d, throttle_mb_s: 10}
`
	g := backupGame(t, mainToCloud+slow, "actions: [restart, resize, backup]", "actions: [restart, resize, backup, set_policy]")
	runBackup(t, g, "main-full")
	rs := g.RunReports("main-full")
	if len(rs) != 1 || rs[0].Outcome != "succeeded" || rs[0].GB != 50 || !rs[0].End.After(rs[0].Start) {
		t.Fatalf("reports %+v; want one success of 50 GB", rs)
	}

	g.Queue(Action{Kind: "backup", Target: "main-full"})
	step(t, g, 2)
	g.forceBoxState(boxIndex(t, g, "db-main-1"), registry.BoxDown)
	step(t, g, 1)
	g.forceBoxState(boxIndex(t, g, "db-main-1"), registry.BoxUp)
	if rs := g.RunReports("main-full"); len(rs) != 2 || rs[1].Outcome != "failed" || rs[1].Reason != reasonSourceDown ||
		rs[1].Target != "backups-1" {
		t.Fatalf("reports %+v; want a failure, source_down at backups-1", rs)
	}

	runTo(t, g, tickOf(t, g, "2027-01-04T22:30:00Z"))
	g.Queue(Action{Kind: "backup", Target: "main-slow"})
	runTo(t, g, tickOf(t, g, "2027-01-04T23:00:01Z"))
	rs = g.RunReports("main-slow")
	at := g.clock.Instant(tickOf(t, g, "2027-01-04T23:00:00Z"))
	if len(rs) != 1 || rs[0].Outcome != "skipped" || !rs[0].Start.Equal(at) {
		t.Fatalf("reports %+v; want the 23:00 run skipped, at 23:00", rs)
	}
	back, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(back.Encode(), g.Encode()) || !reflect.DeepEqual(back.RunReports("main-slow"), rs) {
		t.Fatal("the restored game's reports differ")
	}

	params := map[string]registry.Raw{
		"what": {Kind: registry.RawString, Text: "data.main"}, "kind": {Kind: registry.RawString, Text: "full"},
		"every": {Kind: registry.RawString, Text: "1d"}, "retention": {Kind: registry.RawString, Text: "7d"},
		"where": {Kind: registry.RawList, Items: []registry.Raw{{Kind: registry.RawString, Text: "backups-1"}}}}
	g.Queue(Action{Kind: "set_policy", Target: "main-slow", Params: setPolicyBlock(t, g, params)})
	step(t, g, 1)
	if got := outcomes(g, "main-slow"); !slices.Equal(got, []string{"skipped", "stopped"}) {
		t.Fatalf("outcomes %v; want skipped, then the run stopped by the change", got)
	}

	for range 40 {
		g.front.records.policies.report("main-slow", runReport{outcome: runSkipped})
	}
	if n := len(g.RunReports("main-slow")); n != maxRunReports {
		t.Errorf("%d reports kept; want %d", n, maxRunReports)
	}
	g.Queue(Action{Kind: "set_policy", Target: "main-slow", Params: setPolicyBlock(t, g, map[string]registry.Raw{
		"delete": {Kind: registry.RawBool, Text: "true"}})})
	step(t, g, 1)
	params["create"] = registry.Raw{Kind: registry.RawBool, Text: "true"}
	g.Queue(Action{Kind: "set_policy", Target: "main-slow", Params: setPolicyBlock(t, g, params)})
	step(t, g, 1)
	if rs := g.RunReports("main-slow"); g.front.records.policies.index("main-slow") < 0 || len(rs) != 0 {
		t.Errorf("a policy made again on a deleted one's id reports %+v; want none", rs)
	}
}

// A run that fails at a later target goes on and reports failed, naming
// its first failure.
//
// @test-link [[rule_backup_run]]
func TestRunFailingLaterReportsItsFirstFailure(t *testing.T) {
	g := backupGame(t, `  - {id: two, what: data.main, kind: full, every: 1d, at: "23:00", where: [backups-1, db-auth-1], retention: 14d}
`, "data: {id: accounts, gb: 2}}", "data: {id: accounts, gb: 60}}")
	runBackup(t, g, "two")
	rs := g.RunReports("two")
	if len(rs) != 1 || rs[0].Outcome != "failed" || rs[0].Reason != reasonTargetFull || rs[0].Target != "db-auth-1" {
		t.Errorf("reports %+v; want failed, target_full at db-auth-1 (40 GB free for a 50 GB copy)", rs)
	}
	if cs := g.Copies(); len(cs) != 1 || cs[0].Target != "backups-1" {
		t.Errorf("copies %+v; want the first target's", cs)
	}
}

// A box only a backup's transfer reaches, the backups' object storage during
// a run, reads a response of 0, never NaN: a stream frame holds only numbers
// JSON can write.
//
// @test-link [[specification_sim_class_index]]
func TestABoxOnlyATransferReachesReadsAResponseOfZero(t *testing.T) {
	g := backupGame(t, mainToCloud)
	step(t, g, tickOf(t, g, "2027-01-04T23:00:00Z"))
	for i := 0; i < 400; i++ {
		step(t, g, 1)
		if v := omniscient(t, g, "backups-1.response"); v.Data && v.Float != 0 {
			t.Fatalf("at tick %d backups-1.response %+v; want 0", g.tick, v)
		}
	}
}
