package sim

// The boxes' disks (MS v0.5 §11): each I/O box's queue backlog carried
// between ticks, the I/O capacity from a size or an array, the data a box
// holds growing by its writes and capped at its disk, the disk gauge, and
// cloud object storage's stored GB-days billed on the 1st.
//
// @spec-link [[specification_sim_disks]]
// @spec-link [[rule_disk_io_is_a_queue]]
// @spec-link [[rule_disk_full_rejects_writes]]
// @spec-link [[rule_disk_gauge_host_metric]]
// @spec-link [[rule_object_storage_kind]]
// @spec-link [[rule_cloud_storage_billing]]
// @spec-link [[rule_step_memory_cost]]
// @spec-link [[specification_state_io_backlog_section]]
// @spec-link [[specification_state_data_section]]
// @spec-link [[specification_scenario_box_data]]

import (
	"math"
	"slices"

	"github.com/kluthen/arch_gm/internal/sim/site"

	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
)

// kbPerGB converts the writes, in KB, to the data's size, in GB.
const kbPerGB = 1024 * 1024

// disks says what each box's disk holds, how fast it is and how full
// (specification_sim_disks). It owns the data's sizes, the I/O queues, the
// stored totals, the writes the flow's input carries and object storage's
// month; every write to them goes through its commands. It holds, from
// build, the boxes and the site hardware, which it reads; nothing below
// calls it. ioBox, dataAt and clouds are fixed by the scenario; writes by the
// flow's layout.
type disks struct {
	// backups tells that a backup can run: the scenario declares policies
	// or makes a policy action available or unlockable.
	backups bool
	// ioBox tells, per box, that it carries an I/O class: its kind has
	// I/O and a step of the scenario with io_ops calls it, or, when a
	// backup can run, any box whose kind has I/O. ioBacklog is its I/O
	// queue's backlog after the last tick, 0 at any other box.
	ioBox     []bool
	ioBacklog []float64
	// data is the data the boxes declare, in the boxes' order; dataAt is
	// each box's data's index, −1 for none.
	data   []dataState
	dataAt []int
	// clouds are the cloud object storage boxes, in scenario order;
	// gbDays each one's stored GB-days of the month so far.
	clouds []int
	gbDays []float64
	// stored is what each box holds beside its own data: the copies kept
	// there, in GB. No copy is kept before the durability's runs keep one.
	stored []float64
	// writes are the classes of the flow's input that write, rebuilt with
	// the layout; writeBox tells, per box, that one of them is its.
	writes   []writeRef
	writeBox []bool

	boxes *boxes.Fleet
	site  *site.Hardware
}

// dataState is one data: its id, its box, its size in GB at the end of
// the last minute, and the KB written to it in the minute under way. Its
// losses are durability's (dataLoss).
type dataState struct {
	id       string
	box      int
	gb       float64
	writesKB float64
}

// writeRef is a class of the flow's input that writes: its journey's and
// step's index, its box and the KB each admitted call adds.
type writeRef struct {
	j, k int
	box  int
	kb   float64
}

// build fixes the I/O boxes, the data and the cloud object storage boxes
// from the scenario; backups tells that a backup can run.
func (d *disks) build(boxes *boxes.Fleet, site *site.Hardware, sc *scenario.Scenario, backups bool) {
	d.boxes, d.site = boxes, site
	n := boxes.Count()
	d.ioBox, d.ioBacklog, d.dataAt, d.stored = make([]bool, n), make([]float64, n), make([]int, n), make([]float64, n)
	d.writeBox = make([]bool, n)
	d.backups = backups
	for i := range n {
		d.ioBox[i] = d.backups && boxes.Profile(i).IO
	}
	for _, tree := range sc.CallTrees() {
		for _, st := range tree {
			if b, ok := boxes.Index(st.Box); ok && st.IOOps > 0 && boxes.Profile(b).IO {
				d.ioBox[b] = true
			}
		}
	}
	for i, b := range sc.Architecture.Boxes {
		d.dataAt[i] = -1
		if b.Data != nil {
			d.dataAt[i] = len(d.data)
			d.data = append(d.data, dataState{id: b.Data.ID, box: i, gb: b.Data.GB})
		}
		if site.Place(i) == outside && boxes.Stores(i) {
			d.clouds = append(d.clouds, i)
		}
	}
	d.gbDays = make([]float64, len(d.clouds))
}

