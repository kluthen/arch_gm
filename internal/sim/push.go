package sim

// @spec-link [[specification_marketing_push_state]]
// @spec-link [[req_marketing_pushes]]
// @spec-link [[rule_push_announcement]]
// @spec-link [[rule_push_conversion_by_service_quality]]
// @spec-link [[rule_push_visitors_are_not_customers]]
// @spec-link [[specification_push_prospects_lost_count]]

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"time"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// The notice kinds of the marketing pushes (MS v0.3 §8.2, §11.1 item 6).
const (
	NoticeMarketingPushAnnounced NoticeKind = "marketing_push_announced"
	NoticeMarketingPushStarted   NoticeKind = "marketing_push_started"
)

// customers_won's sources (MS v0.3 §11.1 item 6).
const (
	sourceAcquisition = "acquisition"
	sourcePush        = "push"
)

// eventMarketingPush is the event kind that starts a push, as the scenario
// names it.
const eventMarketingPush = "marketing_push"

// The kinds of a push's origin, numbered as the encoding writes them.
const (
	originEvent uint8 = iota // a marketing_push event or one of its occurrences
)

// pushOrigin is what started a push: event index, occurrence n (0 for an
// event that is not background). Its parameters are read from there.
type pushOrigin struct {
	kind  uint8
	index int64
	sub   int64
}

func comparePushOrigins(a, b pushOrigin) int {
	return cmp.Or(cmp.Compare(a.kind, b.kind), cmp.Compare(a.index, b.index), cmp.Compare(a.sub, b.sub))
}

// push is one running marketing push (specification_marketing_push_state).
type push struct {
	origin  pushOrigin
	segment int   // the target's index among the segments
	start   int64 // the tick it started at
	// acc is the conversion accumulator, starting at one half; e and xe the
	// visitors' minute integrals E_p and XE_p. State.
	acc, e, xe float64

	// p is its parameters, read from its origin. Not state.
	p registry.Push

	// trees are the handles of its own copies of its segment's journeys in
	// the flow's plan, one per journey, which hold their gates' success, 1
	// at its start, and their back edges' values, 0 at its start; beta is
	// each copy's blocked visitors' requests of the tick, an output.
	trees []handle
	beta  []float64
}

// journeys is its segment's journeys, among the given segments; its
// trees and beta follow their order.
func (p *push) journeys(segments []segment) []journey { return segments[p.segment].journeys }

// rate is the push's arrivals per second, prospects / duration.
func (p *push) rate() float64 { return float64(p.p.Prospects) / p.p.Duration.Seconds() }

// arrivalEnd is the tick after the last arrival: start + duration.
func (p *push) arrivalEnd() int64 { return p.start + clk.Seconds(p.p.Duration) }

// end is the first tick no visitor is left: start + duration + visit length.
func (p *push) end() int64 { return p.arrivalEnd() + clk.Seconds(p.p.VisitLength) }

// overlap is the length of [lo, hi) within [a, b).
func overlap(lo, hi, a, b int64) int64 { return max(0, min(hi, b)-max(lo, a)) }

// visitors is the visitors present at tick t: the arrival rate times the
// length of (t − visit length, t] within [start, start + duration). They
// ramp up over the first visit length and down after the last arrival
// (delegated: the spec is silent on the edges).
func (p *push) visitors(t int64) float64 {
	return p.rate() * float64(overlap(t-clk.Seconds(p.p.VisitLength), t, p.start, p.arrivalEnd()))
}

// minuteArrivals is the prospects who arrived in the minute that ends at
// tick t: the arrival rate times the minute's overlap with
// [start, start + duration).
func (p *push) minuteArrivals(t int64) float64 {
	return p.rate() * float64(overlap(t+1-secondsPerMinute, t+1, p.start, p.arrivalEnd()))
}

// StartPush starts a push from the event being fired.
func (e *entryGame) StartPush(segment int, p registry.Push) {
	if !e.canPush {
		panic("sim: StartPush outside an event")
	}
	e.g.startPush(e.origin, segment, p)
}

// startPush puts a push on the running list from the current tick, adds
// its copies of its segment's journeys to the flow's plan, lays the flow
// out again with them and, announced at_start, emits
// marketing_push_started.
func (g *Game) startPush(o pushOrigin, segment int, p registry.Push) {
	g.market.startPush(o, segment, p, g.tick)
	g.addPushTrees(&g.market.pushes[len(g.market.pushes)-1])
	g.layoutFlow()
	g.market.pushStartedAtStart(g.tick)
}

