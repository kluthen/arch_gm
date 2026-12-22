package durability

// A policy's estimate (MS v0.5 §13.2): a projection from what the player
// can see, the data's size behind <box>.disk, the copies' past sizes, the
// sizes and line rates of the boxes involved; never a write rate, a copy's
// usability or another transfer's share of a line.
//
// @spec-link [[rule_estimate_reveals_nothing_hidden]]

import (
	"math"
	"slices"
	"time"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/disks"
	"github.com/kluthen/arch_gm/internal/sim/site"
)

// estimates project a policy's backups and restores from what the player
// can see (MS v0.5.2 §8: how long and how large a backup or restore would
// be), reading the policies' and copies' records and the disks, the boxes,
// the site hardware and the scenario.
type estimates struct {
	sc       *scenario.Scenario
	disk     *disks.Disks
	fleet    *boxes.Fleet
	hardware *site.Hardware
	policies *policyList
	copies   *copyList
}

// bind hands the estimates the records and the lower things they read.
func (es *estimates) bind(lo Lower, ps *policyList, cs *copyList) {
	*es = estimates{sc: lo.Scenario, disk: lo.Disk, fleet: lo.Fleet, hardware: lo.Hardware, policies: ps, copies: cs}
}

// The estimate's tuning (MS v0.5 §13–§15, §20).
const (
	// incrementalShareADay is an incremental's size until it has past
	// runs: 5% of the data a day.
	incrementalShareADay = 0.05
	// DumpReadMBs and DumpRestoreMBs are a dump's rates: 100 GB/h read,
	// 15 GB/h restored.
	DumpReadMBs    = 100 * 1024.0 / calendar.SecondsPerHour
	DumpRestoreMBs = 15 * 1024.0 / calendar.SecondsPerHour
	// cloudLineMbps is a cloud line's rate; defaultSwitchMbps a site's
	// line between two of its boxes without a switch model's.
	cloudLineMbps     = 1000
	defaultSwitchMbps = 1000
	// restoreStartUntested is the restore's fixed start from an untested
	// copy, whose asked rates are divided by untestedSlowdown; replayMBs
	// a point-in-time restore's replay rate; segmentSeconds a continuous
	// policy's log segment.
	restoreStartUntested = 45 * 60
	untestedSlowdown     = 1.5
	replayMBs            = 100
	segmentSeconds       = 60
	mbPerGB              = 1024
)

// Estimate is a policy's estimate, labelled a projection: per target, the
// copies kept and their space against its free space, the storage money
// and the egress; a run's size and its load at the source; the restore's
// duration from the latest copy; the worst-case RPO. A duration that
// cannot end (a rate of 0) is −1.
type Estimate struct {
	Projection bool
	Targets    []TargetEstimate
	// RunGB is what a run moves; SourceMBs the source disk's mb_s;
	// AskedMBs the rate the run asks of it; DiskSeconds the run's
	// duration at that rate.
	RunGB       float64
	SourceMBs   float64
	AskedMBs    float64
	DiskSeconds int64
	// RestoreSeconds is the restore from the latest copy at the first
	// target, untested, at today's rates with no other transfer running.
	RestoreSeconds  int64
	WorstRPOSeconds int64
}

// TargetEstimate is one target's lines: the copies kept under retention
// and their space; its free space now (Bounded false: no limit); the
// storage money a month on cloud object storage; the egress a run makes
// to it; the slowest line on the way (0 for none: a local copy) and the
// transfer's duration.
type TargetEstimate struct {
	Target         string
	Copies         int64
	GB             float64
	FreeGB         float64
	Bounded        bool
	StorageMonthly money.Amount
	EgressGB       float64
	EgressPerRun   money.Amount
	LineMBs        float64
	LineSeconds    int64
}

