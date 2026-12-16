package sim

// Continuous backup (MS v0.5 §14.2): a continuous policy ships its data's
// writes to its target as they happen, closing a log segment every
// minute, through one standing transfer whose KB to move grow by the
// closed segments and shrink as section 14.1 moves them. When its target
// cannot be reached, the segments pile up on the source's disk.
//
// @spec-link [[rule_continuous_backup]]
// @spec-link [[rule_broken_backup]]
// @spec-link [[rule_ransomware_event]]
// @spec-link [[rule_region_outage_event]]
// @spec-link [[rule_backup_notices]]
// @spec-link [[specification_sim_transfers]]
// @spec-link [[specification_state_durability_section]]

import (
	"fmt"
	"math"
	"slices"
	"time"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"

	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/registry"
)

// The shipping notices (MS v0.5 §21.4).
const (
	NoticeShippingStopped  NoticeKind = "shipping_stopped"
	NoticeShippingCaughtUp NoticeKind = "shipping_caught_up"
)

// sinceStart is the log's start of a continuous policy of the starting
// state: its log reaches back before the game.
const sinceStart = math.MinInt64

// shipState is a continuous policy's log: its policy; the tick its log
// starts; the KB of each closed segment still waiting at the source,
// oldest first, and the tick the oldest closed at (each later one a minute
// after); the tick the last segment shipped whole closed at; whether its
// shipping stopped, said, and has not caught up; the KB shipped per UTC
// day within its retention; and its broken log segments, as tick ranges
// (chunk 13's broken backups set them). blocked, recomputed each tick, is
// not state.
type shipState struct {
	policy  string
	since   int64
	waiting []float64
	head    int64
	shipped int64
	stopped bool
	log     []logDay
	broken  [][2]int64
	blocked bool
}

// logDay is the KB shipped on one UTC day, counted in days from the epoch.
type logDay struct {
	day int64
	kb  float64
}

// waitingKB is the KB of the closed segments still waiting, summed in
// order.
func (s *shipState) waitingKB() float64 {
	var kb float64
	for _, v := range s.waiting {
		kb += v
	}
	return kb
}

// shipIndex is the index of policy id's log, −1 for none.
func (g *Game) shipIndex(id string) int {
	return slices.IndexFunc(g.dur.ships, func(s shipState) bool { return s.policy == id })
}

// startShipping starts continuous policy id's standing transfer at t, its
// log starting at since, shipped up to t.
func (g *Game) startShipping(id string, t, since int64) {
	p := g.dur.policies[g.policyIndex(id)].set
	src := g.sourceBox(p.What, 0)
	if src < 0 {
		return
	}
	x := transfer{seq: g.dur.nextTransfer, policy: id, from: src, to: p.Where[0], start: t, phase: transferShipping,
		what: p.What, point: t, usable: true}
	g.dur.nextTransfer++
	n, _ := slices.BinarySearchFunc(g.dur.transfers, x, visitOrder)
	g.dur.transfers = slices.Insert(g.dur.transfers, n, x)
	at := g.policyIndex(id)
	k := slices.IndexFunc(g.dur.ships, func(s shipState) bool { return g.policyIndex(s.policy) > at })
	if k < 0 {
		k = len(g.dur.ships)
	}
	g.dur.ships = slices.Insert(g.dur.ships, k, shipState{policy: id, since: since, shipped: t})
	g.dur.relayout = true
	g.restock()
}

// dropWaiting drops the log waiting at the source, telling whether there
// was any; the standing transfer has nothing left to move.
func (g *Game) dropWaiting(s *shipState) bool {
	if len(s.waiting) == 0 {
		return false
	}
	s.waiting = nil
	if k := slices.IndexFunc(g.dur.transfers, func(x transfer) bool {
		return x.policy == s.policy && x.phase == transferShipping
	}); k >= 0 {
		g.dur.transfers[k].kb = 0
	}
	return true
}

// dropLog drops the log shipped, lost: it starts again from now.
func (g *Game) dropLog(s *shipState) {
	s.log, s.broken, s.since = nil, nil, g.tick
}

// stopShipping drops policy id's log, changed or deleted: what waits at
// the source and what was shipped go with it.
func (g *Game) stopShipping(id string) {
	if k := g.shipIndex(id); k >= 0 {
		g.dur.ships = slices.Delete(g.dur.ships, k, k+1)
		g.restock()
	}
}

