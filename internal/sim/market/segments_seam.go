package market

// The segments' read and force methods (spec D611): what the tests ask of a
// segment and of its journeys, and the states they set by hand, never the
// fields. A handle holds the pointer; the Force methods are plain writes that
// only test files call, held by TestNoGameCodeCallsAForce.
//

import (
	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

// SegSeam is a segment's handle for the tests: its customers' figures are a
// copy, State; the rest are its methods.
// @spec-link [[specification_sim_market_api]]
type SegSeam struct{ s *segment }

// Seam is segment i's handle.
func (ss *segments) Seam(i int) SegSeam { return SegSeam{&ss.list[i]} }

// ID is the segment's id.
func (v SegSeam) ID() string { return v.s.ID }

// State is the segment's customers' state, as a copy.
func (v SegSeam) State() customers.State { return v.s.State }

// ForceCustomers sets the segment's customers.
// @spec-link [[specification_sim_market_api]]
func (v SegSeam) ForceCustomers(n int64) { v.s.Customers = n }

// ForceSatisfaction sets the segment's satisfaction.
// @spec-link [[specification_sim_market_api]]
func (v SegSeam) ForceSatisfaction(x float64) { v.s.Satisfaction = x }

// Users is the active accounts' users of a contract segment.
func (v SegSeam) Users() int64 { return v.s.users }

// ContractMRR is the active accounts' monthly recurring revenue.
func (v SegSeam) ContractMRR() money.Amount { return v.s.contractMRR }

// MRR is the segment's monthly recurring revenue.
func (v SegSeam) MRR() money.Amount { return v.s.mrr() }

// People is the segment's people, the signals' population.
func (v SegSeam) People() float64 { return float64(v.s.people()) }

// Active reports whether the segment is active.
func (v SegSeam) Active() bool { return v.s.active }

// WonOffer is the customers offers brought, a part of Won.
func (v SegSeam) WonOffer() int64 { return v.s.wonOffer }

// WonPush is the customers marketing pushes won, a part of Won.
func (v SegSeam) WonPush() int64 { return v.s.wonPush }

// BadMinutes is the customer-minutes of bad service.
func (v SegSeam) BadMinutes() float64 { return v.s.badMinutes }

// Activity is the last tick's activity.
func (v SegSeam) Activity() float64 { return v.s.activity }

// Groups is an anniversary segment's customers by billing day, nil for a
// segment billed on the 1st.
func (v SegSeam) Groups() *ledger.Groups { return v.s.groups }

// Plan is an anniversary segment's plan.
func (v SegSeam) Plan() registry.AnniversaryPlan { return v.s.plan }

// MonthlyValue is the segment's monthly value of a customer.
func (v SegSeam) MonthlyValue() money.Amount { return v.s.monthlyValue() }

// MinuteInputs are the segment's minute integrals as the customers' step
// reads them.
func (v SegSeam) MinuteInputs() customers.MinuteInputs { return v.s.minuteInputs() }

// JourneyCount is the number of journeys.
func (v SegSeam) JourneyCount() int { return len(v.s.journeys) }

// Journey is journey k's handle.
func (v SegSeam) Journey(k int) JourneySeam { return JourneySeam{&v.s.journeys[k]} }

// ForceActive sets whether the segment is active.
func (v SegSeam) ForceActive(on bool) { v.s.active = on }

// ForceBadMinutes sets the customer-minutes of bad service.
func (v SegSeam) ForceBadMinutes(m float64) { v.s.badMinutes = m }

// JourneySeam is a journey's handle for the tests.
type JourneySeam struct{ j *journey }

// Tree is the journey's call tree's handle in the flow's plan.
func (v JourneySeam) Tree() traffic.Handle { return v.j.tree }

// Weight is the journey's weight in its segment's feeling.
func (v JourneySeam) Weight() float64 { return v.j.weight }

// Requires is the index of the journey it requires, −1 for none.
func (v JourneySeam) Requires() int { return v.j.requires }

// Beta is the tick's blocked requests, an output.
func (v JourneySeam) Beta() float64 { return v.j.beta }

// Blocked is the requests blocked in the current minute.
func (v JourneySeam) Blocked() float64 { return v.j.blocked }

// E, XE are the minute's integrals Σ λ and Σ λ·X.
func (v JourneySeam) E() float64  { return v.j.e }
func (v JourneySeam) XE() float64 { return v.j.xe }

// Last is what the last minute left of the journey's integrals.
func (v JourneySeam) Last() JourneyMinute { return v.j.last }

// Boxes are the boxes the journey's path calls, in path order.
func (v JourneySeam) Boxes() []int {
	out := make([]int, len(v.j.path))
	for n, st := range v.j.path {
		out[n] = st.Box
	}
	return out
}

// ForceE sets the minute's integral E.
func (v JourneySeam) ForceE(e float64) { v.j.e = e }

// Rate is the journey's requests per customer per second.
func (v JourneySeam) Rate() float64 { return v.j.rate }

// MonthlyBills is what each segment billed on the 1st pays.
func (ss *segments) MonthlyBills() []ledger.SegmentBill { return ss.monthlyBills() }

// spikeReputation damages the company's reputation as a spike does; the
// front's ForceSpike is its test seam.
func (ss *segments) spikeReputation() { ss.reputation.Spike() }
