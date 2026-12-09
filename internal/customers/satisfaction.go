package customers

// @spec-link [[module_customer_segment]]
// @spec-link [[rule_satisfaction_falls_fast_recovers_slowly]]
// @spec-link [[rule_no_traffic_no_satisfaction_change]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/detmath"
)

// Satisfaction is the satisfaction trait: the stock's starting value and its
// update at the end of each minute.
type Satisfaction interface {
	Initial() float64
	Minute(st *State, in MinuteInputs)
}

// ModelAsymmetricStock is the v0.1 satisfaction model's name.
const ModelAsymmetricStock = "asymmetric_stock"

// The defaults of `asymmetric_stock` (MS §8.5).
const (
	DefaultSatisfactionInitial  = 0.95
	DefaultSatisfactionAdequacy = 0.85
	DefaultFallTime             = time.Hour
	DefaultRiseTime             = 72 * time.Hour
)

// AsymmetricStockParams are the parameters of `asymmetric_stock`, checked,
// every default filled in.
type AsymmetricStockParams struct {
	Initial  float64 // S at the start, in [0, 1]
	Adequacy float64 // the Apdex under which a minute counts as bad, for the validator
	FallTime time.Duration
	RiseTime time.Duration
}

// DefaultAsymmetricStockParams are the parameters of a scenario that sets
// none.
func DefaultAsymmetricStockParams() AsymmetricStockParams {
	return AsymmetricStockParams{
		Initial:  DefaultSatisfactionInitial,
		Adequacy: DefaultSatisfactionAdequacy,
		FallTime: DefaultFallTime,
		RiseTime: DefaultRiseTime,
	}
}

// AsymmetricStock is the satisfaction model `asymmetric_stock` (MS §8.2):
// each minute with traffic the stock moves toward the minute's Apdex, fast
// when it falls and slowly when it climbs, in active time.
type AsymmetricStock struct {
	p          AsymmetricStockParams
	fall, rise float64 // seconds
}

// NewAsymmetricStock builds the model from its checked parameters.
func NewAsymmetricStock(p AsymmetricStockParams) *AsymmetricStock {
	return &AsymmetricStock{p: p, fall: p.FallTime.Seconds(), rise: p.RiseTime.Seconds()}
}

// Initial is the stock at the start.
func (m *AsymmetricStock) Initial() float64 { return m.p.Initial }

// Adequacy is the Apdex under which a minute counts as bad.
func (m *AsymmetricStock) Adequacy() float64 { return m.p.Adequacy }

// Minute moves the stock toward the minute's Apdex; a minute without
// traffic leaves it untouched.
func (m *AsymmetricStock) Minute(st *State, in MinuteInputs) {
	if !in.HasTraffic() {
		return
	}
	x := in.Apdex()
	tau := m.rise
	if x < st.Satisfaction {
		tau = m.fall
	}
	k := 1 - detmath.Exp(-60*in.ActiveShare()/tau)
	st.Satisfaction += k * (x - st.Satisfaction)
}
