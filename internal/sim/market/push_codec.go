package market

// The pushes' save: the running list and each segment's customers won from
// pushes (the marketing_pushes section), the running count the gates and
// back_edges sections write, and the check of the pushes offers started
// against the offers read after them.
//

import (
	"math"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"
)

// encodeCount writes the running pushes' part's count, which the gates
// and back_edges sections write ahead of one entry per running push, in the
// running list's order, whatever the push's origin (the marketing_pushes
// section, earlier, holds that list).
func (ps *pushes) encodeCount(e *encoder) { e.Int(int64(len(ps.list))) }

// decodeCount reads what encodeCount writes, refusing a count other than
// the running list's length; false when the save is refused.
func (ps *pushes) decodeCount(d *decoder, section string) bool {
	n := d.Int()
	if d.Err() == nil && n != int64(len(ps.list)) {
		d.Fail("%s: %d running pushes' copies, and %d pushes running", section, n, len(ps.list))
	}
	return d.Err() == nil
}

// checkOffers checks each push an offer started against its accepted
// offer's start_push, in a state at tick tick, and reads its parameters.
func (ps *pushes) checkOffers(d *decoder, tick int64) {
	for i := range ps.list {
		p := &ps.list[i]
		if p.origin.kind != OriginOffer {
			continue
		}
		seg, params, delay, ok := ps.offers.offerPush(int(p.origin.index), int(p.origin.sub))
		if !ok || seg != p.segment {
			d.Fail("a push from offer %d's effect %d on segment %d that it does not start", p.origin.index, p.origin.sub, p.segment)
			return
		}
		p.p = params
		if start := ps.offers.answeredAt(int(p.origin.index)) + clk.Seconds(delay); p.start != start || tick > p.end() {
			d.Fail("a push from an offer started at tick %d, not %d, or not running at tick %d", p.start, start, tick)
			return
		}
	}
}

// encode writes each segment's customers won from pushes, then the running
// pushes, length-prefixed, each its origin (kind, index, occurrence),
// segment, start tick, accumulator, E_p and XE_p.
// @spec-link [[specification_sim_market_front]]
// @spec-link [[specification_marketing_push_state]]
func (ps *pushes) encode(e *encoder) {
	for i := range ps.segs.Len() {
		e.Int(ps.segs.seg(i).WonPush())
	}
	e.Int(int64(len(ps.list)))
	for _, p := range ps.list {
		e.Byte(uint8(p.origin.kind))
		e.Int(p.origin.index)
		e.Int(p.origin.sub)
		e.Int(int64(p.segment))
		e.Int(p.start)
		e.Float(p.acc)
		e.Float(p.e)
		e.Float(p.xe)
	}
}

// @spec-link [[specification_sim_market_front]]
// @spec-link [[specification_marketing_push_state]]
func (ps *pushes) decode(d *decoder, tick int64) {
	if !ps.decodeWonPush(d) {
		return
	}
	n := d.Count(0)
	if d.Err() != nil {
		return
	}
	ps.list = ps.list[:0]
	for range n {
		p, ok := ps.decodePush(d, tick)
		if !ok {
			return
		}
		ps.list = append(ps.list, p)
	}
}

// decodeWonPush reads each segment's customers won from pushes, at most
// its customers won.
func (ps *pushes) decodeWonPush(d *decoder) bool {
	for i := range ps.segs.Len() {
		s := ps.segs.seg(i)
		won := d.Int()
		ps.segs.setWonPush(i, won)
		if d.Err() == nil && (won < 0 || won > s.Won) {
			d.Fail("segment %s: %d customers won from pushes of %d won", s.ID, won, s.Won)
			return false
		}
	}
	return true
}

// decodePush reads the next running push, in a state at tick tick: started
// by its origin on its segment, running, its accumulator and integrals in
// range, after the pushes read before it in start order.
// @spec-link [[specification_marketing_push_state]]
func (ps *pushes) decodePush(d *decoder, tick int64) (push, bool) {
	var p push
	p.origin.kind = PushOriginKind(d.Enum(uint8(OriginOffer)+1, "push origin"))
	p.origin.index = d.Int()
	p.origin.sub = d.Int()
	seg := d.Int()
	p.start = d.Int()
	p.acc = d.Float()
	p.e = d.Float()
	p.xe = d.Float()
	if d.Err() != nil {
		return p, false
	}
	if !ps.placePush(d, &p, seg, tick) {
		return p, false
	}
	if !(p.acc >= 0 && p.acc < 1) || !(p.e >= 0) || !(p.xe >= 0) || math.IsInf(p.e, 1) || math.IsInf(p.xe, 1) {
		d.Fail("a push's accumulator %v or integrals %v, %v out of range", p.acc, p.e, p.xe)
		return p, false
	}
	if k := len(ps.list); k > 0 {
		last := &ps.list[k-1]
		if p.start < last.start || (p.start == last.start && comparePushOrigins(p.origin, last.origin) <= 0) {
			d.Fail("the running pushes are not in start order")
			return p, false
		}
	}
	return p, true
}

// placePush sets a decoded push's segment, seg, and, from an event, its
// parameters, checking that its origin starts it there and that it runs at
// tick tick.
func (ps *pushes) placePush(d *decoder, p *push, seg, tick int64) bool {
	if p.origin.kind == OriginOffer {
		// The offers are read after this section: the consistency
		// pass checks the origin and reads the parameters.
		if seg < 0 || seg >= int64(ps.segs.Len()) || p.start < 0 || p.start >= tick {
			d.Fail("a push from an offer on segment %d started at tick %d", seg, p.start)
			return false
		}
		p.segment = int(seg)
	} else {
		params, target, ok := ps.pushOf(p.origin)
		if !ok || seg != int64(target) {
			d.Fail("a push from origin %v on segment %d that no event starts", p.origin, seg)
			return false
		}
		p.segment, p.p = target, params
	}
	if p.origin.kind == OriginEvent && (p.start < 0 || p.start >= tick || tick > p.end()) {
		d.Fail("a push started at tick %d is not running at tick %d", p.start, tick)
		return false
	}
	return true
}
