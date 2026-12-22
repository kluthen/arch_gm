package market

// @spec-link [[specification_sim_market_front]]
// @spec-link [[rule_segment_minute_order]]

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/detmath"
	"github.com/kluthen/arch_gm/internal/flow"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/notice"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// recoverReputation recovers the company's reputation by a minute, the
// first stage of the market's minute at tick t.
// @spec-link [[rule_reputation]]
func (ss *segments) recoverReputation(t int64) error {
	ss.reputation.Minute()
	return detmath.CheckFinite(t, "minute", "reputation", ss.reputation.Level)
}

// inputs are segment i's minute inputs, the data losses' shocks on its call
// trees (durability's) included, nil for none.
func (ss *segments) inputs(i int, shocks []float64) customers.MinuteInputs {
	in := ss.list[i].minuteInputs()
	in.Losses = shocks
	return in
}

// noteBadService adds to segment i's customer-minutes of bad service the
// customers active in a minute whose Apdex was below its adequacy, from its
// own felt Apdex.
func (ss *segments) noteBadService(i int, t int64, in customers.MinuteInputs) error {
	s := &ss.list[i]
	if in.HasTraffic() && in.Apdex() < s.adequacy {
		s.badMinutes += float64(s.Customers) * in.ActiveShare()
		if !detmath.IsFinite(s.badMinutes) {
			return detmath.CheckFinite(t, "minute", "segment "+s.ID+" customer-minutes of bad service", s.badMinutes)
		}
	}
	return nil
}

// satisfaction runs segment i's satisfaction model for the minute.
// @spec-link [[specification_segment_minute_pipeline]]
func (ss *segments) satisfaction(i int, in customers.MinuteInputs) { ss.list[i].SatisfactionMinute(in) }

// churn takes the customers churn lost from segment i, then emits
// customers_lost; an anniversary segment's billing-day groups follow. It
// returns what was lost.
// @spec-link [[specification_segment_minute_pipeline]]
func (ss *segments) churn(i int, t int64, in customers.MinuteInputs) customers.Lost {
	s := &ss.list[i]
	lost := s.ChurnMinute(in)
	if n := lost.Unhappy + lost.Other; n > 0 {
		ss.customersLost(t, s.ID, lost.Unhappy, lost.Other)
		if s.groups != nil {
			s.groups.Leave(n)
		}
	}
	return lost
}

// acquisition adds the customers segment i won, at the company's reputation
// as it is now, then emits customers_won; an anniversary segment's sign-ups
// join its groups.
// @spec-link [[specification_segment_minute_pipeline]]
// @spec-link [[rule_reputation]]
func (ss *segments) acquisition(i int, t int64, in customers.MinuteInputs) {
	s := &ss.list[i]
	in.Reputation = ss.reputation.Level
	won := s.AcquisitionMinute(in)
	if s.groups != nil {
		s.groups.Join(won)
	}
	if won > 0 {
		ss.customersWon(t, s.ID, won, sourceAcquisition)
	}
}

// checkFinite refuses a figure of segment i that is not finite after its
// minute.
func (ss *segments) checkFinite(i int, t int64) error { return ss.list[i].CheckFinite(t) }

// customersLost emits customers_lost for a minute in which customers left,
// with the count by cause.
func (ss *segments) customersLost(t int64, segment string, unhappy, other int64) {
	ss.out.Notify(t, NoticeCustomersLost, notice.Warning,
		fmt.Sprintf("%s cancelled their subscription: %d unhappy with the service, %d for other reasons.",
			CustomersText(unhappy+other), unhappy, other),
		Field{Name: "segment", Value: segment}, Field{Name: "unhappy", Value: intText(unhappy)}, Field{Name: "other", Value: intText(other)})
}

// customersWon emits customers_won for a minute in which customers joined,
// from acquisition or from a marketing push. In a scenario that can start a
// push it gives their source; without, the notice is v0.1's exactly.
func (ss *segments) customersWon(t int64, segment string, count int64, source string) {
	text := CustomersText(count) + " subscribed."
	if source == sourcePush {
		text = CustomersText(count) + " subscribed, from the marketing push."
	}
	fields := []Field{{Name: "segment", Value: segment}, {Name: "count", Value: intText(count)}}
	if ss.pushNotices {
		fields = append(fields, Field{Name: "source", Value: source})
	}
	ss.out.Notify(t, NoticeCustomersWon, notice.Info, text, fields...)
}

