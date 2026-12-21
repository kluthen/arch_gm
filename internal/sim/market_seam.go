package sim

// The market's test seam (spec D611, specification_sim_market_api): what the
// tests ask of the market's types and the states they set by hand, through
// handles and methods, never through the types' fields. A handle holds the
// type's pointer out of the tests' reach; the Force methods are plain writes
// only test files call, held by TestNoGameCodeCallsAForce.
//
// @spec-link [[specification_sim_market_api]]

import (
	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/registry"
)

// SegCount is the number of segments.
func (m *market) SegCount() int { return m.Segs.Len() }

// Seg is segment i's handle.
func (m *market) Seg(i int) SegSeam { return m.Segs.Seam(i) }

// NextContract is the tick the contract step is next due at, −1 for none.
func (m *market) NextContract() int64 { return accountsSeam(&m.Acc).NextContract() }

// HasContract reports whether segment seg is a contract segment.
func (m *market) HasContract(seg int) bool { return accountsSeam(&m.Acc).HasContract(seg) }

// Contract is segment seg's contract handle.
func (m *market) Contract(seg int) ContractSeam { return accountsSeam(&m.Acc).Contract(seg) }

// Account is account k of segment seg's handle.
func (m *market) Account(seg, k int) AccSeam { return accountsSeam(&m.Acc).Account(seg, k) }

// RBarAndP are what the account's renewal reads now.
func (m *market) RBarAndP(seg int, a AccSeam) (rBar, p float64) {
	return accountsSeam(&m.Acc).RBarAndP(seg, a)
}

// PushCount is the number of pushes running.
func (m *market) PushCount() int { return m.Psh.Count() }

// Push is running push k's handle.
func (m *market) Push(k int) PushSeam { return m.Psh.Seam(k) }

// PushNotices reports whether the scenario's pushes give notices.
func (m *market) PushNotices() bool { return m.Psh.Notices() }

// PushLostCount is the number of counted pushes; PushLostNotWon, push k's
// prospects not won.
func (m *market) PushLostCount() int           { return m.Psh.LostCount() }
func (m *market) PushLostNotWon(k int) float64 { return m.Psh.LostNotWon(k) }

// ObjectivePushes are the counted pushes' prospects not won, by event id.
func (m *market) ObjectivePushes() []registry.ObjectivePush { return m.Psh.ObjectivePushes() }

// OfferCount is the number of offers that have opened; Offer, offer k's record.
func (m *market) OfferCount() int      { return m.Ofr.Count() }
func (m *market) Offer(k int) OfferRec { return m.Ofr.Rec(k) }

// OpenOffer is the index of the open offer of the event with the id.
func (m *market) OpenOffer(id string) (int, bool) { return m.Ofr.OpenOffer(id) }

// SignalLine is segment k's delay line, nil for a segment without one.
func (m *market) SignalLine(k int) *customers.Signals { return m.Sig.Line(k) }

// Social is the company's mentions, nil without a delayed_signals segment.
func (m *market) Social() *customers.Social { return m.Sig.Mentions() }

// MonthlyBills is what each segment billed on the 1st pays.
func (m *market) MonthlyBills() []ledger.SegmentBill { return m.Segs.MonthlyBills() }

// ForceSpike damages the company's reputation as a spike does.
func (m *market) ForceSpike() { m.Segs.spikeReputation() }

// ForcePipelineTrace has each stage of a segment's minute call f with the
// segment's id and the stage's name before it runs; the returned function
// puts the stages back. The pipeline's table is shared by every game.
func (m *market) ForcePipelineTrace(f func(segID, stage string)) (restore func()) {
	saved := segmentPipeline
	for i := range segmentPipeline {
		st := saved[i]
		segmentPipeline[i].run = func(m *market, seg int, t int64, in customers.MinuteInputs) {
			f(m.Segs.seg(seg).ID, st.name)
			st.run(m, seg, t, in)
		}
	}
	return func() { segmentPipeline = saved }
}
