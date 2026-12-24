package boxes

import (
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/sim/codec"
)

// minutes are the boxes' sums over the minute's ticks they were up, by
// scenario index; the Fleet holds them, its methods those below.
type minutes struct {
	sums []flow.BoxMinute
}

// make sizes the sums, one per box, all zero.
func (m *minutes) make(n int) { m.sums = make([]flow.BoxMinute, n) }

// BoxMinute is box i's sums over the minute's ticks it was up so far.
func (m *minutes) BoxMinute(i int) flow.BoxMinute { return m.sums[i] }

// AddTick adds one tick box i was up to its minute sums: its busy share and
// its memory's share of its RAM.
// @spec-link [[entity_flow_minute_integrals]]
func (m *minutes) AddTick(i int, busy, memShare float64) {
	bm := &m.sums[i]
	bm.Up++
	bm.BusySum += busy
	bm.MemShareSum += memShare
}

// ClearMinutes zeroes every box's minute sums: a minute ended.
func (m *minutes) ClearMinutes() { clear(m.sums) }

// EncodeMinute writes the boxes' minute sums, the boxes in order.
func (m *minutes) EncodeMinute(e *codec.Encoder, order []int) {
	for _, b := range order {
		bm := &m.sums[b]
		e.Int(bm.Up)
		e.Float(bm.BusySum)
		e.Float(bm.MemShareSum)
	}
}

// DecodeMinute reads what EncodeMinute writes.
func (m *minutes) DecodeMinute(d *codec.Decoder, order []int) {
	for _, b := range order {
		bm := &m.sums[b]
		bm.Up = d.Int()
		bm.BusySum = d.Float()
		bm.MemShareSum = d.Float()
	}
}