// shipWay settles a standing transfer's way this tick: blocked when it
// fails, said once when shipping stops.
func (g *Game) shipWay(x *transfer, reason string) {
	s := &g.dur.ships[g.shipIndex(x.policy)]
	s.blocked = reason != ""
	if s.blocked && !s.stopped {
		s.stopped = true
		g.notify(NoticeShippingStopped, Warning, fmt.Sprintf("Shipping of %s to %s stopped: its log piles up at the source.", x.policy, x.to),
			Field{Name: "policy", Value: x.policy}, Field{Name: "target", Value: x.to})
	}
}

// shipAsked is a standing transfer's asked rate: none while its way is
// blocked, else at most what waits.
func (g *Game) shipAsked(x *transfer, asked float64) float64 {
	if g.dur.ships[g.shipIndex(x.policy)].blocked {
		return 0
	}
	return min(asked, x.kb/transferIOKB)
}

// ship takes kb moved at t from the oldest waiting segments: each emptied
// is shipped whole, the window's end moving to its close; the KB go to the
// day's log at the target.
func (g *Game) ship(x *transfer, kb float64, t int64) {
	s := &g.dur.ships[g.shipIndex(x.policy)]
	if s.blocked {
		return
	}
	if kb > 0 {
		day := (g.clock.Start() + t) / secondsPerDay
		if n := len(s.log); n > 0 && s.log[n-1].day == day {
			s.log[n-1].kb += kb
		} else {
			s.log = append(s.log, logDay{day: day, kb: kb})
		}
	}
	broken := g.backupBroken(x.policy)
	for len(s.waiting) > 0 {
		take := min(kb, s.waiting[0])
		s.waiting[0] -= take
		kb -= take
		if s.waiting[0] > 0 {
			break
		}
		s.shipped = s.head
		if broken {
			s.breakSegment()
		}
		s.waiting = slices.Delete(s.waiting, 0, 1)
		s.head += secondsPerMinute
	}
	x.kb = s.waitingKB()
}

// breakSegment adds the segment shipped whole last, the minute ending at
// the window's end, to the log's broken ranges, joined to the one before it
// when they touch (MS v0.5 §17).
func (s *shipState) breakSegment() {
	from := s.shipped - secondsPerMinute + 1
	if n := len(s.broken); n > 0 && s.broken[n-1][1] >= from-1 {
		s.broken[n-1][1] = s.shipped
		return
	}
	s.broken = append(s.broken, [2]int64{from, s.shipped})
}

// shipped closes the tick's shipping: a stopped policy whose way is back
// and whose waiting segments are all shipped has caught up, and says so.
func (g *Game) shipped() {
	if len(g.dur.ships) == 0 {
		return
	}
	for k := range g.dur.ships {
		s := &g.dur.ships[k]
		if s.stopped && !s.blocked && len(s.waiting) == 0 {
			s.stopped = false
			g.notify(NoticeShippingCaughtUp, Info, fmt.Sprintf("Shipping of %s has caught up.", s.policy),
				Field{Name: "policy", Value: s.policy})
		}
	}
	g.restock()
}

// closeSegments closes, at the end of the minute t ends, each continuous
// policy's log segment, its data's writes of the minute, and drops the
// days of log past their retention.
func (g *Game) closeSegments(t int64) error {
	if len(g.dur.ships) == 0 {
		return nil
	}
	for k := range g.dur.ships {
		s := &g.dur.ships[k]
		p := g.dur.policies[g.policyIndex(s.policy)].set
		var kb float64
		if _, id, ok := registry.SplitRef(p.What, registry.WhatData); ok {
			if k := g.disk.dataIndex(id); k >= 0 {
				kb = g.disk.writesKB(k)
			}
		}
		if len(s.waiting) == 0 {
			s.head = t
		}
		s.waiting = append(s.waiting, kb)
		x := &g.dur.transfers[slices.IndexFunc(g.dur.transfers, func(o transfer) bool {
			return o.policy == s.policy && o.phase == transferShipping
		})]
		x.kb = s.waitingKB()
		if !detmath.IsFinite(x.kb) {
			return detmath.CheckFinite(t, "durability", "continuous "+s.policy+" KB waiting", x.kb)
		}
		keep := clk.Seconds(p.Retention)
		s.log = slices.DeleteFunc(s.log, func(l logDay) bool { return (l.day+1)*secondsPerDay-g.clock.Start()+keep <= t })
	}
	g.restock()
	return nil
}

