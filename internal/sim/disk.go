package sim

// The boxes' disks (MS v0.5 §11): each I/O box's queue backlog carried
// between ticks, the I/O capacity from a size or an array, the data a box
// holds growing by its writes and capped at its disk, the disk gauge, and
// cloud object storage's stored GB-days billed on the 1st.
//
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

	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// kbPerGB converts the writes, in KB, to the data's size, in GB.
const kbPerGB = 1024 * 1024

// diskState is the boxes' disks. ioBox, dataAt and clouds are fixed by the
// scenario; writes by the flow's layout.
type diskState struct {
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
}

// dataState is one data: its id, its box, its size in GB at the end of
// the last minute, and the KB written to it in the minute under way.
type dataState struct {
	id       string
	box      int
	gb       float64
	writesKB float64
	// losses are the data's losses not yet restored, oldest first
	// (losses.go); rpoFailed and rtoFailed tell that a settled loss failed
	// its tier's objective.
	losses               []lossState
	rpoFailed, rtoFailed bool
}

// writeRef is a class of the flow's input that writes: its journey's and
// step's index, its box and the KB each admitted call adds.
type writeRef struct {
	j, k int
	box  int
	kb   float64
}

// stores tells whether box i holds copies rather than data of its own:
// object storage, disk space and no data (MS v0.5 §11.5).
func (g *Game) stores(i int) bool {
	p := g.fleet.boxes[i].prof
	return p.Space && !p.Data
}

// buildDisk fixes the I/O boxes, the data and the cloud object storage
// boxes from the scenario.
func (g *Game) buildDisk() {
	d := &g.disk
	n := len(g.fleet.boxes)
	d.ioBox, d.ioBacklog, d.dataAt, d.stored = make([]bool, n), make([]float64, n), make([]int, n), make([]float64, n)
	d.writeBox = make([]bool, n)
	d.backups = len(g.sc.Policies) > 0 || g.policyActionReachable()
	for i := range g.fleet.boxes {
		d.ioBox[i] = d.backups && g.fleet.boxes[i].prof.IO
	}
	for _, tree := range g.sc.CallTrees() {
		for _, st := range tree {
			if b, ok := g.fleet.boxByID[st.Box]; ok && st.IOOps > 0 && g.fleet.boxes[b].prof.IO {
				d.ioBox[b] = true
			}
		}
	}
	for i, b := range g.sc.Architecture.Boxes {
		d.dataAt[i] = -1
		if b.Data != nil {
			d.dataAt[i] = len(d.data)
			d.data = append(d.data, dataState{id: b.Data.ID, box: i, gb: b.Data.GB})
		}
		if g.hardware.place(i) == outside && g.stores(i) {
			d.clouds = append(d.clouds, i)
		}
	}
	d.gbDays = make([]float64, len(d.clouds))
}

// stepCosts is p with its step's costs beyond CPU (MS v0.5 §11.2), for a
// journey's step and a workload's alike.
func stepCosts(p pathStep, st registry.JourneyStep) pathStep {
	p.ioOps, p.ioKB, p.memMB, p.ownMem, p.writesKB = st.IOOps, st.IOKB, st.MemMB, st.OwnMem, st.WritesKB
	return p
}

// class is a path step's flow class at its place n on the path.
func (g *Game) class(st pathStep, n int) flow.Class {
	c := flow.Class{Box: g.inBox[st.box], CPU: st.cpu, Calls: st.calls, Back: st.back,
		IOOps: st.ioOps, IOKB: st.ioKB, Writes: st.writesKB > 0}
	if st.ownMem {
		c.MemMB = st.memMB
	}
	if st.caller >= 0 && st.caller != n-1 {
		c.Caller = st.caller + 1
	}
	return c
}

