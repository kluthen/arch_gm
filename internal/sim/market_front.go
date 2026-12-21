package sim

// @spec-link [[specification_sim_market_front]]
// @spec-link [[specification_segment_minute_pipeline]]
// @spec-link [[rule_segment_minute_order]]
// @spec-link [[rule_reputation]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// segmentStage is one stage of a segment's minute: it reads the segment's
// minute inputs and changes its state, emitting its own notices.
type segmentStage struct {
	name string
	run  func(m *market, i int, t int64, in customers.MinuteInputs)
}

// segmentPipeline is the per-segment minute pipeline's hook table
// (specification_segment_minute_pipeline): the only place the order of a
// segment's minute is written. A mechanic fills its stage by replacing
// that entry and no other. The stubs run today's models: satisfaction,
// churn and acquisition as the single segment's minute did; signals runs the
// segment's delay lines (signals.go); conversion converts the prospects of
// the marketing pushes on the segment (push.go).
var segmentPipeline = [...]segmentStage{
	{"satisfaction", (*market).satisfactionStage},
	{"signals", (*market).signalsStage},
	{"churn", (*market).churnStage},
	{"acquisition", (*market).acquisitionStage},
	{"conversion", (*market).conversionStage},
}

// satisfactionStage runs the satisfaction model, then a contract segment's
// accounts take the minute's R into their R_term.
func (m *market) satisfactionStage(i int, _ int64, in customers.MinuteInputs) {
	m.segs.satisfaction(i, in)
	m.acc.accumulateTerms(i, in)
}

// signalsStage runs a delayed_signals segment's signals; under signals none
// it does nothing.
func (m *market) signalsStage(i int, t int64, in customers.MinuteInputs) { m.sig.stage(i, t, in) }

// churnStage takes the customers churn lost, then emits customers_lost; an
// anniversary segment's billing-day groups follow, and a delayed_signals
// segment's unhappy leavers ask for refunds, due refund_delay after the
// minute's end.
func (m *market) churnStage(i int, t int64, in customers.MinuteInputs) {
	lost := m.segs.churn(i, t, in)
	if lost.Unhappy+lost.Other > 0 {
		m.sig.requestRefunds(i, lost.Unhappy, t)
	}
}

// acquisitionStage adds the customers won, at the company's reputation as
// it is now, then emits customers_won.
func (m *market) acquisitionStage(i int, t int64, in customers.MinuteInputs) {
	m.segs.acquisition(i, t, in)
}

// segmentsMinute recovers the company's reputation by a minute, then runs
// every active segment's minute, segment by segment in scenario order, each
// its whole minute: its customer-minutes of bad service from its own felt
// Apdex, then the pipeline's stages in order. What one segment's stage does
// to the reputation reaches the segments after it the same minute. shocks
// are each segment's data losses' shocks, by index, nil for none.
func (m *market) segmentsMinute(t int64, shocks [][]float64) error {
	if err := m.segs.recoverReputation(t); err != nil {
		return err
	}
	m.sig.begin(t)
	for i := range m.segs.Len() {
		if !m.segs.seg(i).Active() {
			continue
		}
		var own []float64
		if shocks != nil {
			own = shocks[i]
		}
		in := m.segs.inputs(i, own)
		if err := m.segs.noteBadService(i, t, in); err != nil {
			return err
		}
		for _, st := range segmentPipeline {
			st.run(m, i, t, in)
		}
		if err := m.segs.checkFinite(i, t); err != nil {
			return err
		}
	}
	return nil
}

// activateSegment activates segment i at tick tick, offer k's effect: the
// market's part of activateSegment, the segment telling tr its trees are on.
// A contract segment's accounts wait for their first term, starting at the
// next 00:00 UTC; any other segment's initial customers join at once.
func (m *market) activateSegment(i, k int, tick int64, tr *traffic.Traffic) {
	if s := m.segs.seg(i); s.Active() {
		panic(fmt.Sprintf("sim: offer %s activates segment %s, already active", m.offerID(&m.offers[k]), s.ID))
	}
	m.segs.activate(i, tick, tr)
	if m.acc.isContract(i) {
		m.acc.activateSegment(i, tick)
	}
}
