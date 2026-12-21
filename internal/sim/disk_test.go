package sim

import (
	"math"
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

// The six-box fixture's steps at the main database: browse's and the
// cafes' reads, the hotels' write.
const (
	browseRead = "{box: db-main-1, cpu_ms: 3, calls: 2, io_ops: 4}"
	cafesRead  = "{box: db-main-1, cpu_ms: 4, calls: 3, io_ops: 3}"
	hotelWrite = "{box: db-main-1, cpu_ms: 2, writes_kb: 2}"
	dbRates    = `price_per_month: "50.00", iops: 6000, mb_s: 250}`
)

// classAt is the output of the first class at box id on segment seg's
// journey k, and its journey's output.
func classAt(t *testing.T, g *Game, seg, k int, id string) (*flow.BoxOutput, *flow.Output) {
	t.Helper()
	j := market.SeamOf(&g.market).Seg(seg).Journey(k)
	for n, box := range j.Boxes() {
		if g.fleet.ID(box) == id {
			return &g.traffic.Outputs()[g.place(j.Tree())].Boxes[n], &g.traffic.Outputs()[g.place(j.Tree())]
		}
	}
	t.Fatalf("segment %d's journey %d does not call %s", seg, k, id)
	return nil, nil
}

// A 50 GB read at a cloud size's 125 MB/s holds the disk for about seven
// minutes (800 operations of 64 MB here, the step's largest, as long as
// 51,200 of 1 MB at that throughput); a heavy reader at the main database
// makes every query's I/O wait behind it.
//
// @test-link [[rule_disk_io_is_a_queue]]
// @test-link [[specification_flow_io_queue]]
func TestFiftyGBHoldsTheDiskSevenMinutes(t *testing.T) {
	g := fixtureGame(t, sixBoxes, dbRates, `price_per_month: "50.00"}`, browseRead, "{box: db-main-1, cpu_ms: 3, calls: 2}",
		cafesRead, "{box: db-main-1, cpu_ms: 4, calls: 3}", hotelWrite, "{box: db-main-1, cpu_ms: 2, io_ops: 800, io_kb: 65536}")
	db := boxIndex(t, g, "db-main-1")
	if iops, mbs := g.ioRates(db); iops != 3000 || mbs != 125 {
		t.Fatalf("the default cloud size's rates %v IOPS, %v MB/s; want 3000 and 125", iops, mbs)
	}
	step(t, g, 1)
	o, _ := classAt(t, g, 2, 0, "db-main-1")
	if o.Arrivals <= 0 {
		t.Fatal("no hotel calls reach the database")
	}
	d := o.IOUtilisation / o.Arrivals
	if math.Abs(d-409.6) > 1e-6 || d < 6.5*60 || d > 7.5*60 {
		t.Errorf("a 50 GB read holds the disk %v s; want 409.6 s, about seven minutes", d)
	}

	base := fixtureGame(t, sixBoxes)
	heavy := fixtureGame(t, sixBoxes, hotelWrite, "{box: db-main-1, cpu_ms: 2, io_ops: 100, io_kb: 1024}")
	step(t, base, 1)
	step(t, heavy, 1)
	calm, _ := classAt(t, base, 1, 0, "db-main-1")
	busy, _ := classAt(t, heavy, 1, 0, "db-main-1")
	if !(busy.IOWait > calm.IOWait && busy.Response-calm.Response > busy.IOWait-calm.IOWait-1e-12) {
		t.Errorf("the cafes' query: I/O wait %v → %v, response %v → %v; want both to rise with the heavy reader", calm.IOWait, busy.IOWait, calm.Response, busy.Response)
	}
	if busy.Busy >= 1 || busy.IOUtilisation <= calm.IOUtilisation {
		t.Errorf("busy %v, I/O utilisation %v → %v: want the disk, not the processor, to carry the load", busy.Busy, calm.IOUtilisation, busy.IOUtilisation)
	}
}

// A database whose data fills its disk rejects its writes from the next
// tick and serves its reads, up; its gauge reads 100 and its data never
// passes its disk.
//
// @test-link [[rule_disk_full_rejects_writes]]
// @test-link [[rule_disk_gauge_host_metric]]
// @test-link [[specification_state_data_section]]
func TestFullDiskRejectsWritesServesReads(t *testing.T) {
	g := fixtureGame(t, sixBoxes, "data: {id: main, gb: 50}", "data: {id: main, gb: 99.5}",
		hotelWrite, "{box: db-main-1, cpu_ms: 2, writes_kb: 1048576}")
	db := boxIndex(t, g, "db-main-1")
	if v := valueOf(t, g, "db-main-1.disk"); v.Data {
		t.Errorf("the disk gauge before the first minute: %+v, want no data", v)
	}
	runTo(t, g, tickOf(t, g, "2027-01-04T14:00:00Z"))
	if got := g.disk.DataGB(0); got != 100 {
		t.Fatalf("the data after the hotels' writes: %v GB, want capped at the disk's 100", got)
	}
	if v := valueOf(t, g, "db-main-1.disk"); !v.Data || v.Int != 100 {
		t.Errorf("the disk gauge %+v; want 100", v)
	}
	step(t, g, 1)
	w, hotels := classAt(t, g, 2, 0, "db-main-1")
	r, _ := classAt(t, g, 1, 0, "db-main-1")
	switch {
	case g.fleet.State(db) != registry.BoxUp:
		t.Errorf("the full database is %v; want up", g.fleet.State(db))
	case w.Arrivals <= 0 || w.Admitted != 0 || hotels.PAdmit != 0:
		t.Errorf("the write: %v offered, %v admitted, journey admitted %v; want every write rejected", w.Arrivals, w.Admitted, hotels.PAdmit)
	case r.Arrivals <= 0 || r.Admitted <= 0:
		t.Errorf("the read: %v offered, %v admitted; want it served", r.Arrivals, r.Admitted)
	}
	step(t, g, 120)
	if g.disk.DataGB(0) > 100 {
		t.Errorf("the data %v GB passed its 100 GB disk", g.disk.DataGB(0))
	}
}

// Data grows by its writes at the minute's end; saved mid-minute with its
// writes and its I/O backlogs, it resumes as the uninterrupted game does.
//
// @test-link [[specification_state_data_section]]
// @test-link [[specification_state_io_backlog_section]]
// @test-link [[specification_sim_disks]]
func TestDataAndIOBacklogResumeAcrossASave(t *testing.T) {
	g := fixtureGame(t, sixBoxes, hotelWrite, "{box: db-main-1, cpu_ms: 2, writes_kb: 64, io_ops: 1600, io_kb: 1024}")
	if !slices.Contains(g.optional, ioBacklogSection) || !slices.Contains(g.optional, dataSection) {
		t.Fatal("the six-box game lacks the io_backlog or data section")
	}
	step(t, g, 90)
	if g.disk.WritesKB(0) <= 0 || g.disk.DataGB(0) <= 50 {
		t.Fatalf("after 90 s: %v GB and %v KB written this minute; want both grown", g.disk.DataGB(0), g.disk.WritesKB(0))
	}
	if g.disk.IOBacklog(boxIndex(t, g, "db-main-1")) <= 0 {
		t.Fatal("the main database's I/O queue holds no backlog")
	}
	r := restored(t, g)
	step(t, g, 100)
	step(t, r, 100)
	if r.Hash() != g.Hash() || r.disk.DataGB(0) != g.disk.DataGB(0) {
		t.Errorf("the restored game differs after 100 ticks: %v GB against %v", r.disk.DataGB(0), g.disk.DataGB(0))
	}
}

// A scenario with no I/O, data or object storage has neither section, and
// its games keep their bytes.
//
// @test-link [[specification_state_io_backlog_section]]
// @test-link [[specification_state_data_section]]
// @test-link [[rule_more_boxes_changes_nothing_for_old_games]]
func TestNoDiskNoSections(t *testing.T) {
	g := newHardwareGame(t, Options{})
	if slices.Contains(g.optional, ioBacklogSection) || slices.Contains(g.optional, dataSection) {
		t.Error("first-server-hardware has a disk section")
	}
	if _, ok := g.Lookup("db.disk"); ok {
		t.Error("a database without data has a disk gauge")
	}
}

// A step's mem_mb alone drives its box out of memory.
//
// @test-link [[rule_step_memory_cost]]
// @test-link [[rule_out_of_memory_kill]]
func TestHeavyMemoryKillsTheBox(t *testing.T) {
	for _, c := range []struct {
		step   string
		killed bool
	}{{"{box: service-a-1, cpu_ms: 50}", false}, {"{box: service-a-1, cpu_ms: 50, mem_mb: 20000}", true}} {
		g := fixtureGame(t, sixBoxes, "{box: service-a-1, cpu_ms: 5, mem_mb: 4}", c.step)
		a := boxIndex(t, g, "service-a-1")
		runTo(t, g, tickOf(t, g, "2027-01-04T09:00:00Z"))
		killed := false
		for n := 0; n < 120 && !killed; n++ {
			step(t, g, 1)
			killed = g.fleet.State(a) == registry.BoxRestarting
		}
		if killed != c.killed {
			t.Errorf("%s: service-a-1 killed %v; want %v", c.step, killed, c.killed)
		}
	}
}

// The NAS game: first-server-hardware with an object storage box in its
// enclosure on the office, storing a file per request.
func nasGame(t *testing.T, edits ...string) *Game {
	t.Helper()
	return newHardwareGame(t, Options{}, append([]string{
		"    - {use: psu-550w}\n", "    - {use: psu-550w}\n    - {use: nas-2bay}\n",
		"    - {id: db-1,    for: database", "    - {id: nas-1, for: object_storage, price_gb_month: \"0.023\"}\n    - {id: db-1,    for: database",
		"    - {from: app, to: db}\n", "    - {from: app, to: db}\n    - {from: app, to: nas}\n",
		`    - {id: db,  kind: database, label: "Database",   size: db-1}` + "\n",
		`    - {id: db,  kind: database, label: "Database",   size: db-1}` + "\n" + `    - id: nas
      kind: object_storage
      label: "NAS"
      size: nas-1
      site: office
      hardware:
        array:
          level: raid1
          disks:
            - {id: n1, model: hdd-4tb-nas}
            - {id: n2, model: hdd-4tb-nas}
        psus: [{id: np1, model: psu-550w}]
        enclosure: {id: e1, model: nas-2bay}
`,
		"{box: db, cpu_ms: 4, calls: 3}]", "{box: db, cpu_ms: 4, calls: 3}, {box: nas, from: app, io_ops: 2}]",
		"actions: [restart]", "actions: [restart, order_part, install_part]",
	}, edits...)...)
}

// A NAS's rates are its disks' that serve reads, halved while its array
// rebuilds; its capacity its array's; its calls wait 1 ms first-byte
// latency by default, a cloud one's 20 ms.
//
// @test-link [[rule_object_storage_kind]]
// @test-link [[rule_disk_io_is_a_queue]]
// @test-link [[specification_flow_object_storage_response]]
func TestNASRatesCapacityAndLatency(t *testing.T) {
	g := nasGame(t)
	nas := boxIndex(t, g, "nas")
	if iops, mbs := g.ioRates(nas); iops != 120 || mbs != 360 {
		t.Errorf("the NAS's rates %v IOPS, %v MB/s; want two hdd-4tb-nas: 120 and 360", iops, mbs)
	}
	if c, ok := g.capacityGB(nas); !ok || c != 4000 {
		t.Errorf("the NAS's capacity %v (%v); want its mirror's 4000 GB", c, ok)
	}
	if !g.disk.Observable(nas) {
		t.Error("the NAS has no disk gauge")
	}
	runTo(t, g, tickOf(t, g, "2027-01-04T09:00:00Z"))
	o, _ := classAt(t, g, 0, 0, "nas")
	if got := o.Response - o.IOWait - 2*max(1.0/120, 16.0/(1024*360)); math.Abs(got-0.001) > 1e-9 {
		t.Errorf("a NAS call's first-byte latency %v s; want 1 ms", got)
	}

	g.forceWorkKind(nas, workRebuild)
	if iops, mbs := g.ioRates(nas); iops != 60 || mbs != 180 {
		t.Errorf("the rebuilding NAS's rates %v IOPS, %v MB/s; want half: 60 and 180", iops, mbs)
	}

	cloud := fixtureGame(t, sixBoxes,
		"    - {id: db-1, for: database", "    - {id: obj-1, for: object_storage, price_gb_month: \"0.023\"}\n    - {id: db-1, for: database",
		"data: {id: accounts, gb: 2}}", "data: {id: accounts, gb: 2}}\n    - {id: assets-1, kind: object_storage, label: \"Files\", size: obj-1}",
		"    - {from: api-gateway-1, to: db-auth-1}", "    - {from: api-gateway-1, to: db-auth-1}\n    - {from: api-gateway-1, to: assets-1}",
		"{box: db-auth-1, cpu_ms: 1, io_ops: 2}", "{box: db-auth-1, cpu_ms: 1, io_ops: 2}\n              - {box: assets-1, io_ops: 1, from: api-gateway-1}",
		"    db-auth-1: [db-1]", "    db-auth-1: [db-1]\n    assets-1: [obj-1]")
	runTo(t, cloud, tickOf(t, cloud, "2027-01-04T09:00:00Z"))
	c, _ := classAt(t, cloud, 0, 0, "assets-1")
	if got := c.Response - c.IOWait - max(1.0/5500, 16.0/(1024*1000)); math.Abs(got-0.020) > 1e-9 {
		t.Errorf("a cloud object storage call's first-byte latency %v s; want 20 ms", got)
	}
}

// An enclosure is ordered or installed only for an object storage box on a
// site that has none: never for another box, nor for a NAS in one.
//
// @test-link [[specification_part_kind_enclosure]]
func TestEnclosureOnlyForAHousedBoxWithoutOne(t *testing.T) {
	g := nasGame(t)
	app, nas := boxIndex(t, g, "app"), boxIndex(t, g, "nas")
	if g.Free(registry.TargetBox, app, kindEnclosure) != 0 || g.Free(registry.TargetBox, nas, kindEnclosure) != 0 {
		t.Error("an enclosure fits the server or the NAS that has one")
	}
	if g.Holds(0, "nas-2bay") {
		t.Error("the office may hold an enclosure though no box there lacks one")
	}
	for _, name := range []string{"order_part", "install_part"} {
		e, err := g.set.Actions.Lookup(name)
		if err != nil {
			t.Fatal(err)
		}
		ma := e.Impl.(registry.ModelAction)
		for _, target := range []struct {
			kind registry.TargetKind
			at   int
		}{{registry.TargetSite, 0}, {registry.TargetBox, app}, {registry.TargetBox, nas}} {
			if !slices.Contains(ma.Targets(), target.kind) {
				continue
			}
			for _, c := range ma.ModelChoices(g, target.kind, target.at) {
				if c.Model == "nas-2bay" {
					t.Errorf("%s offers the enclosure on %v %d", name, target.kind, target.at)
				}
			}
		}
	}
	// Without its enclosure, the NAS takes one, and the office may hold it.
	e1, _ := g.hardware.Parts().Index("e1")
	g.forcePartAt(e1, app)
	if g.Free(registry.TargetBox, nas, kindEnclosure) != 1 || !g.Holds(0, "nas-2bay") {
		t.Error("a NAS without its enclosure takes none")
	}
}

// Cloud object storage's month is billed on the 1st: the stored GB summed
// at each day's end over the month's days, times its price per GB-month,
// with the hosting; saved before the 1st, it books the same line.
//
// @test-link [[rule_cloud_storage_billing]]
// @test-link [[specification_state_data_section]]
func TestObjectStorageBilledOnTheFirst(t *testing.T) {
	g := fixtureGame(t, sixBoxes,
		`start: "2027-01-04T00:00:00Z"`, `start: "2027-01-29T00:00:00Z"`, `end:   "2027-01-18T00:00:00Z"`, `end:   "2027-02-03T00:00:00Z"`,
		"    - {id: db-1, for: database", "    - {id: obj-1, for: object_storage, price_gb_month: \"0.023\"}\n    - {id: db-1, for: database",
		"data: {id: accounts, gb: 2}}", "data: {id: accounts, gb: 2}}\n    - {id: assets-1, kind: object_storage, label: \"Files\", size: obj-1}",
		"    db-auth-1: [db-1]", "    db-auth-1: [db-1]\n    assets-1: [obj-1]")
	if !slices.Contains(g.optional, dataSection) || g.disk.CloudCount() != 1 {
		t.Fatal("the cloud object storage box has no month in the data section")
	}
	assets := boxIndex(t, g, "assets-1")
	g.forceStored(assets, 10)
	first := tickOf(t, g, "2027-02-01T00:00:00Z")
	runTo(t, g, first-3600)
	r := restored(t, g)
	r.forceStored(assets, 10)
	var lines []ledger.Entry
	for _, x := range []*Game{g, r} {
		runTo(t, x, first+1)
		var got []ledger.Entry
		for _, e := range x.books.Ledger().Journal().Entries(0) {
			if e.Kind == ledger.KindStorage {
				got = append(got, e)
			}
		}
		want := -money.Amount(math.Floor(30.0 / 31 * 23_000)) // three days of 10 GB over January's 31
		if len(got) != 1 || got[0].Tick != first || got[0].Subject != "assets-1" || got[0].Amount != want {
			t.Fatalf("storage lines %+v; want one on the 1st for assets-1 of %s", got, want.Display())
		}
		lines = append(lines, got[0])
		if gbDays, _ := x.disk.GBDaysOf(assets); gbDays != 0 {
			t.Errorf("the month's GB-days after the 1st: %v; want 0", gbDays)
		}
	}
	if lines[0] != lines[1] {
		t.Errorf("the restored game's line %+v differs from %+v", lines[1], lines[0])
	}
}
