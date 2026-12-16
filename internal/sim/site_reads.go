package sim

// @spec-link [[specification_sim_site_api]]

import "github.com/kluthen/arch_gm/internal/hardware"

// siteReads is the site hardware's reads: what a test (and, once the
// hardware is its own package, the coordinator and the subsystems under it)
// asks of its private state, one value at a time, never the state itself.
// They sit on a type of their own, a value holding the hardware, so that the
// hardware's own method count (specs/versions/v0.5.2/master-spec.md §13.1)
// holds; Reads gives it. Each read answers from the game's hardware, which
// must have a hardware block, unless it says otherwise.
type siteReads struct{ s *siteHardware }

// Reads is the hardware's reads.
func (s *siteHardware) Reads() siteReads { return siteReads{s} }

// Next is the earliest pending hardware instant, −1 for none: the one
// comparison a quiet tick makes. HasHardware tells whether the game has a
// hardware block.
func (r siteReads) Next() int64       { return r.s.hwNext }
func (r siteReads) HasHardware() bool { return r.s.hw != nil }

// PartCount is the number of parts in the part list, 0 without hardware.
func (r siteReads) PartCount() int {
	if r.s.hw == nil {
		return 0
	}
	return len(r.s.hw.parts)
}

// PartIndex is the part id's index in the part list.
func (r siteReads) PartIndex(id string) (int, bool) {
	if r.s.hw == nil {
		return 0, false
	}
	i, ok := r.s.hw.partByID[id]
	return i, ok
}

// PartID, PartFailed and PartPending are part i's id, whether it has failed,
// and its drawn failure's tick, −1 for none.
func (r siteReads) PartID(i int) string     { return r.s.hw.parts[i].id }
func (r siteReads) PartFailed(i int) bool   { return r.s.hw.parts[i].failed }
func (r siteReads) PartPending(i int) int64 { return r.s.hw.parts[i].pending }

// ModelIndex is the model id's index among the scenario's.
func (r siteReads) ModelIndex(id string) (int, bool) {
	if r.s.hw == nil {
		return 0, false
	}
	i, ok := r.s.hw.modelAt[id]
	return i, ok
}

// ModelCurve is model m's failure curve for the preset.
func (r siteReads) ModelCurve(m int) hardware.Curve { return r.s.hw.curves[m] }

// SpareCount is site k's count of model m's spares, before any action takes
// one.
func (r siteReads) SpareCount(k, m int) int64 { return r.s.hw.spares[k][m] }

// SiteOnMains, SiteOnBattery and SiteDark tell site k's power: mains, a cut
// on the UPS's battery, a cut with nothing powered.
func (r siteReads) SiteOnMains(k int) bool   { return r.s.hw.sites[k].power == powerOn }
func (r siteReads) SiteOnBattery(k int) bool { return r.s.hw.sites[k].power == powerBattery }
func (r siteReads) SiteDark(k int) bool      { return r.s.hw.sites[k].power == powerOff }

// SiteCutEnd, SiteBatteryEnd and SiteOutageEnd are site k's cut's end, its
// battery's end and its provider outage's end, −1 for none.
func (r siteReads) SiteCutEnd(k int) int64     { return r.s.hw.sites[k].cutEnd }
func (r siteReads) SiteBatteryEnd(k int) int64 { return r.s.hw.sites[k].batteryEnd }
func (r siteReads) SiteOutageEnd(k int) int64  { return r.s.hw.sites[k].outageEnd }

// WorkState is the player's work on a site box's array, a copy.
type WorkState struct {
	Rebuilds   int64 // the rebuilds started on the box
	End        int64 // the work's scheduled end
	Hit        bool  // the rebuild's unrecoverable-read-error draw
	PlayerBoot bool  // the box's boot in progress is the player's
	kind       workKind
}

// Rebuilding and Reinstalling tell the kind of the work.
func (w WorkState) Rebuilding() bool   { return w.kind == workRebuild }
func (w WorkState) Reinstalling() bool { return w.kind == workReinstall }

// Work is the work on site box i's array.
func (r siteReads) Work(i int) WorkState {
	w := r.s.hw.work[r.s.hw.array[i]]
	return WorkState{Rebuilds: w.rebuilds, End: w.end, Hit: w.hit, PlayerBoot: w.playerBoot, kind: w.kind}
}