// recordMinute keeps each journey's minute Apdex and error rate before the
// minute layer empties the integrals.
func (ss *segments) recordMinute() {
	for i := range ss.list {
		for k := range ss.list[i].journeys {
			j := &ss.list[i].journeys[k]
			j.last = JourneyMinute{Traffic: j.e >= customers.MinTraffic, E: j.e, Xe: j.xe, Blocked: j.blocked}
			if j.last.Traffic {
				j.last.Apdex = j.xe / j.e
				j.last.ErrorRate = j.errE / j.e
			}
		}
	}
}

// resetMinute empties every minute integral for the next minute.
// @spec-link [[specification_segment_minute_integrals]]
func (ss *segments) resetMinute() {
	for i := range ss.list {
		s := &ss.list[i]
		s.asum = 0
		for k := range s.journeys {
			j := &s.journeys[k]
			j.e, j.xe, j.errE, j.blocked = 0, 0, 0, 0
		}
	}
}

// askDemands asks traffic, at the instant now, for every journey of every
// active segment its demand of the tick: the segment's people times the
// journey's rate times the segment's activity. The first active segment's
// activity is the one the flow copies into its outputs.
func (ss *segments) askDemands(now time.Time, tr *traffic.Traffic) {
	first := true
	for i := range ss.list {
		s := &ss.list[i]
		if !s.active {
			continue
		}
		s.activity = s.ActivityAt(now)
		if first {
			tr.SetActivity(s.activity)
			first = false
		}
		for k := range s.journeys {
			j := &s.journeys[k]
			j.demand(tr, float64(s.people())*j.rate*s.activity)
		}
	}
}

// demand asks traffic for the journey its demand d of the tick: d itself
// without a requirement; with one, d · m_j, the rest kept as the journey's
// blocked requests β_j.
// @spec-link [[rule_journey_requires_another]]
func (j *journey) demand(tr *traffic.Traffic, d float64) { j.beta = tr.Ask(j.tree, d) }

// addMinute adds the tick to the segments' minute integrals: per journey
// its arrivals, Apdex and error sums over the ticks it had arrivals; per
// active segment its own activity. A NaN or an infinity is an error naming
// the tick.
//
// @spec-link [[entity_flow_minute_integrals]]
// @spec-link [[specification_segment_minute_integrals]]
// @spec-link [[rule_segment_feels_weighted_journeys]]
func (ss *segments) addMinute(t int64, tr *traffic.Traffic) error {
	for i := range ss.list {
		s := &ss.list[i]
		if !s.active {
			continue
		}
		s.asum += s.activity
		for k := range s.journeys {
			j := &s.journeys[k]
			j.addJourneyMinute(tr.Result(j.tree))
			for _, q := range [...]struct {
				name string
				v    float64
			}{{"E", j.e}, {"XE", j.xe}, {"ErrE", j.errE}} {
				if !detmath.IsFinite(q.v) {
					return detmath.CheckFinite(t, flow.Layer, "segment "+s.ID+" minute integral "+q.name, q.v)
				}
			}
		}
		if !detmath.IsFinite(s.asum) {
			return detmath.CheckFinite(t, flow.Layer, "segment "+s.ID+" minute integral Asum", s.asum)
		}
	}
	return nil
}

// addJourneyMinute adds the tick to journey j's minute integrals from its
// output o: over the ticks it had arrivals, Σ λ_j, Σ λ_j · X_j and
// Σ λ_j · err_j; a journey that requires another adds its blocked requests
// as failed ones, e_j += λ_1 + β_j, errE_j += λ_1 · err_j + β_j, and to its
// blocked count.
// @spec-link [[specification_segment_minute_integrals]]
func (j *journey) addJourneyMinute(o *flow.Output) {
	if j.requires < 0 {
		if o.Exposure {
			j.e += o.Arrivals
			j.xe += o.Arrivals * o.Apdex
			j.errE += o.Arrivals * o.ErrorRate
		}
		return
	}
	l, x, er := 0.0, 0.0, 0.0
	if o.Exposure {
		l, x, er = o.Arrivals, o.Apdex, o.ErrorRate
	}
	j.e += l + j.beta
	j.xe += l * x
	j.errE += l*er + j.beta
	j.blocked += j.beta
}

