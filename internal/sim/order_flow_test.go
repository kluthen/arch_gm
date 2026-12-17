package sim

import (
	"fmt"
	"hash"
	"hash/fnv"
	"slices"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// tracer plays a game a tick at a time and folds into one figure what each
// tick did: the state hash, the notices' kinds, and the ledger's entries at
// the end. A tick that nothing in the durability's lists, the flow or the
// notices makes busy is folded one in 600 only, the state then being what a
// later hash shows.
type tracer struct {
	t   *testing.T
	g   *Game
	h   hash.Hash64
	all bool // every tick folded
}

func newTracer(t *testing.T, g *Game) *tracer {
	t.Helper()
	return &tracer{t: t, g: g, h: fnv.New64a()}
}

func (r *tracer) busy() bool {
	d := &r.g.front.records
	return len(d.transfers) > 0 || len(d.restores) > 0 || d.book.layoutPending() || r.g.boxlife.AnyReinstall() ||
		slices.ContainsFunc(d.media, func(m medium) bool { return m.to != noTrip })
}

// to plays to tick n.
func (r *tracer) to(n int64) {
	r.t.Helper()
	for r.g.Tick() < n {
		step(r.t, r.g, 1)
		ns := kindsOf(r.g.TakeNotices())
		if r.all || r.busy() || ns != "" || r.g.Tick()%600 == 0 {
			fmt.Fprintf(r.h, "%d %s %s\n", r.g.Tick(), r.g.Hash(), ns)
		}
		if r.all && r.g.Tick()%secondsPerMinute == 0 {
			// What the minute left for the observables to read: the derived
			// readings the state hash does not hold.
			mon := &r.g.monitoring
			for i := range mon.observables {
				fmt.Fprintf(r.h, "%s=%v ", mon.observables[i].info.Name, mon.value(i, r.g.Tick(), r.g))
			}
			fmt.Fprintln(r.h)
		}
	}
}

// figure ends the trace: the ledger's entries and the state hash.
func (r *tracer) figure() string {
	for _, e := range r.g.LedgerEntries(0) {
		fmt.Fprintf(r.h, "%v\n", e)
	}
	fmt.Fprintf(r.h, "%s\n", r.g.Hash())
	return fmt.Sprintf("%016x", r.h.Sum64())
}

type orderCase struct {
	name string
	play func(t *testing.T) string
	want string
}

func runOrderCases(t *testing.T, cases []orderCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.play(t); got != c.want {
				t.Errorf("trace of %s: %s, want %s", c.name, got, c.want)
			}
		})
	}
}

// The order of effects after the flow's run (map §6 row 11): the box's
// backlog and its I/O backlog before the out-of-memory kill, which empties
// both, on three boxes killed on one tick; the figure is the state hash,
// the notices' kinds and the observables' values each tick, as the code
// before the cut gives them.
//
// @test-link [[rule_tick_processing_order]]
func TestOrderFlow(t *testing.T) {
	runOrderCases(t, []orderCase{
		{"two-oom", playTwoOOM, "e1ed1afeeb16aea8"},
	})
}

// The order of the run phase (map §6 rows 9 and 13): the couriers land
// before a restore moves on, the restore takes its transfer sequence number
// before the run due on its tick.
//
// @test-link [[rule_tick_processing_order]]
func TestOrderRunPhase(t *testing.T) {
	runOrderCases(t, []orderCase{
		{"hardware", playHardwareScript, "92d43760ee3b257d"},
		{"couriers", playCouriers, "e81ed0559dec3bea"},
		{"month-egress", playMonthEgress, "e44600ebb0f177be"},
		{"run-and-test", playRunAndTest, "cf4fbf7dd665e87c"},
		{"restore-and-run", playRestoreAndRun, "95bf8366c48c1718"},
	})
}

// The order of the minute's calls (map §6 row 12): the log segment closed
// before the data grows, the sensors read before the conditionals judge them,
// the integrals read before they are emptied.
//
// @test-link [[rule_tick_processing_order]]
// @test-link [[rule_segment_minute_order]]
func TestOrderMinute(t *testing.T) {
	runOrderCases(t, []orderCase{
		{"minute", playMinute, "74aa1a6a5c720c56"},
	})
}

