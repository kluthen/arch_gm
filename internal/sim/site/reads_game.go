package site

// @spec-link [[specification_sim_site_api]]

import (
	"cmp"
	"slices"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// The reads below are what the coordinator and the subsystems under it ask
// of the hardware's parts, one value at a time. Each answers from the
// game's hardware, which must have a hardware block, unless it says
// otherwise.

// PartKind is part i's part kind, and PartAt its site's index (a site part)
// or its box's.
func (r Reads) PartKind(i int) string { return r.s.hw.parts[i].kind }
func (r Reads) PartAt(i int) int      { return r.s.hw.parts[i].at }

// RemovableGB and RemovableMBs are removable disk i's capacity in GB and
// its rate in MB/s.
func (r Reads) RemovableGB(i int) float64 {
	return float64(r.s.hw.models[r.s.hw.parts[i].model].Removable.CapacityGB)
}
func (r Reads) RemovableMBs(i int) float64 {
	return float64(r.s.hw.models[r.s.hw.parts[i].model].Removable.MBs)
}

// RemovableIn lists the removable disks in box i, by index in the part
// list; none without hardware or for a box outside.
func (r Reads) RemovableIn(i int) []int {
	hw := r.s.hw
	if hw == nil || i < 0 {
		return nil
	}
	var out []int
	for k, p := range hw.parts {
		if p.place == registry.PlaceBox && p.at == i && hw.models[p.model].Removable != nil {
			out = append(out, k)
		}
	}
	return out
}

// LineMbps is the fastest rate of the site's parts of that kind, or def
// with none.
func (r Reads) LineMbps(site int, kind string, def float64) float64 {
	best, found := 0.0, false
	for _, p := range r.s.hw.parts {
		if p.place != registry.PlaceSite || p.at != site || p.kind != kind {
			continue
		}
		m := r.s.hw.models[p.model]
		switch {
		case m.Line != nil:
			best, found = max(best, float64(m.Line.Mbps)), true
		case m.Switch != nil:
			best, found = max(best, float64(m.Switch.Mbps)), true
		}
	}
	if !found {
		return def
	}
	return best
}

// ArrayLost tells whether site box i's array is lost; false for any other
// box.
func (r Reads) ArrayLost(i int) bool {
	return r.s.SiteBox(i) && r.s.hw.arrays[r.s.hw.array[i]].lost
}

// ArrayHasFailedDisk tells whether site box i's array has a failed disk.
func (r Reads) ArrayHasFailedDisk(i int) bool {
	a := &r.s.hw.arrays[r.s.hw.array[i]]
	return slices.ContainsFunc(a.disks, func(d int) bool { return r.s.hw.parts[d].failed })
}

// HasWorkingPeer tells whether part i has another part of its kind, in its
// place, that has not failed.
func (r Reads) HasWorkingPeer(i int) bool {
	hw := r.s.hw
	p := &hw.parts[i]
	for k := range hw.parts {
		q := &hw.parts[k]
		if !q.failed && q.kind == p.kind && q.place == p.place && q.at == p.at {
			return true
		}
	}
	return false
}

// PartModelLabel is the label of part i's model.
func (r Reads) PartModelLabel(i int) string {
	return r.s.hw.models[r.s.hw.parts[i].model].Label
}

// ComingLine is a line subscribed in play and not yet installed: its site's
// index, its model's label, the fee fixed when subscribed and the tick it
// installs.
type ComingLine struct {
	Site  int
	Label string
	Fee   money.Amount
	At    int64
}

// ComingLines are the lines subscribed and not yet installed, from their
// installation tick, in that order.
func (r Reads) ComingLines() []ComingLine {
	hw := r.s.hw
	lines := slices.Clone(hw.lines)
	slices.SortStableFunc(lines, func(a, b subscription) int { return cmp.Compare(a.at, b.at) })
	out := make([]ComingLine, len(lines))
	for i, l := range lines {
		out[i] = ComingLine{Site: l.site, Label: hw.models[l.model].Label, Fee: l.fee, At: l.at}
	}
	return out
}

// Unseen tells whether box i's latest minute ended while the player could
// not reach it; false without hardware.
func (r Reads) Unseen(i int) bool { return r.s.hw != nil && r.s.hw.known.unseen[i] }

// FixedParts is the number of the scenario's parts, listed first.
func (r Reads) FixedParts() int { return r.s.hw.fixed }

// Observable is the hardware sensors' observable at, in registry order, and
// ObservableCount their number.
func (r Reads) Observable(at int) *HwObservable { return &r.s.hwObservables[at] }
func (r Reads) ObservableCount() int            { return len(r.s.hwObservables) }

// HardwareCause is why site box i is down for its hardware: array_lost when
// its array is lost, else part when every one of its power supplies has
// failed, else power when its site is off, else crash.
func (r Reads) HardwareCause(i int) string {
	s := r.s
	if s.hw == nil || s.hw.array[i] < 0 {
		return CauseCrash
	}
	switch {
	case s.hw.arrays[s.hw.array[i]].lost:
		return CauseArrayLost
	case !s.Powered(i):
		return CausePart
	case !s.SitePowered(i):
		return CausePower
	}
	return CauseCrash
}