// estimate is the estimate of a policy with these checked settings, saved
// under id: from the game as it is now.
// @spec-link [[rule_policy_estimate]]
func (es *estimates) estimate(id string, set registry.PolicySettings) Estimate {
	src := es.sourceBox(set.What, 0)
	full := es.fullGB(set.What, 0)
	inc := es.incrementalGB(id, set, full)
	run := full
	if set.Kind == registry.PolicyIncremental {
		run = inc
	}
	e := Estimate{Projection: true, RunGB: run, WorstRPOSeconds: clk.Seconds(set.Every)}
	if set.Kind == registry.PolicyContinuous {
		e.RunGB, e.WorstRPOSeconds = 0, segmentSeconds
	}
	e.SourceMBs = es.boxMBs(src)
	e.AskedMBs = askedMBs(set, e.SourceMBs)
	e.DiskSeconds = TransferSeconds(e.RunGB, e.AskedMBs)
	for k, t := range set.Where {
		e.Targets = append(e.Targets, es.targetEstimate(set, k, t, src, full, inc, e))
	}
	e.RestoreSeconds = es.restoreSeconds(set, src, full, inc)
	return e
}

// askedMBs is the rate a run asks of the source: the throttle, the source
// disk's mb_s without one; a dump's at most 100 GB/h.
// @spec-link [[rule_dump_or_image_method]]
// @spec-link [[rule_backup_throttle]]
func askedMBs(set registry.PolicySettings, sourceMBs float64) float64 {
	r := sourceMBs
	if set.ThrottleMBs > 0 {
		r = set.ThrottleMBs
	}
	if set.Method == registry.MethodDump && isData(set.What) {
		r = min(r, DumpReadMBs)
	}
	return r
}

func isData(what string) bool {
	p, _, _ := registry.SplitRef(what, registry.WhatData)
	return p != ""
}

// TransferSeconds is how long gb takes at mbs, rounded up; −1 at no rate.
func TransferSeconds(gb, mbs float64) int64 {
	if gb <= 0 {
		return 0
	}
	if mbs <= 0 {
		return -1
	}
	return int64(math.Ceil(gb * mbPerGB / mbs))
}

// sourceBox is the box a policy reads from: a data's box, an image's box,
// or the first target of the policy whose copies it copies; −1 for none.
func (es *estimates) sourceBox(what string, depth int) int {
	prefix, ref, _ := registry.SplitRef(what, registry.WhatData, registry.WhatImage, registry.WhatCopies)
	switch prefix {
	case registry.WhatData:
		if k := es.disk.DataIndex(ref); k >= 0 {
			return es.disk.DataBox(k)
		}
	case registry.WhatImage:
		if i, ok := es.fleet.Index(ref); ok {
			return i
		}
	case registry.WhatCopies:
		if k := es.policies.index(ref); k >= 0 && depth < registry.MaxPolicies {
			return es.targetBox((*es.policies)[k].Set().Where[0])
		}
	}
	return -1
}

// fullGB is the size of a full copy of what a policy protects: a data's
// size now, an image's size, or a full copy of what the copied policy
// protects.
func (es *estimates) fullGB(what string, depth int) float64 {
	prefix, ref, _ := registry.SplitRef(what, registry.WhatCopies)
	if prefix == "" {
		return es.protectedGB(what)
	}
	if k := es.policies.index(ref); k >= 0 && depth < registry.MaxPolicies {
		return es.fullGB((*es.policies)[k].Set().What, depth+1)
	}
	return 0
}

// incrementalGB is an incremental run's size: the mean of the policy's
// past incrementals (a copy after the first of its chain), or 5% of the
// data a day between runs until it has some.
func (es *estimates) incrementalGB(id string, set registry.PolicySettings, full float64) float64 {
	var sum float64
	var n int
	for k, c := range *es.copies {
		if c.Policy() == id && slices.ContainsFunc((*es.copies)[:k], func(o copyState) bool { return o.Chain() == c.Chain() }) {
			sum += c.GB()
			n++
		}
	}
	if n > 0 {
		return sum / float64(n)
	}
	return full * incrementalShareADay * set.Every.Hours() / 24
}