// The commands: every write to the disks' state.

// resetStored empties every box's stored total, before the recomputation
// adds each holder's bytes.
func (d *disks) resetStored() { clear(d.stored) }

// addStored adds gb to what box i holds beside its own data.
func (d *disks) addStored(i int, gb float64) { d.stored[i] += gb }

// keepIO keeps box i's I/O backlog after the tick's flow: its queue's
// when it serves and carries an I/O class, else none.
func (d *disks) keepIO(i int, o *flow.BoxOutput) {
	if d.ioBox[i] && o.Serves {
		d.ioBacklog[i] = o.IOBacklog
		return
	}
	d.ioBacklog[i] = 0
}

// dropIO drops box i's I/O backlog with its processor's, when it changes
// state.
func (d *disks) dropIO(i int) { d.ioBacklog[i] = 0 }

// resetWrites empties the flow plan's list of the classes that write.
func (d *disks) resetWrites() {
	d.writes = d.writes[:0]
	clear(d.writeBox)
}

// appendWrite adds the class at journey j's step k, at box i, adding kb KB
// per admitted call.
func (d *disks) appendWrite(j, k, box int, kb float64) {
	d.writes = append(d.writes, writeRef{j: j, k: k, box: box, kb: kb})
	d.writeBox[box] = true
}

// addWrites adds the tick's writes to the minute's: each writing class's
// admitted calls times its KB, at a box holding data. Elsewhere they are
// kept by nothing.
func (d *disks) addWrites(outs []flow.Output) {
	for _, w := range d.writes {
		if k := d.dataAt[w.box]; k >= 0 {
			d.data[k].writesKB += outs[w.j].Boxes[w.k].Admitted * w.kb
		}
	}
}

// growData applies the minute's writes at its end: each data grows by
// them, capped at its box's capacity less the copies kept there, a cap
// that stops its growth and never shrinks it below its size at the
// minute's start; the writes start again from 0.
func (d *disks) growData(t int64) error {
	for k := range d.data {
		x := &d.data[k]
		start := x.gb
		x.gb += x.writesKB / kbPerGB
		x.writesKB = 0
		if c, ok := d.capacityGB(x.box); ok {
			x.gb = min(x.gb, max(c-d.stored[x.box], start))
		}
		if !detmath.IsFinite(x.gb) {
			return detmath.CheckFinite(t, flow.Layer, "data "+x.id+" size", x.gb)
		}
	}
	return nil
}

// closeStorageDay adds, at each 00:00 UTC after the start (start is the
// game's first instant), the day just ended to each cloud object storage
// box's month: what it stores now, in GB.
func (d *disks) closeStorageDay(t, start int64) {
	if t <= 0 || (start+t)%secondsPerDay != 0 {
		return
	}
	for n, i := range d.clouds {
		d.gbDays[n] += d.usedGB(i)
	}
}

// setDataGB sets data k's size, a restored copy's.
func (d *disks) setDataGB(k int, gb float64) { d.data[k].gb = gb }

// storageBills are the month's storage lines, one per cloud object
// storage box in scenario order, its GB-days so far at its size's price;
// the month then starts again from 0.
func (d *disks) storageBills() []ledger.StorageBill {
	var out []ledger.StorageBill
	for n, i := range d.clouds {
		out = append(out, ledger.StorageBill{Subject: d.boxes.ID(i), GBDays: d.gbDays[n],
			PriceGBMonth: d.boxes.SizeOf(d.boxes.BilledSize(i)).PriceGBMonth})
		d.gbDays[n] = 0
	}
	return out
}

// The reads: answers, never fields.

