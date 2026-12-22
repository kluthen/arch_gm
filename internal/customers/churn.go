package customers

import (
	"math"

	"github.com/kluthen/arch_gm/internal/calendar"
)

// Lost is the whole customers a minute's churn takes, by cause.
// @spec-link [[rule_churn_counted_by_cause]]
type Lost struct {
	Unhappy int64 // unhappy with the service
	Other   int64 // for other reasons
}

// Churn is the churn trait: at the end of each minute, after satisfaction,
// it advances its accumulators and says how many whole customers leave, by
// cause, at most the segment's customers in all.
// @spec-link [[module_customer_segment]]
type Churn interface {
	Minute(st *State, in MinuteInputs) Lost
}

// ModelLinearHazard is the v0.1 churn model's name.
const ModelLinearHazard = "linear_hazard"

// The defaults of `linear_hazard` (MS §8.5).
const (
	DefaultChurnThreshold           = 0.70
	DefaultBasePerMonth             = 0.03
	DefaultDissatisfiedPerActiveDay = 0.30
)

// LinearHazardParams are the parameters of `linear_hazard`, checked, every
// default filled in.
type LinearHazardParams struct {
	Threshold                float64 // θ, the satisfaction under which customers start leaving
	BasePerMonth             float64 // share leaving a 30-day month, whatever the service
	DissatisfiedPerActiveDay float64 // share leaving a day of full activity at zero satisfaction
}

// DefaultLinearHazardParams are the parameters of a scenario that sets none.
func DefaultLinearHazardParams() LinearHazardParams {
	return LinearHazardParams{
		Threshold:                DefaultChurnThreshold,
		BasePerMonth:             DefaultBasePerMonth,
		DissatisfiedPerActiveDay: DefaultDissatisfiedPerActiveDay,
	}
}

// ModelRememberedHazard is the v0.3 churn model's name.
const ModelRememberedHazard = "remembered_hazard"

// LinearHazard is the churn model `linear_hazard` (MS §8.3): base churn on
// calendar time, and dissatisfaction churn, linear in the shortfall below
// the threshold, in active time only, each through its own accumulator.
// Built by NewRememberedHazard it is `remembered_hazard` (MS v0.3 §7.2): the
// same, on the remembered satisfaction R in place of the stock S.
type LinearHazard struct {
	threshold  float64
	remembered bool // read R, not S
	// Converted once: per calendar minute, and per minute of full activity.
	basePerMinute, dissatisfiedPerActiveMinute float64
}

// NewLinearHazard builds the model from its checked parameters.
func NewLinearHazard(p LinearHazardParams) *LinearHazard {
	return &LinearHazard{
		threshold:                   p.Threshold,
		basePerMinute:               p.BasePerMonth / (30 * calendar.MinutesPerDay),
		dissatisfiedPerActiveMinute: p.DissatisfiedPerActiveDay / calendar.MinutesPerDay,
	}
}

// NewRememberedHazard builds `remembered_hazard` from its checked
// parameters, linear_hazard's.
// @spec-link [[rule_remembered_hazard_churn]]
func NewRememberedHazard(p LinearHazardParams) *LinearHazard {
	m := NewLinearHazard(p)
	m.remembered = true
	return m
}

// Minute advances both accumulators on the minute's satisfaction and takes
// the whole customers they hold. Should both causes together reach more
// customers than the segment has, which only a segment down to its last few
// can, base churn is counted first and the count stops at zero.
// @spec-link [[rule_base_churn_on_calendar_time]]
// @spec-link [[rule_dissatisfaction_churn_in_active_time]]
// @spec-link [[rule_churn_counted_by_cause]]
// @spec-link [[rule_remembered_hazard_churn]]
func (m *LinearHazard) Minute(st *State, in MinuteInputs) Lost {
	n := float64(st.Customers)
	s := st.Satisfaction
	if m.remembered {
		s = st.Remembered
	}
	g := min(max((m.threshold-s)/m.threshold, 0), 1)
	st.BaseChurnAcc += n * m.basePerMinute
	st.DissatisfactionChurnAcc += n * m.dissatisfiedPerActiveMinute * g * in.ActiveShare()
	other := takeWhole(&st.BaseChurnAcc)
	unhappy := takeWhole(&st.DissatisfactionChurnAcc)
	other = min(other, st.Customers)
	unhappy = min(unhappy, st.Customers-other)
	return Lost{Unhappy: unhappy, Other: other}
}

// takeWhole removes the whole customers from an accumulator and returns
// them.
// @spec-link [[rule_whole_customers_through_accumulators]]
func takeWhole(acc *float64) int64 {
	whole := math.Floor(*acc)
	*acc -= whole
	return int64(whole)
}
