package market

// The market's test seam (spec D611, D636, specification_sim_market_api): what
// the tests ask of the market's types and the states they set by hand,
// through handles and methods, never through the types' fields. The one entry
// is SeamOf, on the model of site.ForcesOf: no non-test file calls it, held by
// TestNoGameCodeCallsAForce. A handle holds the type's pointer out of the
// tests' reach and returns values; the Force methods are plain writes only
// test files call.
//

import (
	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/registry"
)

// MarketSeam is the market's handle for the tests.
// @spec-link [[specification_sim_market_api]]
type MarketSeam struct{ m *Market }

// SeamOf is the market's seam, the one entry to its handles and forces.
// @spec-link [[specification_sim_market_api]]
func SeamOf(m *Market) MarketSeam { return MarketSeam{m} }

// SegCount is the number of segments.
func (v MarketSeam) SegCount() int { return v.m.segs.Len() }

// Seg is segment i's handle.
func (v MarketSeam) Seg(i int) SegSeam { return v.m.segs.Seam(i) }

// NextContract is the tick the contract step is next due at, −1 for none.
func (v MarketSeam) NextContract() int64 { return accountsSeam(&v.m.acc).NextContract() }

// HasContract reports whether segment seg is a contract segment.
func (v MarketSeam) HasContract(seg int) bool { return accountsSeam(&v.m.acc).HasContract(seg) }

// Contract is segment seg's contract handle.
func (v MarketSeam) Contract(seg int) ContractSeam { return accountsSeam(&v.m.acc).Contract(seg) }

// Account is account k of segment seg's handle.
func (v MarketSeam) Account(seg, k int) AccSeam { return accountsSeam(&v.m.acc).Account(seg, k) }

// RBarAndP are what the account's renewal reads now.
func (v MarketSeam) RBarAndP(seg int, a AccSeam) (rBar, p float64) {
	return accountsSeam(&v.m.acc).RBarAndP(seg, a)
}

// PushCount is the number of pushes running.
func (v MarketSeam) PushCount() int { return v.m.psh.Count() }

// Push is running push k's handle.
func (v MarketSeam) Push(k int) PushSeam { return v.m.psh.Seam(k) }

// PushNotices reports whether the scenario's pushes give notices.
func (v MarketSeam) PushNotices() bool { return v.m.psh.Notices() }

// PushLostCount is the number of counted pushes; PushLostNotWon, push k's
// prospects not won.
func (v MarketSeam) PushLostCount() int           { return v.m.psh.LostCount() }
func (v MarketSeam) PushLostNotWon(k int) float64 { return v.m.psh.LostNotWon(k) }

// ObjectivePushes are the counted pushes' prospects not won, by event id.
func (v MarketSeam) ObjectivePushes() []registry.ObjectivePush { return v.m.psh.ObjectivePushes() }

// OfferCount is the number of offers that have opened; Offer, offer k's record.
func (v MarketSeam) OfferCount() int      { return v.m.ofr.Count() }
func (v MarketSeam) Offer(k int) OfferRec { return v.m.ofr.Rec(k) }

// OpenOffer is the index of the open offer of the event with the id.
func (v MarketSeam) OpenOffer(id string) (int, bool) { return v.m.ofr.OpenOffer(id) }

// SignalLine is segment k's delay line as a copy, false for a segment
// without one.
func (v MarketSeam) SignalLine(k int) (customers.Signals, bool) { return v.m.sig.Line(k) }

// ForceTicketAcc sets segment k's ticket accumulator.
func (v MarketSeam) ForceTicketAcc(k int, acc float64) { v.m.sig.setTicketAcc(k, acc) }

// HasSocial reports whether the company has mentions (a delayed_signals
// segment).
func (v MarketSeam) HasSocial() bool { return v.m.sig.HasMentions() }

// SocialLastHour is the company's mentions of the last hour; SocialWindow,
// those of window slot i.
func (v MarketSeam) SocialLastHour() int64    { return v.m.sig.MentionsLastHour() }
func (v MarketSeam) SocialWindow(i int) int64 { return v.m.sig.MentionsWindow(i) }

// ForceSocial counts mentions that arrived at minute m.
func (v MarketSeam) ForceSocial(m, mentions int64) { v.m.sig.addMentions(m, mentions) }

// SocialSpike asks the mentions for a spike at tick over the baseline.
func (v MarketSeam) SocialSpike(tick, m int64, baseline float64) (int64, bool) {
	return v.m.sig.MentionsSpike(tick, m, baseline)
}

// MonthlyBills is what each segment billed on the 1st pays.
func (v MarketSeam) MonthlyBills() []ledger.SegmentBill { return v.m.segs.MonthlyBills() }

// ForceSpike damages the company's reputation as a spike does.
func (v MarketSeam) ForceSpike() { v.m.segs.spikeReputation() }

// ForcePipelineTrace has each stage of a segment's minute call f with the
// segment's id and the stage's name before it runs; the returned function
// puts the stages back. The pipeline's table is shared by every game.
// @spec-link [[specification_sim_market_api]]
func (v MarketSeam) ForcePipelineTrace(f func(segID, stage string)) (restore func()) {
	saved := segmentPipeline
	for i := range segmentPipeline {
		st := saved[i]
		segmentPipeline[i].run = func(m *Market, seg int, t int64, in customers.MinuteInputs) {
			f(m.segs.seg(seg).ID, st.name)
			st.run(m, seg, t, in)
		}
	}
	return func() { segmentPipeline = saved }
}
