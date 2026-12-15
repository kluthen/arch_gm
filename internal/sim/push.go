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

	// p is its parameters, read from its origin; out is the index of its
	// first journey in the tick's flow input, one per journey of its
	// segment. Not state.
	p   registry.Push
	out int

	// Its own copies of its segment's journeys' gates and back edges,
	// per journey of the segment (gates.go, layout_index.go): success,
	// state, 1 at its start; beta, the tick's blocked visitors' requests,
	// an output; back, per step, a back edge's caller's admitted calls of
	// the previous tick, state, 0 at its start. Nil when the scenario has
	// no gate, or no back edge.
	success, beta []float64
	back          [][]float64
}

// rate is the push's arrivals per second, prospects / duration.
func (p *push) rate() float64 { return float64(p.p.Prospects) / p.p.Duration.Seconds() }

// arrivalEnd is the tick after the last arrival: start + duration.
func (p *push) arrivalEnd() int64 { return p.start + seconds(p.p.Duration) }

// end is the first tick no visitor is left: start + duration + visit length.
func (p *push) end() int64 { return p.arrivalEnd() + seconds(p.p.VisitLength) }

// overlap is the length of [lo, hi) within [a, b).
func overlap(lo, hi, a, b int64) int64 { return max(0, min(hi, b)-max(lo, a)) }