// GBDaysOf is cloud object storage box i's stored GB-days of the month so
// far, and whether i is one.
func (d *disks) GBDaysOf(i int) (float64, bool) {
	for n, c := range d.clouds {
		if c == i {
			return d.gbDays[n], true
		}
	}
	return 0, false
}

// DataCount is the number of data.
func (d *disks) DataCount() int { return len(d.data) }

// DataID is data k's id.
func (d *disks) DataID(k int) string { return d.data[k].id }

// DataBox is the box data k is on.
func (d *disks) DataBox(k int) int { return d.data[k].box }

// DataGB is data k's size in GB at the end of the last minute.
func (d *disks) DataGB(k int) float64 { return d.data[k].gb }

// dataIndex is the index of the data of that id, −1 for none.
func (d *disks) dataIndex(id string) int {
	return slices.IndexFunc(d.data, func(x dataState) bool { return x.id == id })
}

// dataIndexOn is the index of the data of that id on box i, −1 for none.
func (d *disks) dataIndexOn(id string, i int) int {
	return slices.IndexFunc(d.data, func(x dataState) bool { return x.id == id && x.box == i })
}

// WritesKB is the KB written to data k in the minute under way.
func (d *disks) WritesKB(k int) float64 { return d.data[k].writesKB }

// dataOn is the index of the data box i holds, −1 for none.
func (d *disks) dataOn(i int) int { return d.dataAt[i] }

// StoredOn is what box i holds beside its own data, in GB.
func (d *disks) StoredOn(i int) float64 { return d.stored[i] }

// IOBacklog is box i's I/O queue's backlog after the last tick.
func (d *disks) IOBacklog(i int) float64 { return d.ioBacklog[i] }

// IOBox tells that box i carries an I/O class.
func (d *disks) IOBox(i int) bool { return d.ioBox[i] }

// CloudCount is the number of cloud object storage boxes.
func (d *disks) CloudCount() int { return len(d.clouds) }

// backupsCanRun tells that a backup can run.
func (d *disks) backupsCanRun() bool { return d.backups }

// input sets box i's disk figures in its flow box for the tick: its I/O
// capacity, its I/O backlog, whether its data fills its disk, and for
// object storage, its first-byte latency. A box no class of I/O calls has
// no I/O queue to size (the flow reads the capacity only for an I/O
// class), so it is given none; the fullness of its disk is read only for a
// box a write class calls, the one class it rejects.
func (d *disks) input(i int, fb *flow.Box) {
	prof := d.boxes.Profile(i)
	if !prof.IO {
		return
	}
	fb.DiskFull = d.writeBox[i] && d.full(i)
	if !d.ioBox[i] && prof.CPU {
		return
	}
	fb.IOPS, fb.MBps = d.ioRates(i)
	fb.IOBacklog = d.ioBacklog[i]
	if !prof.CPU {
		fb.ObjectStorage = true
		fb.Latency = d.boxes.BoxSpec(i).LatencyMs / 1000
	}
}

// ioRates is box i's I/O capacity for the tick: a cloud size's iops and
// mb_s; a site box's array's (arrayRates).
func (d *disks) ioRates(i int) (iops, mbs float64) {
	if !d.site.SiteBox(i) {
		z := d.boxes.CurrentSize(i)
		return float64(z.IOPS), float64(z.MBs)
	}
	return site.ArrayRates(d.site, i)
}

// capacityGB is box i's disk space in GB, and whether it is bounded: a
// site box's array's (arrayCapacityGB); a cloud database's
// size's disk; cloud object storage's is unbounded, as is a box with no
// disk space.
func (d *disks) capacityGB(i int) (float64, bool) {
	prof := d.boxes.Profile(i)
	switch {
	case !prof.Space:
		return 0, false
	case d.site.SiteBox(i):
		return site.ArrayCapacityGB(d.site, i), true
	case !prof.Data:
		return 0, false
	}
	return float64(d.boxes.CurrentSize(i).DiskGB), true
}