// playMinute is the six boxes with the main data's continuous log shipped to
// cloud storage and two conditional events, one on a workload's rate and
// one on a journey's Apdex, both met by the first minute of traffic: every
// tick of the minutes around it traced.
func playMinute(t *testing.T) string {
	g := backupGame(t, mainPITR, "events: []", `events:
  - {id: on-cpu, kind: crash, target: service-c-1, timing: {when: {observable: api-gateway-1.cpu, op: ">", value: 0, for: "1m"}, delay: "0s"}, params: {recovery: auto, recover_after: "25m"}, expect: felt}
  - {id: on-mem, kind: crash, target: service-b-1, timing: {when: {observable: service-b-1.mem, op: ">", value: 0, for: "1m"}, delay: "0s"}, params: {recovery: auto, recover_after: "25m"}, expect: felt}
`)
	runTo(t, g, tickOf(t, g, "2027-01-04T06:55:00Z"))
	r := newTracer(t, g)
	r.all = true
	r.to(tickOf(t, g, "2027-01-04T07:20:00Z"))
	return r.figure()
}

// playRestoreAndRun is a restore whose copy phase starts on the tick a run
// is due: the restore takes the next transfer sequence number first.
func playRestoreAndRun(t *testing.T) string {
	g := restoreGame(t, restorePolicies)
	runTo(t, g, tickOf(t, g, "2027-01-04T22:15:00Z"))
	r := newTracer(t, g)
	g.Queue(Action{Kind: "restore", Target: "db-main-1", Params: restoreBlock(t, g, fullOf())})
	r.to(tickOf(t, g, "2027-01-04T23:30:00Z"))
	return r.figure()
}

func playTwoOOM(t *testing.T) string {
	g := twoOOMGame(t)
	runTo(t, g, 6*3600-60)
	r := newTracer(t, g)
	r.all = true
	r.to(6*3600 + 1200)
	return r.figure()
}

// playHardwareScript is a database restoring when both its disks fail, its
// site's power cut and returned, its disks replaced and its array rebuilt
// and reinstalled, every tick of it traced.
func playHardwareScript(t *testing.T) string {
	g := dbGame(t)
	step(t, g, 2*86400)
	cs := g.Copies()
	fields := map[string]string{"what": "data.ledger", "policy": "ledger-full", "at": registry.InstantText(cs[0].At), "from": "backups"}
	r := newTracer(t, g)
	g.Queue(Action{Kind: "restore", Target: "db", Params: restoreBlock(t, g, fields)})
	r.to(g.Tick() + 6)
	eg := eventGame(g)
	for _, id := range []string{"d3", "d4"} {
		eg.FailPart(part(t, g, id))
	}
	r.to(g.Tick() + 1)
	eg.CutPower(0, registry.DurationRange{From: 600 * time.Second, To: 600 * time.Second})
	r.to(g.Tick() + 600 + 3600)
	for _, id := range []string{"d3", "d4"} {
		eg.ReplacePart(part(t, g, id), "hdd-4tb-nas")
	}
	act(t, g, rebuildArrayOn("db"))
	a, _ := g.OwnAction(boxIndex(t, g, "db"))
	r.to(a.UpAt + 1)
	return r.figure()
}

// playCouriers is a database whose nightly copy is written to a removable
// disk, carried to the vault and on, then restored from the carried disk.
func playCouriers(t *testing.T) string {
	g := dbRemovableGame(t, "[removable.db, db]")
	r := newTracer(t, g)
	g.Queue(Action{Kind: "backup", Target: "db-img"})
	r.to(g.Tick() + 1)
	for g.front.records.transfers.running("db-img") {
		r.to(g.Tick() + 1)
	}
	r.to(g.Tick() + 2*3600 + 1)
	copyAt := g.Copies()[0].At.UTC().Format("2006-01-02T15:04:05Z")
	b := restoreBlock(t, g, map[string]string{"what": "data.dbdata", "policy": "db-img", "at": copyAt, "from": "removable.db"})
	g.Queue(Action{Kind: "restore", Target: "db", Params: b})
	r.to(g.Tick() + 1)
	for i := boxIndex(t, g, "db"); g.front.restores.at(i) >= 0; {
		r.to(g.Tick() + 1)
	}
	r.to(g.Tick() + 2*86400)
	return r.figure()
}

