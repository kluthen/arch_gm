// @spec-link [[rule_loss_shock_on_customers]]

// Package customers holds the customer segments (MS §8, §11.2): a segment's
// state and one model per trait, stepped once a minute on the minute's
// integrals. It takes nothing from the registry, the flow or the ledger: the
// simulation fills the minute's inputs and builds the models from checked
// parameters.
package customers

// @spec-link [[req_customer_model]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/detmath"
)

// KindSelfServe is the v0.1 segment kind (MS §11.2), named as the registry
// names it.
const KindSelfServe = "self_serve"

// MinTraffic is the fewest offered requests in a minute that count as
// traffic: below it the minute has none (MS §8.2).
const MinTraffic = 1e-9

// MinuteInputs is what the customer model reads at the end of each minute,
// the flow's integrals over its sixty ticks (MS §7.4). The simulation fills
// it; a later input is a new field, read by the models that need it.
// @spec-link [[specification_sim_losses]]
// @spec-link [[entity_customer_minute_inputs]]
// @spec-link [[rule_slow_layers_read_minute_integrals]]
type MinuteInputs struct {
	E    float64 // offered requests
	XE   float64 // request-weighted Apdex sum
	Asum float64 // activity summed over the minute's ticks
	// Reputation is the company's reputation as the acquisition stage reads
	// it, which bass reads (MS v0.3 §7.4).
	Reputation float64
	// Losses are the minute's data losses settled, each as its b in (0, 1],
	// in loss order, read whether or not the minute has traffic and applied
	// after the minute's fades and stock move (MS v0.5 §19); none, every
	// minute without one.
	Losses []float64
}

// HasTraffic reports whether anyone used the service in the minute.
// @spec-link [[entity_customer_minute_inputs]]
func (in MinuteInputs) HasTraffic() bool { return in.E >= MinTraffic }

// Apdex is the minute's Apdex as customers felt it, XE / E. Meaningful only
// when the minute has traffic.
func (in MinuteInputs) Apdex() float64 { return in.XE / in.E }

// ActiveShare is the share of the minute customers were active, Asum / 60.
func (in MinuteInputs) ActiveShare() float64 { return in.Asum / calendar.SecondsPerMinute }

// State is a segment's state (MS §8.1) and its counts so far. The trait
// models read and advance it.
type State struct {
	Customers               int64   // N
	Satisfaction            float64 // S, in [0, 1]
	BaseChurnAcc            float64 // F_base, a fraction of a customer
	DissatisfactionChurnAcc float64 // F_dis
	AcquisitionAcc          float64 // F_acq
	NotWon                  float64 // NW, the customers not won (bass: Lost, the prospects turned away)
	Won                     int64   // customers won so far
	LostUnhappy             int64   // customers lost so far, unhappy with the service
	LostOther               int64   // customers lost so far, for other reasons

	// The memories of peak_end (MS v0.3 §7.1); they stay at zero under
	// asymmetric_stock.
	Worst      float64 // P, the worst episode, in [0, 1]
	Grievances float64 // G, at least 0
	Incident   bool    // an incident in progress
	// Remembered is R, the remembered satisfaction, in [0, 1]: the
	// satisfaction model's, refreshed after each satisfaction minute (the
	// stock itself under asymmetric_stock). Derived, never encoded: Recall
	// gives it back from the rest of the state.
	Remembered float64
}

// Models is a segment's model for each trait with behaviour. The journey
// and the billing are data the flow and the ledger read.
// @spec-link [[rule_segment_traits_are_models]]
type Models struct {
	Activity     Activity
	Satisfaction Satisfaction
	Churn        Churn
	Acquisition  Acquisition
}

// Segment is one customer segment: its state, its fixed UTC offset and its
// trait models.
// @spec-link [[module_customer_segment]]
type Segment struct {
	ID        string
	UTCOffset int // minutes east of UTC
	State
	models Models
}

// New makes a segment of initialCustomers customers at the given UTC offset,
// in whole minutes, with every model set. Its satisfaction starts at the
// satisfaction model's initial value and its accumulators at one half.
func New(id string, initialCustomers int64, utcOffset int, m Models) *Segment {
	s := &Segment{
		ID:        id,
		UTCOffset: utcOffset,
		State: State{
			Customers:               initialCustomers,
			Satisfaction:            m.Satisfaction.Initial(),
			BaseChurnAcc:            0.5,
			DissatisfactionChurnAcc: 0.5,
			AcquisitionAcc:          0.5,
		},
		models: m,
	}
	s.Recall()
	return s
}

// Recall sets the remembered satisfaction from the rest of the state, as
// the satisfaction model reads it: at the start, and once a state is
// restored.
// @spec-link [[rule_remembered_satisfaction]]
func (s *Segment) Recall() {
	s.Remembered = s.models.Satisfaction.Remembered(&s.State)
}

// ActivityAt is the segment's activity at the UTC instant utc, read at its
// local time.
func (s *Segment) ActivityAt(utc time.Time) float64 {
	return s.models.Activity.Level(utc.Add(time.Duration(s.UTCOffset) * time.Minute))
}

// MinuteResult is what changed in the segment's customers in one minute.
type MinuteResult struct {
	Lost
	Won int64
}

// Minute runs the customer model at the end of the minute that tick ends:
// satisfaction, then churn, then acquisition. Customers won count from the
// next tick. A non-finite result is a bug and ends the run.
// @spec-link [[module_customer_segment]]
func (s *Segment) Minute(tick int64, in MinuteInputs) (MinuteResult, error) {
	s.SatisfactionMinute(in)
	lost := s.ChurnMinute(in)
	won := s.AcquisitionMinute(in)
	return MinuteResult{Lost: lost, Won: won}, s.CheckFinite(tick)
}

// SatisfactionMinute runs the satisfaction model's minute, then refreshes
// the remembered satisfaction: the first stage of the segment's minute.
func (s *Segment) SatisfactionMinute(in MinuteInputs) {
	s.models.Satisfaction.Minute(&s.State, in)
	s.Recall()
}

// ChurnMinute runs the churn model's minute and takes the customers lost.
func (s *Segment) ChurnMinute(in MinuteInputs) Lost {
	lost := s.models.Churn.Minute(&s.State, in)
	s.Customers -= lost.Unhappy + lost.Other
	s.LostUnhappy += lost.Unhappy
	s.LostOther += lost.Other
	return lost
}

// AcquisitionMinute runs the acquisition model's minute and adds the
// customers won, who count from the next tick.
func (s *Segment) AcquisitionMinute(in MinuteInputs) int64 {
	won := s.models.Acquisition.Minute(&s.State, in)
	s.Customers += won
	s.Won += won
	return won
}

// CheckFinite fails on a non-finite quantity of the segment's state at the
// end of the minute that tick ends: a bug, which ends the run.
func (s *Segment) CheckFinite(tick int64) error {
	for _, q := range []struct {
		name string
		v    float64
	}{
		{"satisfaction", s.Satisfaction},
		{"base churn accumulator", s.BaseChurnAcc},
		{"dissatisfaction churn accumulator", s.DissatisfactionChurnAcc},
		{"acquisition accumulator", s.AcquisitionAcc},
		{"customers not won", s.NotWon},
		{"worst episode", s.Worst},
		{"grievances", s.Grievances},
		{"remembered satisfaction", s.Remembered},
	} {
		if !detmath.IsFinite(q.v) {
			return detmath.CheckFinite(tick, "minute", "segment "+s.ID+" "+q.name, q.v)
		}
	}
	return nil
}