// addPushTrees adds push p's copies of its segment's journeys to the end of
// the pushes' group, each on its journey's tree and gated as its journey
// is, by p's own copies.
func (g *Game) addPushTrees(p *push) {
	js := p.journeys(g.market.segments)
	p.trees, p.beta = make([]handle, len(js)), make([]float64, len(js))
	for k := range js {
		p.trees[k] = g.traffic.Add(g.groups.pushes, callTree{apdexT: js[k].apdexT, timeout: js[k].timeout, path: js[k].path})
	}
	for k := range js {
		if r := js[k].requires; r >= 0 {
			g.traffic.Require(p.trees[k], p.trees[r])
		}
	}
}

// removePushTrees takes push p's copies out of the flow's plan.
func (g *Game) removePushTrees(p *push) {
	for _, h := range p.trees {
		g.traffic.Remove(h)
	}
	p.trees = nil
}

// startPush puts a push on the running list from tick t.
func (m *market) startPush(o pushOrigin, segment int, p registry.Push, t int64) {
	m.pushes = append(m.pushes, push{origin: o, segment: segment, start: t, acc: 0.5, p: p})
}

// pushStartedAtStart emits, at tick t, marketing_push_started for the push
// just started when it is announced at_start.
func (m *market) pushStartedAtStart(t int64) {
	ps := &m.pushes[len(m.pushes)-1]
	if ps.p.Announce == registry.AnnounceAtStart {
		m.pushStarted(t, m.segments[ps.segment].ID, m.clock.Instant(ps.arrivalEnd()))
	}
}

// pushFlow runs at the start of the flow phase of tick t: the pushes no
// visitor is left of leave the list, the flow laid out again without them,
// then each push's journeys get their arrivals, the visitors times the
// journey's requests per customer per second, at full activity.
func (g *Game) pushFlow(t int64) {
	if !g.market.pushesRunning() {
		return
	}
	if g.endPushes(t) {
		g.layoutFlow()
	}
	g.market.pushArrivals(t, &g.traffic)
}

// pushesRunning reports whether a push is running.
func (m *market) pushesRunning() bool { return len(m.pushes) > 0 }

// endPushes takes the pushes no visitor is left of at tick t off the list,
// their copies out of the flow's plan, and reports whether one left, the
// flow to be laid out again.
func (g *Game) endPushes(t int64) bool {
	ended := false
	for i := range g.market.pushes {
		if p := &g.market.pushes[i]; t >= p.end() {
			g.removePushTrees(p)
			ended = true
		}
	}
	if ended {
		g.market.endPushes(t)
	}
	return ended
}

// endPushes takes the pushes no visitor is left of at tick t off the list.
func (m *market) endPushes(t int64) {
	m.pushes = slices.DeleteFunc(m.pushes, func(p push) bool { return t >= p.end() })
}

// pushArrivals asks traffic for each running push's journeys' arrivals at
// tick t: the visitors times the journey's requests per customer per
// second, gated by the push's own copies, the blocked part kept in beta.
func (m *market) pushArrivals(t int64, tr *traffic) {
	for i := range m.pushes {
		p := &m.pushes[i]
		v := p.visitors(t)
		s := &m.segments[p.segment]
		for k := range s.journeys {
			p.beta[k] = tr.Ask(p.trees[k], v*s.journeys[k].rate)
		}
	}
}

// addPushMinute adds the tick to each push's minute integrals: E_p, its
// journeys' weighted arrivals, XE_p the same times each journey's Apdex,
// over the ticks they had exposure, read from each copy's result in tr.
// They count in no segment's.
func (m *market) addPushMinute(t int64, tr *traffic) error {
	for i := range m.pushes {
		p := &m.pushes[i]
		for k, j := range p.journeys(m.segments) {
			o := tr.Result(p.trees[k])
			if j.requires >= 0 {
				// Blocked visitors' requests fail: in E_p, not in XE_p.
				l, x := 0.0, 0.0
				if o.Exposure {
					l, x = o.Arrivals, o.Apdex
				}
				p.e += j.weight * (l + p.beta[k])
				p.xe += j.weight * l * x
				continue
			}
			if o.Exposure {
				p.e += j.weight * o.Arrivals
				p.xe += j.weight * o.Arrivals * o.Apdex
			}
		}
		if !detmath.IsFinite(p.e) || !detmath.IsFinite(p.xe) {
			return detmath.CheckFinite(t, flow.Layer, "marketing push minute integrals", p.e+p.xe)
		}
	}
	return nil
}

// resetPushMinute empties the pushes' minute integrals for the next minute.
func (m *market) resetPushMinute() {
	for i := range m.pushes {
		m.pushes[i].e, m.pushes[i].xe = 0, 0
	}
}