// playMonthEgress is a run to cloud object storage that crosses midnight
// into a month's first day.
func playMonthEgress(t *testing.T) string {
	g := backupGame(t, `  - {id: main-full, what: data.main, kind: full, every: 1d, at: "23:55", where: [backups-1], retention: 14d}
`, `start: "2027-01-04T00:00:00Z"`, `start: "2027-01-30T00:00:00Z"`, `end:   "2027-01-18T00:00:00Z"`, `end:   "2027-03-18T00:00:00Z"`)
	runTo(t, g, tickOf(t, g, "2027-01-31T23:50:00Z"))
	r := newTracer(t, g)
	r.to(tickOf(t, g, "2027-02-01T00:10:00Z"))
	return r.figure()
}

// playRunAndTest is a policy whose run and restore test fall due on the
// same tick.
func playRunAndTest(t *testing.T) string {
	g := backupGame(t, `  - {id: main-full, what: data.main, kind: full, every: 1d, at: "23:00", where: [backups-1], retention: 14d,
      test_every: 1d, test_into: db-auth-1, copies: [{at: "2027-01-03T00:00:00Z", target: backups-1}]}
`)
	runTo(t, g, tickOf(t, g, "2027-01-04T22:59:00Z"))
	r := newTracer(t, g)
	r.to(tickOf(t, g, "2027-01-05T00:30:00Z"))
	return r.figure()
}

// twoOOMGame is the six boxes with a full backup of the main data at 06:00
// moving through the flow, while the auth service, the payments service and
// the main database, all called by the hotels and overloaded, run out of
// memory on the same tick, each with a backlog and the database with an
// I/O backlog.
func twoOOMGame(t *testing.T) *Game {
	return backupGame(t, `  - {id: main-full, what: data.main, kind: full, every: 1d, at: "06:00", where: [backups-1], retention: 14d}
`, "{box: service-c-1, cpu_ms: 15}",
		"{box: service-c-1, cpu_ms: 3000, mem_mb: 60000}, {box: service-a-1, cpu_ms: 2500, mem_mb: 60000, from: api-gateway-1}",
		"{box: db-main-1, cpu_ms: 2, writes_kb: 2}", "{box: db-main-1, cpu_ms: 2, calls: 10, io_ops: 10000, mem_mb: 60000, writes_kb: 2}")
}

