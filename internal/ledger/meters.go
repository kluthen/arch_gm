package ledger

// @spec-link [[module_ledger]]
// @spec-link [[rule_hosting_prorated_to_the_second]]
// @spec-link [[rule_box_billed_in_every_state]]

import "slices"

// SizeSeconds is the seconds a box was billed at one size this month.
type SizeSeconds struct {
	Size    string
	Seconds int64
}

// boxMeter is one box's meters, its sizes in the order of first use this
// month, and the one used last, which is nearly always the next.
type boxMeter struct {
	id    string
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
func NewMeters(boxIDs []string) *Meters {
	m := &Meters{boxes: make([]boxMeter, len(boxIDs))}
	for i, id := range boxIDs {
		m.boxes[i] = boxMeter{id: id, last: -1}
	}
	return m
}

// Add counts one second for box at size, the size it is billed at in this
// tick: its current size, or during a resize the new one, whatever its
// state. The flow phase calls it once per box per tick.
func (m *Meters) Add(box int, size string) {
	b := &m.boxes[box]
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
// caller checks the sizes are distinct and their seconds positive.
func (m *Meters) Restore(box int, usage []SizeSeconds) {
	b := &m.boxes[box]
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
