package site

import (
	"fmt"
	"slices"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/codec"
)

// ArrayState is a box's array state (MS v0.4 §8.3), given back by the
// state, never encoded.
// @spec-link [[rule_array_levels_and_states]]
type ArrayState string

// The array states this change gives back; rebuilding is the rebuild's own.
const (
	ArrayOK       ArrayState = "ok"
	ArrayDegraded ArrayState = "degraded"
	ArrayLost     ArrayState = "lost"
)

// hwArray is a site box's disk array: its level, whether each member is in
// sync, and whether it is lost.
type hwArray struct {
	level  registry.ArrayLevel
	inSync []bool
	// lost is set when its members out of service exceed its tolerance,
	// and kept through swaps until a reinstall clears it.
	lost bool
}

// Arrays are the site boxes' disk arrays (specification_hardware_state_section):
// their level, which members are in sync and whether they are lost, and what
// they give: their state, rates and capacity. The members are parts: it
// reads the parts and the shop.
// @spec-link [[specification_sim_site_front]]
type Arrays struct {
	parts *Parts
	shop  *Shop
	// all are the arrays, by their box's index; a box with no site has an
	// empty one.
	all []hwArray
}

// newArrays makes the arrays, reading the parts and the shop.
// @spec-link [[specification_sim_site_front]]
func newArrays(parts *Parts, shop *Shop) *Arrays { return &Arrays{parts: parts, shop: shop} }

// build makes each site box's array at its level, its members in sync.
func (r *Arrays) build(boxes []scenario.Box, levels *registry.Registry[registry.ArrayLevel]) error {
	r.all = make([]hwArray, len(boxes))
	for i, b := range boxes {
		if b.Hardware == nil {
			continue
		}
		level, err := levels.Lookup(b.Hardware.Array.Level)
		if err != nil {
			return fmt.Errorf("sim: box %s: %w", b.ID, err)
		}
		r.all[i] = hwArray{level: level.Impl, inSync: slices.Repeat([]bool{true}, len(r.parts.disksOf(i)))}
	}
	return nil
}

// outOfService counts the members of box i's array that hold no data:
// failed, or swapped in and not yet rebuilt.
func (r *Arrays) outOfService(i int) int {
	n := 0
	for k, d := range r.parts.disksOf(i) {
		if r.parts.Failed(d) || !r.all[i].inSync[k] {
			n++
		}
	}
	return n
}

// tolerates tells how many members of box i's array it may lose.
func (r *Arrays) tolerates(i int) int {
	return r.all[i].level.Tolerates(len(r.parts.disksOf(i)))
}

// state is box i's array state, empty for a box with no site.
// @spec-link [[rule_array_levels_and_states]]
func (r *Arrays) state(i int) ArrayState {
	if !r.parts.SiteBox(i) {
		return ""
	}
	switch {
	case r.all[i].lost:
		return ArrayLost
	case r.outOfService(i) > 0:
		return ArrayDegraded
	}
	return ArrayOK
}

// ArrayLost tells whether site box i's array is lost; false for any other
// box.
func (r *Arrays) ArrayLost(i int) bool { return r.parts.SiteBox(i) && r.all[i].lost }

// ArrayHasFailedDisk tells whether site box i's array has a failed disk.
func (r *Arrays) ArrayHasFailedDisk(i int) bool {
	return slices.ContainsFunc(r.parts.disksOf(i), r.parts.Failed)
}

// partFailed follows part i's failure: a disk that takes the array's
// members out of service beyond its tolerance loses the array. It reports
// whether the data is lost now, not already.
// @spec-link [[rule_array_levels_and_states]]
func (r *Arrays) partFailed(i int) (lost bool) {
	if r.parts.Kind(i) != KindDisk {
		return false
	}
	box := r.parts.At(i)
	if r.outOfService(box) > r.tolerates(box) {
		lost = !r.all[box].lost
		r.all[box].lost = true
	}
	return lost
}

// awaitsSync tells whether part i is a disk swapped in its array and not in
// sync yet: one a rebuild copies onto.
func (r *Arrays) awaitsSync(i int) bool {
	if r.parts.Kind(i) != KindDisk {
		return false
	}
	box := r.parts.At(i)
	k := slices.Index(r.parts.disksOf(box), i)
	return k >= 0 && !r.all[box].inSync[k]
}

// ReplacePart puts a new part of model in part i's slot (Parts.replace): a
// disk swapped in is not in sync.
func (r *Arrays) ReplacePart(i int, model string, t int64, swap bool) {
	r.parts.replace(i, model, t, swap)
	if r.parts.Kind(i) != KindDisk {
		return
	}
	box := r.parts.At(i)
	for k, d := range r.parts.disksOf(box) {
		if d == i {
			r.all[box].inSync[k] = false
		}
	}
}