// At a month's start the egress moved is charged in the transfers' order, the
// free GB reaching the first, before a transfer that finished on that tick is
// removed (map §6 row 9): a finished transfer removed first charges its own
// egress ahead of the others, against the free GB not yet reset, so the
// entries the ledger books are not the same ones.
//
// @test-link [[rule_tick_processing_order]]
// @test-link [[rule_egress_charged]]
func TestOrderEgressBeforeFinish(t *testing.T) {
	g := backupGame(t, mainToCloud)
	g.Queue(Action{Kind: "backup", Target: "main-full"})
	step(t, g, 2)
	moving := g.front.records.transfers[0]
	moving.egressKB = 150 * kbPerGB
	done := moving
	done.seq, done.kb, done.egressKB = g.front.records.book.next, 0, 50*kbPerGB
	g.front.records.book.next++
	g.front.records.transfers[0] = moving
	g.front.transfers.insert(done) // after moving in the visiting order: its sequence number is later
	g.front.records.book.egressUsed = 20
	before := len(g.books.Ledger().Journal().Entries(0))
	g.runPhase(tickOf(t, g, "2027-02-01T00:00:00Z"))
	es := g.books.Ledger().Journal().Entries(before)
	want := []money.Amount{-money.Amount(70 * 90_000), -money.Amount(50 * 90_000)}
	var got []money.Amount
	for _, e := range es {
		if e.Kind == ledger.KindEgress {
			got = append(got, e.Amount)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("egress entries %v; want %v (70 GB, then 50 GB)", got, want)
	}
}

// A copy that finishes on the tick its disk's courier arrives finds no disk
// in its box (map §6 row 9: what is lost): the finished transfers choose a
// disk before the couriers land, so the run fails and says so; the disk is
// home after the tick.
//
// @test-link [[rule_tick_processing_order]]
// @test-link [[rule_removable_media_and_courier]]
func TestOrderFinishBeforeArrivals(t *testing.T) {
	g := dbRemovableGame(t, "[removable.db]")
	g.Queue(Action{Kind: "backup", Target: "db-img"})
	step(t, g, 2)
	db := boxIndex(t, g, "db")
	arrive := g.Tick() + 1
	for _, p := range g.front.media.removable(db) {
		g.front.media.set(medium{part: p, at: 0, to: -1, arrives: arrive})
	}
	g.front.records.transfers[0].kb = 0
	g.TakeNotices()
	g.runPhase(arrive)
	home := slices.ContainsFunc(g.front.media.removable(db), func(p int) bool { return g.front.media.at(p).home() })
	if ns := kindsOf(g.TakeNotices()); ns != "backup_failed" || len(g.Copies()) != 0 || !home {
		t.Errorf("notices %q, %d copies, a disk home %v; want backup_failed, none, true", ns, len(g.Copies()), home)
	}
}

// A run and a restore test due on one tick: the run reserves its copy's room
// first, so the test into the same box, which no longer has the room, is
// refused and does not start (map §6 row 9: what is run, what is refused).
//
// @test-link [[rule_tick_processing_order]]
func TestOrderRunBeforeTest(t *testing.T) {
	g := backupGame(t, `  - {id: main-full, what: data.main, kind: full, every: 1d, at: "23:00", where: [db-auth-1, backups-1], retention: 14d,
      test_every: 1d, test_into: db-auth-1, copies: [{at: "2027-01-03T00:00:00Z", target: backups-1}]}
`)
	runTo(t, g, tickOf(t, g, "2027-01-04T23:00:01Z"))
	if len(g.front.records.transfers) != 1 || len(g.front.records.restores) != 0 {
		t.Errorf("%d transfers, %d restores; want the run, no test", len(g.front.records.transfers), len(g.front.records.restores))
	}
}

// A run whose source goes down is failed before the flow is laid out, so
// the flow of the tick does not move data for it (map §6 row 9: what is
// moved, what is charged): the layout is current when the phase ends.
//
// @test-link [[rule_tick_processing_order]]
func TestOrderWaysBeforeLayout(t *testing.T) {
	g := backupGame(t, mainToCloud)
	g.Queue(Action{Kind: "backup", Target: "main-full"})
	step(t, g, 2)
	g.forceBoxState(boxIndex(t, g, "db-main-1"), registry.BoxDown)
	g.runPhase(g.Tick() + 1)
	if len(g.front.records.transfers) != 0 || g.front.records.book.layoutPending() {
		t.Errorf("%d transfers, relayout pending %v; want the run failed and the flow laid out without it", len(g.front.records.transfers), g.front.records.book.layoutPending())
	}
}

// A copy that expires at the minute's end no longer takes the room of the
// data's growth (map §6 row 12: what is kept): the copies expire before the
// data grows, so the growth is capped by the room the copies left.
//
// @test-link [[rule_tick_processing_order]]
// @test-link [[rule_segment_minute_order]]
func TestOrderExpireBeforeGrow(t *testing.T) {
	g := backupGame(t, `  - {id: main-full, what: data.main, kind: full, every: 1d, at: "23:00", where: [db-auth-1], retention: 14d,
      copies: [{at: "2027-01-03T00:00:00Z", target: db-auth-1}]}
`)
	step(t, g, 120)
	g.front.records.copies[0].expires = g.Tick()
	g.forceWritesKB(1, 70*kbPerGB)
	if err := g.minutePhase(g.Tick()); err != nil {
		t.Fatal(err)
	}
	if got := g.disk.DataGB(1); got != 72 {
		t.Errorf("accounts grew to %v GB; want 72, the expired copy's room freed first", got)
	}
}

// The first minute's end marks that a minute has ended before the conditionals
// judge: a conditional on a journey's Apdex counts the first minute (map §6
// row 12: what is felt), not the second.
//
// @test-link [[rule_tick_processing_order]]
// @test-link [[rule_conditional_timing]]
func TestOrderMinuteRanBeforeConditionals(t *testing.T) {
	s := defaults()
	s.events = conditionalCrash("fine", "journey.apdex", ">=", "0", "3m", "1h")
	g := newGame(t, s, Options{})
	stepTo(t, g, 60)
	if n := g.events[0].when.count; n != 1 {
		t.Errorf("the first minute's end counted %d; want 1", n)
	}
}