// visitors is the visitors present at tick t: the arrival rate times the
// length of (t − visit length, t] within [start, start + duration). They
// ramp up over the first visit length and down after the last arrival
// (delegated: the spec is silent on the edges).
func (p *push) visitors(t int64) float64 {
	return p.rate() * float64(overlap(t-seconds(p.p.VisitLength), t, p.start, p.arrivalEnd()))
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

// startPush puts a push on the running list from the current tick, lays the
// flow out again with its journeys and, announced at_start, emits
// marketing_push_started.
func (g *Game) startPush(o pushOrigin, segment int, p registry.Push) {
	g.pushes = append(g.pushes, push{origin: o, segment: segment, start: g.tick, acc: 0.5, p: p})
	g.layoutFlow()
	if p.Announce == registry.AnnounceAtStart {
		ps := &g.pushes[len(g.pushes)-1]
		g.pushStarted(g.segments[segment].ID, g.clock.instant(ps.arrivalEnd()))
	}
}

// pushFlow runs at the start of the flow phase of tick t: the pushes no
// visitor is left of leave the list, the flow laid out again without them,
// then each push's journeys get their arrivals, the visitors times the
// journey's requests per customer per second, at full activity.
func (g *Game) pushFlow(t int64) {
	if len(g.pushes) == 0 {
		return
	}
	n := len(g.pushes)
	g.pushes = slices.DeleteFunc(g.pushes, func(p push) bool { return t >= p.end() })
	if len(g.pushes) != n {
		g.layoutFlow()
	}
	for i := range g.pushes {
		p := &g.pushes[i]
		v := p.visitors(t)
		s := &g.segments[p.segment]
		for k := range s.journeys {
			j := &s.journeys[k]
			if j.requires < 0 {
				g.in.Journeys[p.out+k].Arrivals = v * j.rate
				continue
			}
			d := v * j.rate
			l := d * gateShare(s.journeys, p.success, k)
			p.beta[k] = d - l
			g.in.Journeys[p.out+k].Arrivals = l
		}
	}
}

// layoutPushes appends each running push's journeys to the flow's input,
// after every active segment's, in list order: one per journey of its
// segment, on the same tree. A push laid out for the first time gets its
// own gates, at 1, and back edges, at 0.
func (g *Game) layoutPushes() {
	for i := range g.pushes {
		p := &g.pushes[i]
		p.out = len(g.in.Journeys)
		js := g.segments[p.segment].journeys
		if g.gates && p.success == nil {
			p.success, p.beta = make([]float64, len(js)), make([]float64, len(js))
			for k := range p.success {
				p.success[k] = 1
			}
		}
		if p.back == nil && hasBackEdge(js) {
			p.back = make([][]float64, len(js))
			for k := range js {
				if js[k].back != nil {
					p.back[k] = make([]float64, len(js[k].path))
				}
			}
		}
		for k := range js {
			g.layoutJourney(&js[k])
		}
	}
}

// addPushMinute adds the tick to each push's minute integrals: E_p, its
// journeys' weighted arrivals, XE_p the same times each journey's Apdex,
// over the ticks they had exposure. They count in no segment's.
func (g *Game) addPushMinute(t int64) error {
	for i := range g.pushes {
		p := &g.pushes[i]
		for k, j := range g.segments[p.segment].journeys {
			o := &g.outs[p.out+k]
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
func (g *Game) resetPushMinute() {
	for i := range g.pushes {
		g.pushes[i].e, g.pushes[i].xe = 0, 0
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
func conversionStage(g *Game, s *segment, t int64, _ customers.MinuteInputs) {
	for i := range g.pushes {
		p := &g.pushes[i]
		if &g.segments[p.segment] != s {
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
		g.countPushLost(p, a*p.p.Conversion*(1-q))
		won := int64(math.Floor(p.acc))
		if won <= 0 {
			continue
		}
		p.acc -= float64(won)
		s.Customers += won
		s.Won += won
		s.wonPush += won
		g.recordPushWon(p.origin, won)
		if s.groups != nil {
			s.groups.Join(won)
		}
		g.customersWon(s.ID, won, sourcePush)
	}
}

// pushOf is the parameters of the push an origin starts, ok false for an
// origin that starts none.
func (g *Game) pushOf(o pushOrigin) (registry.Push, int, bool) {
	if o.kind != originEvent || o.index < 0 || o.index >= int64(len(g.events)) {
		return registry.Push{}, 0, false
	}
	ev := &g.events[o.index]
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
func announceTick(tick int64, ahead time.Duration) int64 { return max(0, tick-seconds(ahead)) }

// dueAnnouncements adds the announcements due at tick t, derived from the
// events' known ticks: one per occurrence of a push announced ahead that
// has not fired (left out, it is not announced).
func (g *Game) dueAnnouncements(t int64, q []entry) []entry {
	for i := range g.events {
		e := &g.events[i]
		if e.push == nil || e.push.Announce != registry.AnnounceAhead || e.when != nil {
			continue
		}
		ahead := seconds(e.push.Ahead)
		if !e.background {
			if e.tick >= 0 && e.outcome == EventNotFired && announceTick(e.tick, e.push.Ahead) == t {
				q = append(q, entry{class: classEvent, seq: int64(i), announce: true})
			}
			continue
		}
		if t == 0 {
			for n, tick := range e.occTicks {
				if tick > ahead {
					break
				}
				if e.occOutcome[n] == EventNotFired {
					q = append(q, entry{class: classEvent, seq: int64(i), gen: int64(n), announce: true})
				}
			}
			continue
		}
		if n, ok := slices.BinarySearch(e.occTicks, t+ahead); ok && e.occOutcome[n] == EventNotFired {
			q = append(q, entry{class: classEvent, seq: int64(i), gen: int64(n), announce: true})
		}
	}
	return q
}

// announce emits marketing_push_announced for occurrence n of event i.
func (g *Game) announce(i, n int) {
	e := &g.events[i]
	tick := e.tick
	if e.background {
		tick = e.occTicks[n]
	}
	g.pushAnnounced(g.segments[e.target].ID, g.clock.instant(tick))
}

// pushAnnounced emits marketing_push_announced: the segment and the start.
func (g *Game) pushAnnounced(segment string, starts time.Time) {
	g.notify(NoticeMarketingPushAnnounced, Info,
		fmt.Sprintf("A marketing push to %s starts at %s.", segment, registry.InstantText(starts)),
		Field{"segment", segment}, Field{"starts", registry.InstantText(starts)})
}

// pushStarted emits marketing_push_started: the segment and the instant
// its last prospects arrive.
func (g *Game) pushStarted(segment string, ends time.Time) {
	g.notify(NoticeMarketingPushStarted, Info,
		fmt.Sprintf("A marketing push to %s has started; prospects arrive until %s.", segment, registry.InstantText(ends)),
		Field{"segment", segment}, Field{"ends", registry.InstantText(ends)})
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
	encode: func(g *Game, e *encoder) {
		for i := range g.segments {
			e.int(g.segments[i].wonPush)
		}
		e.int(int64(len(g.pushes)))
		for _, p := range g.pushes {
			e.byte(p.origin.kind)
			e.int(p.origin.index)
			e.int(p.origin.sub)
			e.int(int64(p.segment))
			e.int(p.start)
			e.float(p.acc)
			e.float(p.e)
			e.float(p.xe)
		}
	},
	decode: func(g *Game, d *decoder) {
		for i := range g.segments {
			s := &g.segments[i]
			s.wonPush = d.int()
			if d.err == nil && (s.wonPush < 0 || s.wonPush > s.Won) {
				d.fail("segment %s: %d customers won from pushes of %d won", s.ID, s.wonPush, s.Won)
				return
			}
		}
		n := d.count(0)
		if d.err != nil {
			return
		}
		g.pushes = g.pushes[:0]
		for range n {
			var p push
			p.origin.kind = d.enum(originOffer+1, "push origin")
			p.origin.index = d.int()
			p.origin.sub = d.int()
			seg := d.int()
			p.start = d.int()
			p.acc = d.float()
			p.e = d.float()
			p.xe = d.float()
			if d.err != nil {
				return
			}
			if p.origin.kind == originOffer {
				// The offers are read after this section: the consistency
				// pass checks the origin and reads the parameters.
				if seg < 0 || seg >= int64(len(g.segments)) || p.start < 0 || p.start >= g.tick {
					d.fail("a push from an offer on segment %d started at tick %d", seg, p.start)
					return
				}
				p.segment = int(seg)
			} else {
				params, target, ok := g.pushOf(p.origin)
				if !ok || seg != int64(target) {
					d.fail("a push from origin %v on segment %d that no event starts", p.origin, seg)
					return
				}
				p.segment, p.p = target, params
			}
			if p.origin.kind == originEvent && (p.start < 0 || p.start >= g.tick || g.tick > p.end()) {
				d.fail("a push started at tick %d is not running at tick %d", p.start, g.tick)
				return
			}
			if !(p.acc >= 0 && p.acc < 1) || !(p.e >= 0) || !(p.xe >= 0) || math.IsInf(p.e, 1) || math.IsInf(p.xe, 1) {
				d.fail("a push's accumulator %v or integrals %v, %v out of range", p.acc, p.e, p.xe)
				return
			}
			if k := len(g.pushes); k > 0 {
				last := &g.pushes[k-1]
				if p.start < last.start || (p.start == last.start && comparePushOrigins(p.origin, last.origin) <= 0) {
					d.fail("the running pushes are not in start order")
					return
				}
			}
			g.pushes = append(g.pushes, p)
		}
		g.layoutFlow()
	},
}