// ArrayCapacityGB is site box i's array's usable capacity: its disks that
// hold data, at its smallest disk's capacity.
func (r *Arrays) ArrayCapacityGB(i int) float64 {
	disks := r.parts.disksOf(i)
	n := len(disks)
	smallest := int64(-1)
	for _, d := range disks {
		if disk := r.shop.model(r.parts.ModelOf(d)).Disk; disk != nil && (smallest < 0 || disk.CapacityGB < smallest) {
			smallest = disk.CapacityGB
		}
	}
	return float64(int64(n-r.all[i].level.Tolerates(n)) * max(smallest, 0))
}

// rates sums site box i's array's disk models' rates over the disks that
// serve reads, or over every disk when serving is false.
func (r *Arrays) rates(i int, serving bool) (iops, mbs float64) {
	for k, d := range r.parts.disksOf(i) {
		disk := r.shop.model(r.parts.ModelOf(d)).Disk
		if disk == nil || (serving && (r.parts.Failed(d) || !r.all[i].inSync[k])) {
			continue
		}
		iops += float64(disk.IOPS)
		mbs += float64(disk.MBs)
	}
	return iops, mbs
}

// scan tells whether site box i's array has a failed member and a replaced
// member out of sync.
func (r *Arrays) scan(i int) (failed, waiting bool) {
	for k, d := range r.parts.disksOf(i) {
		switch {
		case r.parts.Failed(d):
			failed = true
		case !r.all[i].inSync[k]:
			waiting = true
		}
	}
	return failed, waiting
}

// rebuildable tells whether site box i's array can be rebuilt: not lost, a
// replaced member waiting for its copy.
func (r *Arrays) rebuildable(i int) bool {
	_, waiting := r.scan(i)
	return waiting && !r.all[i].lost
}

// rebuildPlan reads site box i's array for a rebuild: how long the slowest
// replaced member takes to rebuild, the gigabytes the level reads from the
// members in sync and the lowest URE class among them, −1 for none.
func (r *Arrays) rebuildPlan(i int) (dur, gb, k int64) {
	k = -1
	reads := r.all[i].level.Reads(len(r.parts.disksOf(i)))
	for n, d := range r.parts.disksOf(i) {
		disk := r.shop.model(r.parts.ModelOf(d)).Disk
		switch {
		case r.parts.Failed(d):
		case !r.all[i].inSync[n]:
			dur = max(dur, RebuildSeconds(disk.CapacityGB, disk.RebuildMBs))
		case reads > 0:
			reads--
			gb += disk.CapacityGB
			if k < 0 || disk.UREClass < k {
				k = disk.UREClass
			}
		}
	}
	return dur, gb, k
}

// syncWorking puts every working member of site box i's array in sync: a
// rebuild's end.
func (r *Arrays) syncWorking(i int) {
	for k, d := range r.parts.disksOf(i) {
		if !r.parts.Failed(d) {
			r.all[i].inSync[k] = true
		}
	}
}

// loseArray marks site box i's array lost: a rebuild failed on a read error.
func (r *Arrays) loseArray(i int) { r.all[i].lost = true }

// RemakeArray applies a reinstall's effects to site box i's array: every
// member in sync, its loss recomputed, lost again when a member failed
// beyond its tolerance. An image restore's end applies it too.
//
// @spec-link [[specification_sim_recovery_record]]
func (r *Arrays) RemakeArray(i int) {
	for k := range r.all[i].inSync {
		r.all[i].inSync[k] = true
	}
	r.all[i].lost = r.outOfService(i) > r.tolerates(i)
}

// encode writes, per site box, in scenario order, whether its array is lost
// and per disk whether it is in sync.
// @spec-link [[specification_hardware_state_section]]
func (r *Arrays) encode(e *codec.Encoder) {
	for i := range r.all {
		if !r.parts.SiteBox(i) {
			continue
		}
		e.Bool(r.all[i].lost)
		for _, in := range r.all[i].inSync {
			e.Bool(in)
		}
	}
}

// decode reads each array's lost flag and its disks' sync flags, refusing
// an array beyond its tolerance that is not lost.
// @spec-link [[specification_hardware_state_section]]
func (r *Arrays) decode(d *codec.Decoder) {
	for i := range r.all {
		if !r.parts.SiteBox(i) {
			continue
		}
		a := &r.all[i]
		a.lost = d.Bool()
		for j := range a.inSync {
			a.inSync[j] = d.Bool()
		}
		if d.Err() == nil && !a.lost && r.outOfService(i) > r.tolerates(i) {
			d.Fail("an array beyond its tolerance and not lost")
		}
	}
}