// diskInput sets box i's disk figures in its flow box for the tick: its
// I/O capacity, its I/O backlog, whether its data fills its disk, and for
// object storage, its first-byte latency. A box no class of I/O calls has
// no I/O queue to size (the flow reads the capacity only for an I/O
// class), so it is given none; the fullness of its disk is read only for a
// box a write class calls, the one class it rejects.
func (g *Game) diskInput(i int, fb *flow.Box) {
	bx := &g.fleet.boxes[i]
	if !bx.prof.IO {
		return
	}
	fb.DiskFull = g.disk.writeBox[i] && g.diskFull(i)
	if !g.disk.ioBox[i] && bx.prof.CPU {
		return
	}
	fb.IOPS, fb.MBps = g.ioRates(i)
	fb.IOBacklog = g.disk.ioBacklog[i]
	if !bx.prof.CPU {
		fb.ObjectStorage = true
		fb.Latency = bx.spec.LatencyMs / 1000
	}
}

// ioRates is box i's I/O capacity for the tick: a cloud size's iops and
// mb_s; a site box's array's, its disk models' rates summed over the disks
// that serve reads (every disk when none does: the box then serves
// nothing), the parity write penalty ignored, halved while it rebuilds.
func (g *Game) ioRates(i int) (iops, mbs float64) {
	if !g.SiteBox(i) {
		z := g.fleet.sizeOf(g.fleet.boxes[i].size)
		return float64(z.IOPS), float64(z.MBs)
	}
	hw := g.hardware.hw
	a := &hw.arrays[hw.array[i]]
	sum := func(serving bool) {
		for k, d := range a.disks {
			p := &hw.parts[d]
			disk := hw.models[p.model].Disk
			if disk == nil || (serving && (p.failed || !a.inSync[k])) {
				continue
			}
			iops += float64(disk.IOPS)
			mbs += float64(disk.MBs)
		}
	}
	if sum(true); iops == 0 || mbs == 0 {
		iops, mbs = 0, 0
		sum(false)
	}
	if g.ArrayState(i) == ArrayRebuilding {
		iops, mbs = iops/2, mbs/2
	}
	return iops, mbs
}

// capacityGB is box i's disk space in GB, and whether it is bounded: a
// site box's array's (its disks that hold data, at its smallest disk's
// capacity); a cloud database's size's disk; cloud object storage's is
// unbounded, as is a box with no disk space.
func (g *Game) capacityGB(i int) (float64, bool) {
	bx := &g.fleet.boxes[i]
	switch {
	case !bx.prof.Space:
		return 0, false
	case g.SiteBox(i):
		hw := g.hardware.hw
		a := &hw.arrays[hw.array[i]]
		n := len(a.disks)
		smallest := int64(-1)
		for _, d := range a.disks {
			if disk := hw.models[hw.parts[d].model].Disk; disk != nil && (smallest < 0 || disk.CapacityGB < smallest) {
				smallest = disk.CapacityGB
			}
		}
		return float64(int64(n-a.level.Tolerates(n)) * max(smallest, 0)), true
	case !bx.prof.Data:
		return 0, false
	}
	return float64(g.fleet.sizeOf(bx.size).DiskGB), true
}

// usedGB is the disk box i uses: its data, and the copies kept there.
func (g *Game) usedGB(i int) float64 {
	used := g.disk.stored[i]
	if k := g.disk.dataAt[i]; k >= 0 {
		used += g.disk.data[k].gb
	}
	return used
}

// diskFull tells whether box i's disk is full: bounded, and its use at its
// capacity. Its write classes are then rejected; reads go on.
func (g *Game) diskFull(i int) bool {
	c, ok := g.capacityGB(i)
	return ok && g.usedGB(i) >= c
}

// keepIO keeps box i's I/O backlog after the tick's flow: its queue's
// when it serves and carries an I/O class, else none.
func (g *Game) keepIO(i int, o *flow.BoxOutput) {
	if g.disk.ioBox[i] && o.Serves {
		g.disk.ioBacklog[i] = o.IOBacklog
		return
	}
	g.disk.ioBacklog[i] = 0
}

// dropIO drops box i's I/O backlog with its processor's, when it changes
// state.
func (g *Game) dropIO(i int) { g.disk.ioBacklog[i] = 0 }

// addWrites adds the tick's writes to the minute's: each writing class's
// admitted calls times its KB, at a box holding data. Elsewhere they are
// kept by nothing.
func (g *Game) addWrites() {
	for _, w := range g.disk.writes {
		if k := g.disk.dataAt[w.box]; k >= 0 {
			g.disk.data[k].writesKB += g.outs[w.j].Boxes[w.k].Admitted * w.kb
		}
	}
}

