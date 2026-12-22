package market

// @spec-link [[req_marketing_pushes]]
// @spec-link [[specification_push_prospects_lost_count]]

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"time"

	clk "github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/notice"
	"github.com/kluthen/arch_gm/internal/sim/traffic"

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

// PushOriginKind is the kind of a push's origin.
// @spec-link [[specification_sim_market_api]]
type PushOriginKind uint8

// The kinds of a push's origin, numbered as the encoding writes them.
const (
	OriginEvent PushOriginKind = iota // a marketing_push event or one of its occurrences
	// OriginOffer is the origin of a push an accepted offer's start_push
	// started: its index is the offer's in the list, its sub the effect's in
	// the offer.
	OriginOffer
)

// PushOrigin is what started a push: event index, occurrence n (0 for an
// event that is not background). Its parameters are read from there.
type PushOrigin struct {
	kind  PushOriginKind
	index int64
	sub   int64
}

// NewPushOrigin is the origin of kind kind, index index and occurrence sub.
func NewPushOrigin(kind PushOriginKind, index, sub int64) PushOrigin {
	return PushOrigin{kind: kind, index: index, sub: sub}
}

func comparePushOrigins(a, b PushOrigin) int {
	return cmp.Or(cmp.Compare(a.kind, b.kind), cmp.Compare(a.index, b.index), cmp.Compare(a.sub, b.sub))
}