// keptCopies is how many copies a target keeps under retention: one per
// run within it, rounded up; on removable disks at most one per disk.
func keptCopies(set registry.PolicySettings) (fulls, incs int64) {
	if set.Kind == registry.PolicyContinuous {
		return 0, 0
	}
	n := ceilDiv(set.Retention, set.Every)
	if set.Kind != registry.PolicyIncremental {
		return n, 0
	}
	fulls = min(ceilDiv(set.Retention, set.FullEvery), n)
	return fulls, n - fulls
}

func ceilDiv(a, b time.Duration) int64 {
	if b <= 0 {
		return 0
	}
	return int64((a + b - 1) / b)
}

// targetBox is the box a target is on: a box's id, or removable.<box>'s
// box; −1 for none.
func (es *estimates) targetBox(t string) int {
	if _, b, ok := registry.SplitRef(t, registry.WhereRemovable); ok {
		t = b
	}
	if i, ok := es.fleet.Index(t); ok {
		return i
	}
	return -1
}

// targetEstimate is target k's lines.
// @spec-link [[rule_policy_estimate]]
func (es *estimates) targetEstimate(set registry.PolicySettings, k int, t string, src int, full, inc float64, e Estimate) TargetEstimate {
	te := TargetEstimate{Target: t}
	fulls, incs := keptCopies(set)
	box := es.targetBox(t)
	_, _, removable := registry.SplitRef(t, registry.WhereRemovable)
	if removable {
		disks := int64(len(es.removableDisks(box)))
		fulls, incs = min(fulls, disks), min(incs, max(disks-fulls, 0))
	}
	te.Copies = fulls + incs
	te.GB = float64(fulls)*full + float64(incs)*inc
	if set.Kind == registry.PolicyContinuous {
		te.GB = full * incrementalShareADay * set.Retention.Hours() / 24
	}
	te.FreeGB, te.Bounded = es.freeGB(box, removable)
	if !removable && es.fleet.Stores(box) && !es.hardware.Parts().SiteBox(box) {
		te.StorageMonthly = money.Amount(math.Floor(te.GB * float64(es.fleet.CurrentSize(box).PriceGBMonth)))
	}
	from, asked := src, e.AskedMBs
	if k > 0 {
		from = es.targetBox(set.Where[0])
		asked = es.writeMBs(set.Where[0], from)
	}
	if es.hardware.Power().Place(from) == outside && es.hardware.Power().Place(box) != outside {
		te.EgressGB = e.RunGB
		te.EgressPerRun = money.Amount(math.Floor(e.RunGB * float64(ledger.EgressPerGB)))
	}
	rate := min(asked, es.writeMBs(t, box))
	if from != box {
		te.LineMBs = es.lineMBs(from, box)
		rate = min(rate, te.LineMBs)
	}
	te.LineSeconds = TransferSeconds(e.RunGB, rate)
	return te
}

// freeGB is a target's free space now: its disk's capacity less what it
// holds, unbounded for cloud object storage; removable disks' their
// capacity summed.
func (es *estimates) freeGB(box int, removable bool) (float64, bool) {
	if removable {
		var gb float64
		for _, p := range es.removableDisks(box) {
			gb += es.hardware.Inventory().RemovableGB(p)
		}
		return gb, true
	}
	c, bounded := es.disk.CapacityGB(box)
	if !bounded {
		return 0, false
	}
	return max(c-es.disk.UsedGB(box), 0), true
}

// removableDisks are the removable disks in box i, by index in the part
// list.
func (es *estimates) removableDisks(i int) []int { return es.hardware.Inventory().RemovableIn(i) }

// boxMBs is box i's disk rate: a cloud size's mb_s, a site array's.
func (es *estimates) boxMBs(i int) float64 {
	if i < 0 {
		return 0
	}
	_, mbs := es.disk.IoRates(i)
	return mbs
}

