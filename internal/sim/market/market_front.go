package market

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// segmentStage is one stage of a segment's minute: it reads the segment's
// minute inputs and changes its state, emitting its own notices.
type segmentStage struct {
	name string
	run  func(m *Market, i int, t int64, in customers.MinuteInputs)
}

// segmentPipeline is the per-segment minute pipeline's hook table
// (specification_segment_minute_pipeline): the only place the order of a
// segment's minute is written. A mechanic fills its stage by replacing
// that entry and no other. The stubs run today's models: satisfaction,
// churn and acquisition as the single segment's minute did; signals runs the
// segment's delay lines (signals.go); conversion converts the prospects of
// the marketing pushes on the segment (push.go).
// @spec-link [[specification_sim_market_front]]
// @spec-link [[specification_segment_minute_pipeline]]
// @spec-link [[rule_segment_minute_order]]
var segmentPipeline = [...]segmentStage{
	{"satisfaction", satisfactionStage},
	{"signals", signalsStage},
	{"churn", churnStage},
	{"acquisition", acquisitionStage},
	{"conversion", conversionStage},
}

// satisfactionStage runs the satisfaction model, then a contract segment's
// accounts take the minute's R into their R_term.
func satisfactionStage(m *Market, i int, _ int64, in customers.MinuteInputs) {
	m.segs.satisfaction(i, in)
	m.acc.accumulateTerms(i, in)
}

// signalsStage runs a delayed_signals segment's signals; under signals none
// it does nothing.
func signalsStage(m *Market, i int, t int64, in customers.MinuteInputs) { m.sig.stage(i, t, in) }

// churnStage takes the customers churn lost, then emits customers_lost; an
// anniversary segment's billing-day groups follow, and a delayed_signals
// segment's unhappy leavers ask for refunds, due refund_delay after the
// minute's end.
func churnStage(m *Market, i int, t int64, in customers.MinuteInputs) {
	lost := m.segs.churn(i, t, in)
	if lost.Unhappy+lost.Other > 0 {
		m.sig.requestRefunds(i, lost.Unhappy, t)
	}
}

// acquisitionStage adds the customers won, at the company's reputation as
// it is now, then emits customers_won.
func acquisitionStage(m *Market, i int, t int64, in customers.MinuteInputs) {
	m.segs.acquisition(i, t, in)
}

// SegmentsMinute recovers the company's reputation by a minute, then runs
// every active segment's minute, segment by segment in scenario order, each
// its whole minute: its customer-minutes of bad service from its own felt
// Apdex, then the pipeline's stages in order. What one segment's stage does
// to the reputation reaches the segments after it the same minute. shocks
// are each segment's data losses' shocks, by index, nil for none.
// @spec-link [[specification_sim_market_front]]
// @spec-link [[specification_segment_minute_pipeline]]
// @spec-link [[rule_segment_minute_order]]
// @spec-link [[rule_reputation]]
func (m *Market) SegmentsMinute(t int64, shocks [][]float64) error {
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

// SettleAnniversary settles each anniversary segment's groups due at the
// instant at and gives what they pay: the tick's command, before the batch.
func (m *Market) SettleAnniversary(at time.Time) []ledger.AnniversaryBill {
	return m.segs.anniversaryBills(at)
}

// ActivateSegment activates segment i at tick tick, offer k's effect: the
// market's part of activateSegment, the segment telling tr its trees are on.
// A contract segment's accounts wait for their first term, starting at the
// next 00:00 UTC; any other segment's initial customers join at once.
func (m *Market) ActivateSegment(i, k int, tick int64, tr *traffic.Traffic) {
	if s := m.segs.seg(i); s.Active() {
		panic(fmt.Sprintf("sim: offer %s activates segment %s, already active", m.ofr.idOf(k), s.ID))
	}
	m.segs.activate(i, tick, tr)
	if m.acc.isContract(i) {
		m.acc.activateSegment(i, tick)
	}
}

// conversionStage converts the prospects of the marketing pushes on the
// segment.
func conversionStage(m *Market, i int, t int64, in customers.MinuteInputs) { m.psh.convert(i, t, in) }

// CheckBroughtSegments checks, once the offers are read, every segment's
// active flag against the activations the accepted offers made, and each
// contract segment's accounts an offer brought: the added ones in
// acceptance then effect order, each waiting for, or past, its first term's
// start at the next 00:00 UTC after its acceptance or its segment's
// activation. It derives each segment's won_offer and checks it against
// won.
func (m *Market) CheckBroughtSegments(tick int64) error {
	n := m.segs.Len()
	activated := make([]int64, n)
	for i := range activated {
		activated[i] = -1
	}
	added := make([][][2]int64, n)
	for _, k := range m.ofr.byRank() {
		answered, event := m.ofr.answeredAt(k), m.ofr.eventOf(k)
		for n, ev := range m.ofr.termsOf(k).Effects {
			switch ev.Kind {
			case effectActivateSegment:
				activated[m.ofr.segmentByID(ev.Params["segment"].Text)] = answered
			case EffectAddAccount:
				i := m.ofr.segmentByID(ev.Params["segment"].Text)
				added[i] = append(added[i], [2]int64{int64(event), int64(n)})
			}
		}
	}
	for i := range n {
		s := m.segs.seg(i)
		if want := s.AtStart() || activated[i] >= 0; s.Active() != want {
			return fmt.Errorf("segment %s: active %t, and the offers accepted make it %t", s.ID, s.Active(), want)
		}
		m.segs.setWonOffer(i, 0)
		if !m.acc.isContract(i) {
			if activated[i] >= 0 {
				m.segs.setWonOffer(i, s.Spec().InitialCustomers)
			}
		} else if err := m.checkBroughtAccounts(i, activated[i], added[i], tick); err != nil {
			return fmt.Errorf("segment %s: %v", s.ID, err)
		}
		if s.WonOffer()+s.WonPush() > s.Won {
			return fmt.Errorf("segment %s: %d customers from offers and %d from pushes, of %d won", s.ID, s.WonOffer(), s.WonPush(), s.Won)
		}
	}
	m.acc.planContract()
	return nil
}

// checkBroughtAccounts checks a contract segment's accounts an offer
// brought: its file accounts when activated at tick activated (−1 for
// never), then those offers added, origins as added lists them. The first
// terms' starts are the offers' to say: the file accounts' follow the
// activation, an added account's its offer's answer.
func (m *Market) checkBroughtAccounts(i int, activated int64, added [][2]int64, tick int64) error {
	addedFirst := make([]int64, len(added))
	for n, o := range added {
		addedFirst[n] = m.acc.nextMidnight(m.ofr.answeredAt(m.ofr.offerOf(int(o[0]))))
	}
	fileFirst := int64(-1)
	if activated >= 0 {
		fileFirst = m.acc.nextMidnight(activated)
	}
	return m.acc.save().checkBroughtAccounts(i, fileFirst, added, addedFirst, tick)
}