// buildJourneys reads a segment's journeys, their call trees and what each
// requires. A step's box is one of the scenario's, by boxIndex, its caller
// an earlier step; a box may be on a tree more than once.
// @spec-link [[rule_journey_requires_another]]
func buildJourneys(seg *segment, id string, js []registry.Journey, boxIndex func(id string) (int, bool)) error {
	if len(js) == 0 {
		return fmt.Errorf("sim: segment %s: no journey", id)
	}
	for _, rj := range js {
		j := journey{
			id: rj.ID, weight: rj.Weight, rate: rj.RequestsPerCustomerPerSecond,
			apdexT: rj.ApdexT.Seconds(), timeout: rj.Timeout.Seconds(),
			requires: rj.Requires,
		}
		if j.requires >= len(js) {
			return fmt.Errorf("sim: segment %s: journey %q requires journey %d of %d", id, rj.ID, j.requires+1, len(js))
		}
		for n, st := range rj.Steps {
			b, ok := boxIndex(st.Box)
			if !ok {
				return fmt.Errorf("sim: segment %s: journey step %d: unknown box %q", id, n+1, st.Box)
			}
			if st.Caller >= n || (n > 0 && st.Caller < 0) {
				return fmt.Errorf("sim: segment %s: journey step %d: caller %d is not an earlier step", id, n+1, st.Caller+1)
			}
			calls := float64(st.Calls)
			if n == 0 {
				calls = 1
			}
			j.path = append(j.path, traffic.StepCosts(pathStep{Box: b, CPU: st.CPUms / 1000, Calls: calls, Caller: st.Caller}, st))
		}
		if len(j.path) == 0 {
			return fmt.Errorf("sim: segment %s: a journey has no step", id)
		}
		seg.journeys = append(seg.journeys, j)
	}
	return nil
}

// addTrees describes every segment's journeys to traffic, in group, active
// or not, in scenario then file order, and what each journey requires,
// each segment saying whether its trees are on.
func (ss *segments) addTrees(tr *traffic.Traffic, group traffic.Group) {
	for i := range ss.list {
		s := &ss.list[i]
		js := s.journeys
		for k := range js {
			js[k].tree = tr.Add(group, callTree{ApdexT: js[k].apdexT, Timeout: js[k].timeout, Path: js[k].path, OwnsBoxes: true})
		}
		for k := range js {
			if r := js[k].requires; r >= 0 {
				tr.Require(js[k].tree, js[r].tree)
			}
		}
		s.treesOn(tr)
	}
}

// meterOrder is the order the boxes' minute sums are kept and encoded in:
// the boxes as the segments' journeys first reach them, in scenario then
// file then step order (the server before the database), then any other
// box in scenario order, boxes being how many there are.
func (ss *segments) meterOrder(boxes int) []int {
	var order []int
	placed := make([]bool, boxes)
	for i := range ss.list {
		for _, j := range ss.list[i].journeys {
			for _, st := range j.path {
				if !placed[st.Box] {
					placed[st.Box] = true
					order = append(order, st.Box)
				}
			}
		}
	}
	for b := range boxes {
		if !placed[b] {
			order = append(order, b)
		}
	}
	return order
}

// anniversaryBills settles, at instant at, each anniversary segment's
// customers due that day and its sign-ups: their bills, in scenario order.
func (ss *segments) anniversaryBills(at time.Time) []ledger.AnniversaryBill {
	var anniversary []ledger.AnniversaryBill
	for i := range ss.list {
		s := &ss.list[i]
		if s.groups == nil {
			continue
		}
		if n := s.groups.Settle(at); n > 0 {
			anniversary = append(anniversary, ledger.AnniversaryBill{ID: s.ID, Customers: n, Price: s.plan.Price, Yearly: s.plan.Yearly})
		}
	}
	return anniversary
}

// monthlyBills is what each segment billed on the 1st pays: every active
// segment but the anniversary ones.
func (ss *segments) monthlyBills() []ledger.SegmentBill {
	bills := make([]ledger.SegmentBill, 0, len(ss.list))
	for i := range ss.list {
		s := &ss.list[i]
		if s.groups == nil && !s.isContract && s.active {
			bills = append(bills, ledger.SegmentBill{ID: s.ID, Customers: s.Customers, PricePerMonth: s.spec.PricePerMonth})
		}
	}
	return bills
}
