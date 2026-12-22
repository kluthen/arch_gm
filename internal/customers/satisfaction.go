package customers

import (
	"math"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/detmath"
)

// Satisfaction is the satisfaction trait: the stock's starting value, its
// update at the end of each minute, and the remembered satisfaction R it
// gives from the state (MS v0.3 §7.1), which the models of v0.3 and the
// validator read.
// @spec-link [[module_customer_segment]]
type Satisfaction interface {
	Initial() float64
	Minute(st *State, in MinuteInputs)
	Remembered(st *State) float64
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

// Remembered is the stock itself: under asymmetric_stock, R = S.
// @spec-link [[rule_remembered_satisfaction]]
func (m *AsymmetricStock) Remembered(st *State) float64 { return st.Satisfaction }

// Minute moves the stock toward the minute's Apdex, a minute without
// traffic leaving it untouched; then each loss settled in the minute, in
// order, takes S ← S · (1 − b/2), read with traffic or not (MS v0.5 §19).
// @spec-link [[specification_sim_losses]]
// @spec-link [[rule_zero_loss_changes_nothing]]
// @spec-link [[rule_loss_shock_on_customers]]
// @spec-link [[rule_no_traffic_no_satisfaction_change]]
func (m *AsymmetricStock) Minute(st *State, in MinuteInputs) {
	m.move(st, in)
	for _, b := range in.Losses {
		if b > 0 {
			st.Satisfaction *= 1 - b/2
		}
	}
}

// move is the stock's move toward the minute's Apdex.
// @spec-link [[rule_satisfaction_falls_fast_recovers_slowly]]
// @spec-link [[rule_no_traffic_no_satisfaction_change]]
func (m *AsymmetricStock) move(st *State, in MinuteInputs) {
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

// ModelPeakEnd is the v0.3 satisfaction model's name.
const ModelPeakEnd = "peak_end"

// The defaults of `peak_end`'s memories (MS v0.3 §7.1); its stock takes
// asymmetric_stock's.
const (
	DefaultWorstWeight       = 0.3
	DefaultWorstHalfLife     = 7 * 24 * time.Hour
	DefaultPatience          = 2
	DefaultGrievanceHalfLife = 30 * 24 * time.Hour
	DefaultGrievancePenalty  = 0.1
)

// PeakEndParams are the parameters of `peak_end`, checked, every default
// filled in.
type PeakEndParams struct {
	Stock             AsymmetricStockParams // the stock S, as asymmetric_stock
	WorstWeight       float64               // ω, the worst episode's weight in R
	WorstHalfLife     time.Duration         // the worst episode's half-life, in calendar time
	Patience          int64                 // the grievances the segment shrugs off
	GrievanceHalfLife time.Duration         // the grievances' half-life, in calendar time
	GrievancePenalty  float64               // γ, what each grievance past patience takes off R
}

// DefaultPeakEndParams are the parameters of a scenario that sets none.
func DefaultPeakEndParams() PeakEndParams {
	return PeakEndParams{
		Stock:             DefaultAsymmetricStockParams(),
		WorstWeight:       DefaultWorstWeight,
		WorstHalfLife:     DefaultWorstHalfLife,
		Patience:          DefaultPatience,
		GrievanceHalfLife: DefaultGrievanceHalfLife,
		GrievancePenalty:  DefaultGrievancePenalty,
	}
}

// PeakEnd is the satisfaction model `peak_end` (MS v0.3 §7.1): the stock of
// asymmetric_stock plus two memories, the worst episode and the
// grievances, combined into the remembered satisfaction.
type PeakEnd struct {
	stock *AsymmetricStock
	p     PeakEndParams
	// What each memory keeps of itself over a calendar minute, converted
	// once.
	worstKeep, grievanceKeep float64
}

// NewPeakEnd builds the model from its checked parameters.
func NewPeakEnd(p PeakEndParams) *PeakEnd {
	return &PeakEnd{
		stock:         NewAsymmetricStock(p.Stock),
		p:             p,
		worstKeep:     detmath.Exp(-math.Ln2 * calendar.SecondsPerMinute / p.WorstHalfLife.Seconds()),
		grievanceKeep: detmath.Exp(-math.Ln2 * calendar.SecondsPerMinute / p.GrievanceHalfLife.Seconds()),
	}
}

// Initial is the stock at the start.
func (m *PeakEnd) Initial() float64 { return m.p.Stock.Initial }

// Minute fades both memories on calendar time; then, in a minute with
// traffic, moves the stock as asymmetric_stock does, raises the worst
// episode to the minute's badness scaled by who was there, and opens or
// ends an incident: an incident ending adds a grievance. A minute without
// traffic neither extends nor ends an incident. Last, each loss settled in
// the minute, in order, with traffic or not: the stock takes S ← S · (1 −
// b/2), the worst episode rises to max(P, b), not scaled by who was there,
// and one grievance is added (MS v0.5 §19).
// @spec-link [[specification_sim_losses]]
// @spec-link [[rule_zero_loss_changes_nothing]]
// @spec-link [[rule_loss_shock_on_customers]]
// @spec-link [[rule_worst_episode_remembered]]
// @spec-link [[rule_grievance_per_incident]]
func (m *PeakEnd) Minute(st *State, in MinuteInputs) {
	st.Worst *= m.worstKeep
	st.Grievances *= m.grievanceKeep
	m.traffic(st, in)
	for _, b := range in.Losses {
		if b > 0 {
			st.Satisfaction *= 1 - b/2
			st.Worst = max(st.Worst, b)
			st.Grievances++
		}
	}
}

// traffic is the minute's own service: the stock's move, the worst episode
// and the incident.
// @spec-link [[rule_worst_episode_remembered]]
// @spec-link [[rule_grievance_per_incident]]
func (m *PeakEnd) traffic(st *State, in MinuteInputs) {
	if !in.HasTraffic() {
		return
	}
	m.stock.move(st, in)
	x, adequacy := in.Apdex(), m.p.Stock.Adequacy
	if adequacy > 0 { // with adequacy 0 no minute is bad
		b := max(0, adequacy-x) / adequacy
		st.Worst = max(st.Worst, b*in.ActiveShare())
	}
	switch {
	case x < adequacy:
		st.Incident = true
	case st.Incident:
		st.Incident = false
		st.Grievances++
	}
}

// Remembered is R = clamp((1 − ω) · S + ω · (1 − P) − γ · max(0, G −
// patience), 0, 1).
// @spec-link [[rule_remembered_satisfaction]]
func (m *PeakEnd) Remembered(st *State) float64 {
	w := m.p.WorstWeight
	r := (1-w)*st.Satisfaction + w*(1-st.Worst) -
		m.p.GrievancePenalty*max(0, st.Grievances-float64(m.p.Patience))
	return min(max(r, 0), 1)
}