// conversionStage converts, for each running push on the segment in list
// order, the minute's arrivals by the Apdex they met (MS v0.3 §8.2): q
// rises from 0 at min_apdex to 1 at the segment's adequacy; arrivals ×
// conversion × q add to the push's accumulator, whose whole part joins the
// segment now, paying at the next daily batch under anniversary billing,
// with customers_won from the push; arrivals × conversion × (1 − q) add to
// the segment's customers not won, and to the push's own count when an
// objective names it. A minute without arrivals converts nothing.
func conversionStage(m *market, s *segment, t int64, _ customers.MinuteInputs) {
	for i := range m.pushes {
		p := &m.pushes[i]
		if &m.segments[p.segment] != s {
			continue
		}
		a := p.minuteArrivals(t)
		if a <= 0 {
			continue
		}
		q := 0.0
		if p.e >= customers.MinTraffic && s.adequacy > p.p.MinApdex {
			q = min(1, max(0, (p.xe/p.e-p.p.MinApdex)/(s.adequacy-p.p.MinApdex)))
		}
		p.acc += a * p.p.Conversion * q
		s.NotWon += a * p.p.Conversion * (1 - q)
		m.countPushLost(p, a*p.p.Conversion*(1-q))
		won := int64(math.Floor(p.acc))
		if won <= 0 {
			continue
		}
		p.acc -= float64(won)
		s.Customers += won
		s.Won += won
		s.wonPush += won
		m.recordPushWon(p.origin, won)
		if s.groups != nil {
			s.groups.Join(won)
		}
		m.customersWon(t, s.ID, won, sourcePush)
	}
}

// pushOf is the parameters of the push an origin starts, ok false for an
// origin that starts none.
func (m *market) pushOf(o pushOrigin) (registry.Push, int, bool) {
	if o.kind != originEvent || o.index < 0 || o.index >= int64(len(m.events)) {
		return registry.Push{}, 0, false
	}
	ev := &m.events[o.index]
	if ev.push == nil {
		return registry.Push{}, 0, false
	}
	n := int64(1)
	if ev.background {
		n = int64(len(ev.occTicks))
	}
	if o.sub < 0 || o.sub >= n {
		return registry.Push{}, 0, false
	}
	return *ev.push, ev.target, true
}

// announceTick is when a push starting at tick is announced ahead: ahead
// before it, at tick 0 when that is not after the game's start (delegated).
func announceTick(tick int64, ahead time.Duration) int64 { return max(0, tick-clk.Seconds(ahead)) }

// dueAnnouncements adds the announcements due at tick t, derived from the
// events' known ticks: one per occurrence of a push announced ahead that
// has not fired (left out, it is not announced).
func (m *market) dueAnnouncements(t int64, q []entry) []entry {
	for i := range m.events {
		e := &m.events[i]
		if e.push == nil || e.push.Announce != registry.AnnounceAhead || e.when != nil {
			continue
		}
		ahead := clk.Seconds(e.push.Ahead)
		if !e.background {
			if e.tick >= 0 && e.outcome == EventNotFired && announceTick(e.tick, e.push.Ahead) == t {
				q = append(q, entry{kind: entryAnnouncement, seq: int64(i)})
			}
			continue
		}
		if t == 0 {
			for n, tick := range e.occTicks {
				if tick > ahead {
					break
				}
				if e.occOutcome[n] == EventNotFired {
					q = append(q, entry{kind: entryAnnouncement, seq: int64(i), gen: int64(n)})
				}
			}
			continue
		}
		if n, ok := slices.BinarySearch(e.occTicks, t+ahead); ok && e.occOutcome[n] == EventNotFired {
			q = append(q, entry{kind: entryAnnouncement, seq: int64(i), gen: int64(n)})
		}
	}
	return q
}

// announce emits, at tick t, marketing_push_announced for occurrence n of
// event i.
func (m *market) announce(i, n int, t int64) {
	e := &m.events[i]
	tick := e.tick
	if e.background {
		tick = e.occTicks[n]
	}
	m.pushAnnounced(t, m.segments[e.target].ID, m.clock.Instant(tick))
}

// pushAnnounced emits marketing_push_announced at tick t: the segment and
// the start.
func (m *market) pushAnnounced(t int64, segment string, starts time.Time) {
	m.out.Notify(t, NoticeMarketingPushAnnounced, Info,
		fmt.Sprintf("A marketing push to %s starts at %s.", segment, registry.InstantText(starts)),
		Field{Name: "segment", Value: segment}, Field{Name: "starts", Value: registry.InstantText(starts)})
}