// logGB is the GB of log a continuous policy keeps at its target.
func (s *shipState) logGB() float64 {
	var kb float64
	for _, l := range s.log {
		kb += l.kb
	}
	return kb / kbPerGB
}

// Window is continuous policy id's restorable window (MS v0.5 §14.2): from
// its data's oldest full copy kept, taken since its log starts, to the
// close of the last log segment shipped whole, over the broken ones, which
// the tool hides as an unusable copy is: a restore or test crossing one
// fails (MS v0.5 §14.2, §17); ok false while there is none.
func (g *Game) Window(id string) (from, to time.Time, ok bool) {
	k := g.shipIndex(id)
	if k < 0 {
		return time.Time{}, time.Time{}, false
	}
	s := &g.dur.ships[k]
	what := g.dur.policies[g.policyIndex(id)].set.What
	first := map[int64]int64{} // a chain's first point; lookup only, never iterated
	for _, c := range g.dur.copies {
		if p, seen := first[c.chain]; !seen || c.point < p {
			first[c.chain] = c.point
		}
	}
	start := int64(math.MaxInt64)
	for _, c := range g.dur.copies {
		if c.what == what && c.point == first[c.chain] && c.point >= s.since {
			start = min(start, c.point)
		}
	}
	end := s.shipped
	if start == math.MaxInt64 || end < start {
		return time.Time{}, time.Time{}, false
	}
	return g.clock.Instant(start), g.clock.Instant(end), true
}

func (g *Game) encodeShips(e *encoder) {
	e.Int(int64(len(g.dur.ships)))
	for _, s := range g.dur.ships {
		e.String(s.policy)
		e.Int(s.since)
		e.Int(s.head)
		e.Int(int64(len(s.waiting)))
		for _, v := range s.waiting {
			e.Float(v)
		}
		e.Int(s.shipped)
		e.Bool(s.stopped)
		e.Int(int64(len(s.log)))
		for _, l := range s.log {
			e.Int(l.day)
			e.Float(l.kb)
		}
		e.Int(int64(len(s.broken)))
		for _, b := range s.broken {
			e.Int(b[0])
			e.Int(b[1])
		}
	}
}

// decodeShips reads what encodeShips writes: one log per continuous
// policy, in the policies' order, each with its standing transfer;
// refusing a figure negative or not finite.
func (g *Game) decodeShips(d *decoder) {
	var want []string
	for _, p := range g.dur.policies {
		if p.set.Kind == registry.PolicyContinuous {
			want = append(want, p.id)
		}
	}
	n := d.Count(8)
	if d.Err() == nil && n != len(want) {
		d.Fail("durability: %d continuous logs for %d continuous policies", n, len(want))
		return
	}
	for k := range n {
		s := decodeShip(d)
		if d.Err() != nil {
			return
		}
		g.checkShip(d, s, want[k])
		if d.Err() != nil {
			return
		}
		g.dur.ships = append(g.dur.ships, s)
	}
}

// decodeShip reads one continuous policy's log.
func decodeShip(d *decoder) shipState {
	s := shipState{policy: d.String(), since: d.Int(), head: d.Int()}
	for range d.Count(8) {
		s.waiting = append(s.waiting, d.Float())
	}
	s.shipped, s.stopped = d.Int(), d.Bool()
	for range d.Count(16) {
		s.log = append(s.log, logDay{day: d.Int(), kb: d.Float()})
	}
	for range d.Count(16) {
		s.broken = append(s.broken, [2]int64{d.Int(), d.Int()})
	}
	return s
}

// checkShip refuses a log not of the policy wanted, with a figure negative
// or not finite, or without its standing transfer.
func (g *Game) checkShip(d *decoder, s shipState, want string) {
	bad := slices.ContainsFunc(s.waiting, func(v float64) bool { return !detmath.IsFinite(v) || v < 0 }) ||
		slices.ContainsFunc(s.log, func(l logDay) bool { return !detmath.IsFinite(l.kb) || l.kb < 0 })
	standing := slices.ContainsFunc(g.dur.transfers, func(x transfer) bool {
		return x.policy == s.policy && x.phase == transferShipping
	})
	switch {
	case s.policy != want:
		d.Fail("durability: continuous log %q, not policy %q's", s.policy, want)
	case bad:
		d.Fail("durability: continuous log %q has a figure negative or not finite", s.policy)
	case !standing:
		d.Fail("durability: continuous log %q without its standing transfer", s.policy)
	}
}