// writeMBs is the rate a target takes: a removable disk's mb_s, else its
// box's disk.
func (es *estimates) writeMBs(t string, box int) float64 {
	if _, _, ok := registry.SplitRef(t, registry.WhereRemovable); ok {
		var best float64
		for _, p := range es.removableDisks(box) {
			best = max(best, es.hardware.Inventory().RemovableMBs(p))
		}
		return best
	}
	return es.boxMBs(box)
}

// lineMBs is the slowest line's rate on the way between two boxes, in
// MB/s: between two boxes of a site, its switch's; leaving a site, its
// internet line's, at each end on a site; between two cloud boxes, a
// cloud line's.
func (es *estimates) lineMBs(a, b int) float64 {
	pa, pb := es.hardware.Power().Place(a), es.hardware.Power().Place(b)
	switch {
	case pa == outside && pb == outside:
		return cloudLineMbps / 8.0
	case pa == pb:
		return es.siteLineMbps(pa, kindSwitch, defaultSwitchMbps) / 8
	}
	rate := math.Inf(1)
	for _, s := range []int{pa, pb} {
		if s != outside {
			rate = min(rate, es.siteLineMbps(s, kindLine, 0)/8)
		}
	}
	return rate
}

// siteLineMbps is the fastest rate of the site's parts of that kind, or
// def with none.
func (es *estimates) siteLineMbps(site int, kind string, def float64) float64 {
	return es.hardware.Inventory().LineMbps(site, kind, def)
}

// restoreSeconds is the restore from the latest copy at the first target
// into the source's box, untested: the start, then the copy (the whole
// chain for an incremental), read at the target, over the line, written
// at the box, a dump at most 15 GB/h, every rate divided by 1.5; a
// continuous policy's base copy, then a day's writes replayed.
// @spec-link [[rule_policy_estimate]]
// @spec-link [[rule_dump_or_image_method]]
func (es *estimates) restoreSeconds(set registry.PolicySettings, src int, full, inc float64) int64 {
	from := es.targetBox(set.Where[0])
	gb := full
	if set.Kind == registry.PolicyIncremental {
		gb += float64(max(ceilDiv(set.FullEvery, set.Every)-1, 0)) * inc
	}
	rate := min(es.writeMBs(set.Where[0], from), es.boxMBs(src))
	if from != src {
		rate = min(rate, es.lineMBs(from, src))
	}
	if set.Method == registry.MethodDump && isData(set.What) {
		rate = min(rate, DumpRestoreMBs)
	}
	copySeconds := TransferSeconds(gb, rate/untestedSlowdown)
	if copySeconds < 0 {
		return -1
	}
	total := restoreStartUntested + copySeconds
	if set.Kind == registry.PolicyContinuous {
		total += TransferSeconds(full*incrementalShareADay, replayMBs/untestedSlowdown)
	}
	return total
}

// protectedGB is the size of what a policy protects now: a data's size,
// a box's image, or the latest copy of the policy whose copies it copies
// (0 with none).
func (es *estimates) protectedGB(what string) float64 {
	prefix, ref, _ := registry.SplitRef(what, registry.WhatData, registry.WhatImage, registry.WhatCopies)
	switch prefix {
	case registry.WhatData:
		if k := es.disk.DataIndex(ref); k >= 0 {
			return es.disk.DataGB(k)
		}
	case registry.WhatImage:
		if i, ok := es.fleet.Index(ref); ok {
			return es.imageGB(i)
		}
	case registry.WhatCopies:
		for k := len(*es.copies) - 1; k >= 0; k-- {
			if (*es.copies)[k].Policy() == ref {
				return (*es.copies)[k].GB()
			}
		}
	}
	return 0
}

// imageGB is box i's image size, 0 for a kind without one.
func (es *estimates) imageGB(i int) float64 {
	return es.sc.Architecture.Boxes[i].Params[registry.ImageGB].Decimal
}