// usedGB is the disk box i uses: its data, and the copies kept there.
func (d *disks) usedGB(i int) float64 {
	used := d.stored[i]
	if k := d.dataAt[i]; k >= 0 {
		used += d.data[k].gb
	}
	return used
}

// full tells whether box i's disk is full: bounded, and its use at its
// capacity. Its write classes are then rejected; reads go on.
func (d *disks) full(i int) bool {
	c, ok := d.capacityGB(i)
	return ok && d.usedGB(i) >= c
}

// observable tells whether box i has a disk gauge: it holds data, is a
// NAS, whose array bounds what it stores, or is a database when a backup
// can run, since copies may be kept there.
func (d *disks) observable(i int) bool {
	return d.dataAt[i] >= 0 || (d.boxes.Stores(i) && d.site.SiteBox(i)) || (d.backups && d.boxes.Profile(i).Data)
}

// gauge is box i's disk gauge, as an integer percent of its capacity
// in use at the last minute's end, never above 100: no data when its basic
// metrics have none for that minute (the box down all of it).
func (d *disks) gauge(i int) Value {
	if r := d.boxes.Readings(i); len(r) == 0 || !r[0].Data {
		return Value{}
	}
	c, ok := d.capacityGB(i)
	if !ok || c <= 0 {
		return Value{}
	}
	return intValue(min(int64(math.Floor(d.usedGB(i)/c*100+0.5)), 100))
}

// ioBacklogSection is the I/O queues' optional state section
// (specification_state_io_backlog_section): each I/O box's backlog, in
// the boxes' order, present when a step of the scenario has io_ops or a
// backup can run.
var ioBacklogSection = &optionalSection{
	name:      "io_backlog",
	presentIn: func(g *Game) bool { return g.disk.backups },
	present: func(s *scenario.Scenario) bool {
		for _, tree := range s.CallTrees() {
			for _, st := range tree {
				if st.IOOps > 0 {
					return true
				}
			}
		}
		return false
	},
	encode: func(g *Game, e *encoder) {
		for i, io := range g.disk.ioBox {
			if io {
				e.Float(g.disk.ioBacklog[i])
			}
		}
	},
	decode: func(g *Game, d *decoder) {
		for i, io := range g.disk.ioBox {
			if !io {
				continue
			}
			v := d.Float()
			if d.Err() == nil && (!detmath.IsFinite(v) || v < 0 || v > float64(g.fleet.BoxSpec(i).MaxQueue)) {
				d.Fail("io_backlog: box %s: backlog %v outside [0, %d]", g.fleet.ID(i), v, g.fleet.BoxSpec(i).MaxQueue)
			}
			g.disk.ioBacklog[i] = v
		}
	},
}

// dataSection is the data's optional state section
// (specification_state_data_section): each data's size and its writes of
// the minute under way, then each cloud object storage box's GB-days of
// the month, present when a box declares data or object storage exists.
var dataSection = &optionalSection{
	name:    "data",
	present: func(*scenario.Scenario) bool { return false },
	presentIn: func(g *Game) bool {
		return len(g.disk.data) > 0 || len(g.disk.clouds) > 0 || g.fleet.AnyStores()
	},
	encode: func(g *Game, e *encoder) {
		for _, d := range g.disk.data {
			e.Float(d.gb)
			e.Float(d.writesKB)
		}
		for _, v := range g.disk.gbDays {
			e.Float(v)
		}
	},
	decode: func(g *Game, d *decoder) {
		check := func(what string, v float64) float64 {
			if d.Err() == nil && (!detmath.IsFinite(v) || v < 0) {
				d.Fail("data: %s %v: negative or not finite", what, v)
			}
			return v
		}
		for k := range g.disk.data {
			x := &g.disk.data[k]
			x.gb = check(x.id+"'s size", d.Float())
			x.writesKB = check(x.id+"'s writes", d.Float())
		}
		for n := range g.disk.gbDays {
			g.disk.gbDays[n] = check(g.fleet.ID(g.disk.clouds[n])+"'s GB-days", d.Float())
		}
	},
}