// pushStarted emits marketing_push_started: the segment and the instant
// its last prospects arrive, at tick t.
func (m *market) pushStarted(t int64, segment string, ends time.Time) {
	m.out.Notify(t, NoticeMarketingPushStarted, Info,
		fmt.Sprintf("A marketing push to %s has started; prospects arrive until %s.", segment, registry.InstantText(ends)),
		Field{Name: "segment", Value: segment}, Field{Name: "ends", Value: registry.InstantText(ends)})
}

// hasPushes reports whether a scenario can start a push: it has a
// marketing_push event.
func hasPushes(s *scenario.Scenario) bool {
	return slices.ContainsFunc(s.Events, func(e scenario.Event) bool { return e.Kind == eventMarketingPush }) ||
		hasEffect(s, effectStartPush)
}

// pushesSection is the pushes' optional state section, present only in a
// scenario that can start one: per segment in scenario order its customers
// won from pushes, then the running pushes, length-prefixed, each its
// origin (kind, index, occurrence), segment, start tick, accumulator, E_p
// and XE_p.
var pushesSection = &optionalSection{
	name:    "marketing_pushes",
	present: hasPushes,
	encode:  func(g *Game, e *encoder) { g.market.encodePushes(e) },
	decode: func(g *Game, d *decoder) {
		for i := range g.market.pushes {
			g.removePushTrees(&g.market.pushes[i])
		}
		g.market.decodePushes(d, g.tick)
		if d.Err() != nil {
			return
		}
		// The copies' values exist before the gates and back_edges
		// sections read them.
		for i := range g.market.pushes {
			g.addPushTrees(&g.market.pushes[i])
		}
		g.layoutFlow()
	},
}

func (m *market) encodePushes(e *encoder) {
	for i := range m.segments {
		e.Int(m.segments[i].wonPush)
	}
	e.Int(int64(len(m.pushes)))
	for _, p := range m.pushes {
		e.Byte(p.origin.kind)
		e.Int(p.origin.index)
		e.Int(p.origin.sub)
		e.Int(int64(p.segment))
		e.Int(p.start)
		e.Float(p.acc)
		e.Float(p.e)
		e.Float(p.xe)
	}
}

func (m *market) decodePushes(d *decoder, tick int64) {
	if !m.decodeWonPush(d) {
		return
	}
	n := d.Count(0)
	if d.Err() != nil {
		return
	}
	m.pushes = m.pushes[:0]
	for range n {
		p, ok := m.decodePush(d, tick)
		if !ok {
			return
		}
		m.pushes = append(m.pushes, p)
	}
}

// decodeWonPush reads each segment's customers won from pushes, at most
// its customers won.
func (m *market) decodeWonPush(d *decoder) bool {
	for i := range m.segments {
		s := &m.segments[i]
		s.wonPush = d.Int()
		if d.Err() == nil && (s.wonPush < 0 || s.wonPush > s.Won) {
			d.Fail("segment %s: %d customers won from pushes of %d won", s.ID, s.wonPush, s.Won)
			return false
		}
	}
	return true
}

// decodePush reads the next running push, in a state at tick tick: started
// by its origin on its segment, running, its accumulator and integrals in
// range, after the pushes read before it in start order.
func (m *market) decodePush(d *decoder, tick int64) (push, bool) {
	var p push
	p.origin.kind = d.Enum(originOffer+1, "push origin")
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
	if !m.placePush(d, &p, seg, tick) {
		return p, false
	}
	if !(p.acc >= 0 && p.acc < 1) || !(p.e >= 0) || !(p.xe >= 0) || math.IsInf(p.e, 1) || math.IsInf(p.xe, 1) {
		d.Fail("a push's accumulator %v or integrals %v, %v out of range", p.acc, p.e, p.xe)
		return p, false
	}
	if k := len(m.pushes); k > 0 {
		last := &m.pushes[k-1]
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
func (m *market) placePush(d *decoder, p *push, seg, tick int64) bool {
	if p.origin.kind == originOffer {
		// The offers are read after this section: the consistency
		// pass checks the origin and reads the parameters.
		if seg < 0 || seg >= int64(len(m.segments)) || p.start < 0 || p.start >= tick {
			d.Fail("a push from an offer on segment %d started at tick %d", seg, p.start)
			return false
		}
		p.segment = int(seg)
	} else {
		params, target, ok := m.pushOf(p.origin)
		if !ok || seg != int64(target) {
			d.Fail("a push from origin %v on segment %d that no event starts", p.origin, seg)
			return false
		}
		p.segment, p.p = target, params
	}
	if p.origin.kind == originEvent && (p.start < 0 || p.start >= tick || tick > p.end()) {
		d.Fail("a push started at tick %d is not running at tick %d", p.start, tick)
		return false
	}
	return true
}