// push is one running marketing push (specification_marketing_push_state).
type push struct {
	origin  PushOrigin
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
func (p *push) journeys(segs *segments) []journey { return segs.seg(p.segment).Journeys() }

// setTrees gives the push its copies' handles, one per journey of its
// segment, and room for their blocked visitors' requests.
func (p *push) setTrees(trees []handle) {
	p.trees, p.beta = trees, make([]float64, len(trees))
}

// dropTrees forgets the push's copies, handed back to the flow's plan.
func (p *push) dropTrees() []handle {
	t := p.trees
	p.trees = nil
	return t
}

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
// @spec-link [[specification_marketing_push_state]]
func (p *push) visitors(t int64) float64 {
	return p.rate() * float64(overlap(t-clk.Seconds(p.p.VisitLength), t, p.start, p.arrivalEnd()))
}

// minuteArrivals is the prospects who arrived in the minute that ends at
// tick t: the arrival rate times the minute's overlap with
// [start, start + duration).
func (p *push) minuteArrivals(t int64) float64 {
	return p.rate() * float64(overlap(t+1-secondsPerMinute, t+1, p.start, p.arrivalEnd()))
}

// pushes are the marketing pushes: the running ones in start order
// (specification_marketing_push_state), the prospects not won of the ones
// the objectives name (specification_push_prospects_lost_count), and the
// pushes' own minute: their visitors, their integrals, their conversion,
// their announcements and their save. notices says the scenario can start
// one, so customers_won gives its source. It reads the segments, and the
// offers that started some, through pointers handed once; the coordinator
// lays the pushes' trees out and is never reached from here.
// @spec-link [[specification_sim_market_front]]
type pushes struct {
	list    []push
	notices bool
	// lost are the prospects not won of the pushes the objectives name, in
	// event order.
	lost []pushLost

	// Its ports, handed once when the game is built, never encoded.
	segs   *segments
	offers *offers
	sc     *scenario.Scenario
	clock  clock
	out    *noticeOutbox
	reads  Reads
	events EventBook
	// ahead are the indexes, in file order, of the events among the first
	// covered whose push is announced ahead and that are not conditional,
	// taken at the hand-over: both are fixed once built. Derived, never
	// encoded.
	ahead   []int
	covered int
}

// Open hands the pushes their ports (the events excepted, built later).
// @spec-link [[specification_sim_market_front]]
func (ps *pushes) open(segs *segments, offers *offers, sc *scenario.Scenario, c clock, out *noticeOutbox, reads Reads) {
	ps.segs, ps.offers, ps.sc, ps.clock, ps.out, ps.reads = segs, offers, sc, c, out, reads
	ps.notices = HasPushes(sc)
}

// HandEvents hands the pushes the scenario's events, once built, and keeps
// which of them are announced ahead.
// @spec-link [[specification_sim_market_api]]
func (ps *pushes) handEvents(events EventBook) {
	ps.events, ps.ahead, ps.covered = events, nil, events.Len()
	for i := range ps.covered {
		if announcedAhead(events.Event(i)) {
			ps.ahead = append(ps.ahead, i)
		}
	}
}

// announcedAhead reports whether an event's push is announced ahead: a
// conditional event's tick is decided during the game, so it is not.
func announcedAhead(e Event) bool {
	return e.Push != nil && e.Push.Announce == registry.AnnounceAhead && !e.Conditional
}

// start puts a push on the running list from tick t, and returns it.
func (ps *pushes) start(o PushOrigin, segment int, p registry.Push, t int64) *push {
	ps.list = append(ps.list, push{origin: o, segment: segment, start: t, acc: 0.5, p: p})
	return &ps.list[len(ps.list)-1]
}

// startedAtStart emits, at tick t, marketing_push_started for the push
// just started when it is announced at_start.
func (ps *pushes) startedAtStart(t int64) {
	p := &ps.list[len(ps.list)-1]
	if p.p.Announce == registry.AnnounceAtStart {
		ps.pushStarted(t, ps.segs.seg(p.segment).ID, ps.clock.Instant(p.arrivalEnd()))
	}
}

// addTrees adds push p's copies of its segment's journeys to the end of group
// in tr's plan, each on its journey's tree and gated as its journey is, by
// p's own copies.
func (ps *pushes) addTrees(p *push, tr *traffic.Traffic, group traffic.Group) {
	js := p.journeys(ps.segs)
	trees := make([]handle, len(js))
	for k := range js {
		trees[k] = tr.Add(group, callTree{ApdexT: js[k].ApdexT(), Timeout: js[k].Timeout(), Path: js[k].Path()})
	}
	for k := range js {
		if r := js[k].Requires(); r >= 0 {
			tr.Require(trees[k], trees[r])
		}
	}
	p.setTrees(trees)
}

// removeTrees takes push p's copies out of tr's plan.
func (ps *pushes) removeTrees(p *push, tr *traffic.Traffic) {
	for _, h := range p.dropTrees() {
		tr.Remove(h)
	}
}

// removeAllTrees takes every running push's copies out of tr's plan.
func (ps *pushes) removeAllTrees(tr *traffic.Traffic) {
	for i := range ps.list {
		ps.removeTrees(&ps.list[i], tr)
	}
}

// addAllTrees adds every running push's copies to tr's plan, in group.
func (ps *pushes) addAllTrees(tr *traffic.Traffic, group traffic.Group) {
	for i := range ps.list {
		ps.addTrees(&ps.list[i], tr, group)
	}
}

// finish takes the pushes no visitor is left of at tick t off the list,
// their copies out of tr's plan first. With no push running it does nothing.
func (ps *pushes) finish(t int64, tr *traffic.Traffic) {
	if len(ps.list) == 0 {
		return
	}
	for i := range ps.list {
		if p := &ps.list[i]; t >= p.end() {
			ps.removeTrees(p, tr)
		}
	}
	ps.list = slices.DeleteFunc(ps.list, func(p push) bool { return t >= p.end() })
}

// arrivals asks traffic for each running push's journeys' arrivals at
// tick t: the visitors times the journey's requests per customer per
// second, gated by the push's own copies, the blocked part kept in beta.
// @spec-link [[rule_push_visitors_are_not_customers]]
func (ps *pushes) arrivals(t int64, tr *traffic.Traffic) {
	for i := range ps.list {
		p := &ps.list[i]
		v := p.visitors(t)
		for k, j := range p.journeys(ps.segs) {
			p.beta[k] = tr.Ask(p.trees[k], v*j.Rate())
		}
	}
}

// addMinute adds the tick to each push's minute integrals: E_p, its
// journeys' weighted arrivals, XE_p the same times each journey's Apdex,
// over the ticks they had exposure, read from each copy's result in tr.
// They count in no segment's.
// @spec-link [[rule_push_visitors_are_not_customers]]
func (ps *pushes) addMinute(t int64, tr *traffic.Traffic) error {
	for i := range ps.list {
		p := &ps.list[i]
		for k, j := range p.journeys(ps.segs) {
			o := tr.Result(p.trees[k])
			if j.Requires() >= 0 {
				// Blocked visitors' requests fail: in E_p, not in XE_p.
				l, x := 0.0, 0.0
				if o.Exposure {
					l, x = o.Arrivals, o.Apdex
				}
				p.e += j.Weight() * (l + p.beta[k])
				p.xe += j.Weight() * l * x
				continue
			}
			if o.Exposure {
				p.e += j.Weight() * o.Arrivals
				p.xe += j.Weight() * o.Arrivals * o.Apdex
			}
		}
		if !detmath.IsFinite(p.e) || !detmath.IsFinite(p.xe) {
			return detmath.CheckFinite(t, flow.Layer, "marketing push minute integrals", p.e+p.xe)
		}
	}
	return nil
}

// resetMinute empties the pushes' minute integrals for the next minute.
func (ps *pushes) resetMinute() {
	for i := range ps.list {
		ps.list[i].e, ps.list[i].xe = 0, 0
	}
}

// convert converts, for each running push on the segment in list
// order, the minute's arrivals by the Apdex they met (MS v0.3 §8.2): q
// rises from 0 at min_apdex to 1 at the segment's adequacy; arrivals ×
// conversion × q add to the push's accumulator, whose whole part joins the
// segment now, paying at the next daily batch under anniversary billing,
// with customers_won from the push; arrivals × conversion × (1 − q) add to
// the segment's customers not won, and to the push's own count when an
// objective names it. A minute without arrivals converts nothing.
// @spec-link [[rule_push_conversion_by_service_quality]]
func (ps *pushes) convert(seg int, t int64, _ customers.MinuteInputs) {
	s := ps.segs.seg(seg)
	for i := range ps.list {
		p := &ps.list[i]
		if p.segment != seg {
			continue
		}
		a := p.minuteArrivals(t)
		if a <= 0 {
			continue
		}
		q := 0.0
		if p.e >= customers.MinTraffic && s.Adequacy() > p.p.MinApdex {
			q = min(1, max(0, (p.xe/p.e-p.p.MinApdex)/(s.Adequacy()-p.p.MinApdex)))
		}
		p.acc += a * p.p.Conversion * q
		s.NotWon += a * p.p.Conversion * (1 - q)
		ps.countLost(p, a*p.p.Conversion*(1-q))
		won := int64(math.Floor(p.acc))
		if won <= 0 {
			continue
		}
		p.acc -= float64(won)
		ps.segs.addPushWon(seg, won)
		ps.recordWon(p.origin, won)
		ps.segs.customersWon(t, s.ID, won, sourcePush)
	}
}

// pushOf is the parameters of the push an origin starts, ok false for an
// origin that starts none.
func (ps *pushes) pushOf(o PushOrigin) (registry.Push, int, bool) {
	if o.kind != OriginEvent || o.index < 0 || o.index >= int64(ps.events.Len()) {
		return registry.Push{}, 0, false
	}
	ev := ps.events.Event(int(o.index))
	if ev.Push == nil {
		return registry.Push{}, 0, false
	}
	n := int64(1)
	if ev.Background {
		n = int64(len(ev.OccTicks))
	}
	if o.sub < 0 || o.sub >= n {
		return registry.Push{}, 0, false
	}
	return *ev.Push, ev.Target, true
}

// AnnounceTick is when a push starting at tick is announced ahead: ahead
// before it, at tick 0 when that is not after the game's start (delegated).
func AnnounceTick(tick int64, ahead time.Duration) int64 { return max(0, tick-clk.Seconds(ahead)) }

// dueAnnouncements adds the announcements due at tick t, derived from the
// events' known ticks: one per occurrence of a push announced ahead that
// has not fired (left out, it is not announced), each told to add as the
// event's index and the occurrence's. It reads the events kept at the
// hand-over, then every one added since, in file order; a view's read, it
// keeps nothing.
func (ps *pushes) dueAnnouncements(t int64, add func(seq, gen int64)) {
	for _, i := range ps.ahead {
		ps.dueOf(i, ps.events.Event(i), t, add)
	}
	for i := ps.covered; i < ps.events.Len(); i++ {
		if e := ps.events.Event(i); announcedAhead(e) {
			ps.dueOf(i, e, t, add)
		}
	}
}

// dueOf adds the announcements due at tick t of event i, e, whose push is
// announced ahead.
func (ps *pushes) dueOf(i int, e Event, t int64, add func(seq, gen int64)) {
	ahead := clk.Seconds(e.Push.Ahead)
	if !e.Background {
		if e.Tick >= 0 && e.NotFired && AnnounceTick(e.Tick, e.Push.Ahead) == t {
			add(int64(i), 0)
		}
		return
	}
	if t == 0 {
		for n, tick := range e.OccTicks {
			if tick > ahead {
				break
			}
			if ps.events.OccurrenceNotFired(i, n) {
				add(int64(i), int64(n))
			}
		}
		return
	}
	if n, ok := slices.BinarySearch(e.OccTicks, t+ahead); ok && ps.events.OccurrenceNotFired(i, n) {
		add(int64(i), int64(n))
	}
}

// announce emits, at tick t, marketing_push_announced for occurrence n of
// event i.
func (ps *pushes) announce(i, n int, t int64) {
	e := ps.events.Event(i)
	tick := e.Tick
	if e.Background {
		tick = e.OccTicks[n]
	}
	ps.pushAnnounced(t, ps.segs.seg(e.Target).ID, ps.clock.Instant(tick))
}

// pushAnnounced emits marketing_push_announced at tick t: the segment and
// the start.
// @spec-link [[rule_push_announcement]]
func (ps *pushes) pushAnnounced(t int64, segment string, starts time.Time) {
	ps.out.Notify(t, NoticeMarketingPushAnnounced, notice.Info,
		fmt.Sprintf("A marketing push to %s starts at %s.", segment, registry.InstantText(starts)),
		Field{Name: "segment", Value: segment}, Field{Name: "starts", Value: registry.InstantText(starts)})
}

// pushStarted emits marketing_push_started: the segment and the instant
// its last prospects arrive, at tick t.
// @spec-link [[rule_push_announcement]]
func (ps *pushes) pushStarted(t int64, segment string, ends time.Time) {
	ps.out.Notify(t, NoticeMarketingPushStarted, notice.Info,
		fmt.Sprintf("A marketing push to %s has started; prospects arrive until %s.", segment, registry.InstantText(ends)),
		Field{Name: "segment", Value: segment}, Field{Name: "ends", Value: registry.InstantText(ends)})
}

// HasPushes reports whether a scenario can start a push: it has a
// marketing_push event.
func HasPushes(s *scenario.Scenario) bool {
	return slices.ContainsFunc(s.Events, func(e scenario.Event) bool { return e.Kind == eventMarketingPush }) ||
		HasEffect(s, EffectStartPush)
}

// recordWon counts customers won by a push from an event, for the
// validator's reads.
func (ps *pushes) recordWon(o PushOrigin, won int64) {
	if o.kind != OriginEvent {
		return
	}
	ps.reads.AddPushWon(o.index, won)
}
