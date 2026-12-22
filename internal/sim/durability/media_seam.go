package durability

// The removable disks' read and force methods (MS v0.5.2 §12), a test seam
// (spec D611): each force is a plain write that only test files call, held by
// TestNoGameCodeCallsAForce.
//

// RemovableIn are the removable disks in box i, by index in the part list.
func (ms *media) RemovableIn(i int) []int { return ms.removable(i) }

// Home tells whether disk part is in its box, not carried.
func (ms *media) Home(part int) bool { return ms.at(part).home() }

// Away is the number of disks on a trip.
func (ms *media) Away() int {
	n := 0
	for _, m := range *ms.list {
		if m.to != noTrip {
			n++
		}
	}
	return n
}

// ForceNone has every disk back in its box, none carried.
// @spec-link [[specification_durability_api]]
func (ms *media) ForceNone() { *ms.list = nil }

// ForceCarry has the removable disks of box i set out for the vault, arriving
// at the tick.
// @spec-link [[specification_durability_api]]
func (ms *media) ForceCarry(i int, arrives int64) {
	for _, p := range ms.removable(i) {
		ms.set(medium{part: p, at: 0, to: -1, arrives: arrives})
	}
}
