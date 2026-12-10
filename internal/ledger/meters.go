package ledger

// @spec-link [[module_ledger]]
// @spec-link [[rule_hosting_prorated_to_the_second]]
// @spec-link [[rule_box_billed_in_every_state]]
// @spec-link [[rule_site_box_not_billed_hosting]]

import (
	"fmt"
	"slices"
)

// SizeSeconds is the seconds a box was billed at one size this month.
type SizeSeconds struct {
	Size    string
	Seconds int64
}

// boxMeter is one box's meters, its sizes in the order of first use this
// month, and the one used last, which is nearly always the next. An owned
// box, on a site, is never metered: its sizes stay empty.
type boxMeter struct {
	id    string
	owned bool
	sizes []SizeSeconds
	last  int
}

// Meters are the usage meters (MS §9.2): per box and per size, the seconds
// billed this month. They start at tick 0 and restart at each billing.
type Meters struct {
	boxes []boxMeter
}

// NewMeters makes empty meters for the boxes, in scenario order; a box is
// named by its index in that order.
func NewMeters(boxIDs []string) *Meters { return newMeters(boxIDs, nil) }

// newMeters makes empty meters for the boxes, owned[i] saying box i stands
// on a site; nil owned means none does.
func newMeters(boxIDs []string, owned []bool) *Meters {
	if owned != nil && len(owned) != len(boxIDs) {
		panic(fmt.Sprintf("ledger: %d boxes, %d owned flags", len(boxIDs), len(owned)))
	}
	m := &Meters{boxes: make([]boxMeter, len(boxIDs))}
	for i, id := range boxIDs {
		m.boxes[i] = boxMeter{id: id, owned: owned != nil && owned[i], last: -1}
	}
	return m
}

// Owned reports whether box stands on a site: it is never metered.
func (m *Meters) Owned(box int) bool { return m.boxes[box].owned }

// Add counts one second for box at size, the size it is billed at in this
// tick: its current size, or during a resize the new one, whatever its
// state. The flow phase calls it once per box per tick; for an owned box
// it counts nothing.
func (m *Meters) Add(box int, size string) {
	b := &m.boxes[box]
	if b.owned {
		return
	}
	if b.last >= 0 && b.sizes[b.last].Size == size {
		b.sizes[b.last].Seconds++
		return
	}
	for i := range b.sizes {
		if b.sizes[i].Size == size {
			b.last = i
			b.sizes[i].Seconds++
			return
		}
	}
	b.sizes = append(b.sizes, SizeSeconds{Size: size, Seconds: 1})
	b.last = len(b.sizes) - 1
}

// Boxes returns the boxes' ids, in scenario order.
func (m *Meters) Boxes() []string {
	ids := make([]string, len(m.boxes))
	for i, b := range m.boxes {
		ids[i] = b.id
	}
	return ids
}

// Usage returns a copy of box's meters this month, its sizes in the order
// of first use.
func (m *Meters) Usage(box int) []SizeSeconds {
	return slices.Clone(m.boxes[box].sizes)
}

// Restore sets box's meters this month to usage, its sizes in the order of
// first use, as Usage gave them: a restored game's (sim.Restore). The
// caller checks the sizes are distinct, their seconds positive, and an
// owned box's usage empty; Restore panics on an owned box with usage.
func (m *Meters) Restore(box int, usage []SizeSeconds) {
	b := &m.boxes[box]
	if b.owned && len(usage) > 0 {
		panic(fmt.Sprintf("ledger: box %s is owned and metered %v", b.id, usage))
	}
	b.sizes = append(b.sizes[:0], usage...)
	b.last = len(b.sizes) - 1
}

// reset restarts every meter for a new month.
func (m *Meters) reset() {
	for i := range m.boxes {
		m.boxes[i].sizes = m.boxes[i].sizes[:0]
		m.boxes[i].last = -1
	}
}