// growData applies the minute's writes at its end: each data grows by
// them, capped at its box's capacity less the copies kept there, a cap
// that stops its growth and never shrinks it below its size at the
// minute's start; the writes start again from 0.
func (g *Game) growData(t int64) error {
	for k := range g.disk.data {
		d := &g.disk.data[k]
		start := d.gb
		d.gb += d.writesKB / kbPerGB
		d.writesKB = 0
		if c, ok := g.capacityGB(d.box); ok {
			d.gb = min(d.gb, max(c-g.disk.stored[d.box], start))
		}
		if !detmath.IsFinite(d.gb) {
			return detmath.CheckFinite(t, flow.Layer, "data "+d.id+" size", d.gb)
		}
	}
	return nil
}

// storageDay adds, at each 00:00 UTC after the start, the day just ended
// to each cloud object storage box's month: what it stores now, in GB.
func (g *Game) storageDay(t int64) {
	if t <= 0 || (g.clock.Start()+t)%secondsPerDay != 0 {
		return
	}
	for n, i := range g.disk.clouds {
		g.disk.gbDays[n] += g.usedGB(i)
	}
}

// storageBills are the month's storage lines, one per cloud object
// storage box in scenario order, its GB-days so far at its size's price;
// the month then starts again from 0.
func (g *Game) storageBills() []ledger.StorageBill {
	var out []ledger.StorageBill
	for n, i := range g.disk.clouds {
		out = append(out, ledger.StorageBill{Subject: g.fleet.boxes[i].id, GBDays: g.disk.gbDays[n],
			PriceGBMonth: g.fleet.sizeOf(g.fleet.boxes[i].billed).PriceGBMonth})
		g.disk.gbDays[n] = 0
	}
	return out
}

// diskObservable tells whether box i has a disk gauge: it holds data, is a
// NAS, whose array bounds what it stores, or is a database when a backup
// can run, since copies may be kept there.
func (g *Game) diskObservable(i int) bool {
	return g.disk.dataAt[i] >= 0 || (g.stores(i) && g.SiteBox(i)) || (g.disk.backups && g.fleet.boxes[i].prof.Data)
}

// diskValue is box i's disk gauge, as an integer percent of its capacity
// in use at the last minute's end, never above 100: no data when its basic
// metrics have none for that minute (the box down all of it).
func (g *Game) diskValue(i int) Value {
	if len(g.fleet.boxes[i].readings) == 0 || !g.fleet.boxes[i].readings[0].Data {
		return Value{}
	}
	c, ok := g.capacityGB(i)
	if !ok || c <= 0 {
		return Value{}
	}
	return intValue(min(int64(math.Floor(g.usedGB(i)/c*100+0.5)), 100))
}

// The reads a refusing action makes (registry.StateView).

// BoxID is box i's id.
func (g *Game) BoxID(i int) string { return g.fleet.boxes[i].id }

// BoxIndex is the index of the box of that id.
func (g *Game) BoxIndex(id string) (int, bool) {
	i, ok := g.fleet.boxByID[id]
	return i, ok
}

// DataGB is the disk box i's data and the copies kept there use, in GB.
func (g *Game) DataGB(i int) float64 { return g.usedGB(i) }

// SizeDiskGB is the size's disk, in GB.
func (g *Game) SizeDiskGB(size string) int64 { return g.fleet.sizeOf(size).DiskGB }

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
			if d.Err() == nil && (!detmath.IsFinite(v) || v < 0 || v > float64(g.fleet.boxes[i].spec.MaxQueue)) {
				d.Fail("io_backlog: box %s: backlog %v outside [0, %d]", g.fleet.boxes[i].id, v, g.fleet.boxes[i].spec.MaxQueue)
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
		return len(g.disk.data) > 0 || len(g.disk.clouds) > 0 || g.anyStores()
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
			g.disk.gbDays[n] = check(g.fleet.boxes[g.disk.clouds[n]].id+"'s GB-days", d.Float())
		}
	},
}

// anyStores tells whether the game has an object storage box, on a site
// or not.
func (g *Game) anyStores() bool {
	for i := range g.fleet.boxes {
		if g.stores(i) {
			return true
		}
	}
	return false
}
