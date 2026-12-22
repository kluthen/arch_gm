package stream

// @spec-link [[rule_omniscient_view_author_only]]

import (
	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// laneMinutes is the omniscient lanes block's figures: each call's calls
// per second offered and admitted, summed over the ticks of the minute
// under way, and the last whole minute's means.
type laneMinutes struct {
	calls             []view.LaneCall
	offered, admitted []float64 // the minute's sums
	ticks             int64     // the ticks summed
	lastOff, lastAdm  []float64 // the last minute's means
	last              bool      // a minute has ended since the stream started
}

// newLaneMinutes is the lanes block of the calls given, nil for none: a
// scenario without more boxes has no block.
// @spec-link [[specification_omniscient_lanes_block]]
func newLaneMinutes(calls []view.LaneCall) *laneMinutes {
	if calls == nil {
		return nil
	}
	n := len(calls)
	return &laneMinutes{calls: calls, offered: make([]float64, n), admitted: make([]float64, n),
		lastOff: make([]float64, n), lastAdm: make([]float64, n)}
}

// add adds the tick session s just ran to the minute; when the tick ends a
// minute, the minute's means become the last minute's and the next minute
// starts from 0. A stream started inside a minute means its first minute
// over the ticks it saw.
// @spec-link [[specification_omniscient_lanes_block]]
func (l *laneMinutes) add(s *session.Session, minuteEnd bool) {
	if l == nil {
		return
	}
	s.AddCallRates(l.offered, l.admitted)
	l.ticks++
	if !minuteEnd {
		return
	}
	n := float64(l.ticks)
	for k := range l.calls {
		l.lastOff[k], l.lastAdm[k] = l.offered[k]/n, l.admitted[k]/n
		l.offered[k], l.admitted[k] = 0, 0
	}
	l.ticks, l.last = 0, true
}

// block is the frame's lanes block: each call with the last minute's
// means, null before the stream's first minute ends; nil without a block.
// @spec-link [[specification_omniscient_lanes_block]]
func (l *laneMinutes) block() []view.LaneCall {
	if l == nil {
		return nil
	}
	out := make([]view.LaneCall, len(l.calls))
	for k, c := range l.calls {
		if l.last {
			c.Offered, c.Admitted = num(l.lastOff[k]), num(l.lastAdm[k])
		}
		out[k] = c
	}
	return out
}
