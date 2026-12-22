package customers

import (
	"github.com/kluthen/arch_gm/internal/calendar"
)

// Acquisition is the acquisition trait: at the end of each minute, after
// churn, it advances its accumulator and the customers not won and says how
// many whole customers join.
// @spec-link [[module_customer_segment]]
type Acquisition interface {
	Minute(st *State, in MinuteInputs) (won int64)
}

// ModelSteadyRate is the v0.1 acquisition model's name.
const ModelSteadyRate = "steady_rate"

// NoMarketSize is a market size left unset: the market never fills.
const NoMarketSize int64 = -1

// The defaults of `steady_rate` (MS §8.5).
const (
	DefaultPerMonth             = 0
	DefaultAcquisitionThreshold = 0.70
	DefaultIndependentShare     = 0.05
	DefaultMarketSize           = NoMarketSize
)

// SteadyRateParams are the parameters of `steady_rate`, checked, every
// default filled in.
type SteadyRateParams struct {
	PerMonth         float64 // sign-ups a 30-day month with full word of mouth
	Threshold        float64 // θ_acq, the satisfaction at or under which only the independent share signs up
	IndependentShare float64 // the share of sign-ups that does not depend on satisfaction
	MarketSize       int64   // customers the market holds, or NoMarketSize
}

// DefaultSteadyRateParams are the parameters of a scenario that sets none.
func DefaultSteadyRateParams() SteadyRateParams {
	return SteadyRateParams{
		PerMonth:         DefaultPerMonth,
		Threshold:        DefaultAcquisitionThreshold,
		IndependentShare: DefaultIndependentShare,
		MarketSize:       DefaultMarketSize,
	}
}

// SteadyRate is the acquisition model `steady_rate` (MS §8.4): a steady
// sign-up rate on calendar time, scaled by a word-of-mouth proxy and by how
// full the market is. The sign-ups word of mouth would have brought and did
// not are the customers not won.
type SteadyRate struct {
	perMinute        float64 // converted once, per calendar minute
	threshold        float64
	independentShare float64
	marketSize       int64
}

// NewSteadyRate builds the model from its checked parameters.
func NewSteadyRate(p SteadyRateParams) *SteadyRate {
	return &SteadyRate{
		perMinute:        p.PerMonth / (30 * calendar.MinutesPerDay),
		threshold:        p.Threshold,
		independentShare: p.IndependentShare,
		marketSize:       p.MarketSize,
	}
}

// Minute advances the accumulator and the customers not won on the
// customers churn left, and takes the whole customers won.
// @spec-link [[rule_acquisition_scaled_by_satisfaction]]
// @spec-link [[rule_customers_not_won_tracked]]
// @spec-link [[rule_whole_customers_through_accumulators]]
func (m *SteadyRate) Minute(st *State, _ MinuteInputs) int64 {
	w := min(max((st.Satisfaction-m.threshold)/(1-m.threshold), 0), 1)
	v := m.independentShare + (1-m.independentShare)*w
	room := m.marketRoom(st.Customers)
	st.AcquisitionAcc += m.perMinute * v * room
	st.NotWon += m.perMinute * (1 - v) * room
	return takeWhole(&st.AcquisitionAcc)
}

// marketRoom is the market factor m = 1 − N / market_size, clamped at 0,
// and 1 without a market size.
// @spec-link [[rule_acquisition_scaled_by_satisfaction]]
func (m *SteadyRate) marketRoom(n int64) float64 {
	switch {
	case m.marketSize == NoMarketSize:
		return 1
	case n >= m.marketSize:
		return 0
	}
	return 1 - float64(n)/float64(m.marketSize)
}

// ModelBass is the v0.3 acquisition model's name.
const ModelBass = "bass"

// The defaults of `bass` (MS v0.3 §7.4); market_size has none.
const (
	DefaultInnovation = 0.03
	DefaultImitation  = 0.38
)

// BassParams are the parameters of `bass`, checked, every default filled in.
type BassParams struct {
	MarketSize int64   // the customers the market holds, required
	Innovation float64 // p, per year: prospects who come on their own
	Imitation  float64 // q, per year: prospects who come by word of mouth
}

// minutesPerYear converts bass's yearly rates to a minute's, k = 1 / (365 ·
// 1440).
const minutesPerYear = calendar.MinutesPerYear

// Bass is the acquisition model `bass` (MS v0.3 §7.4): Bass diffusion with
// net word of mouth from the remembered satisfaction, scaled by the
// company's reputation. Bad word of mouth turns prospects away for good:
// the customers not won. Customers who leave return to the market.
type Bass struct {
	market                float64
	innovation, imitation float64 // per minute
}

// NewBass builds the model from its checked parameters.
func NewBass(p BassParams) *Bass {
	return &Bass{
		market:     float64(p.MarketSize),
		innovation: p.Innovation / minutesPerYear,
		imitation:  p.Imitation / minutesPerYear,
	}
}

// Minute advances the accumulator on the prospects not yet reached, takes
// the whole customers won, then turns away the prospects bad word of mouth
// loses, on the customers with those just won.
// @spec-link [[rule_customers_not_won_tracked]]
// @spec-link [[rule_whole_customers_through_accumulators]]
// @spec-link [[rule_bass_acquisition]]
func (m *Bass) Minute(st *State, in MinuteInputs) int64 {
	nwom := min(max(2*st.Remembered-1, -1), 1)
	n := float64(st.Customers)
	u := max(0, m.market-n-st.NotWon)
	st.AcquisitionAcc += (m.innovation + m.imitation*max(0, nwom)*n/m.market) * u * in.Reputation
	won := takeWhole(&st.AcquisitionAcc)
	st.NotWon += m.imitation * max(0, -nwom) * float64(st.Customers+won) / m.market * u
	return won
}
