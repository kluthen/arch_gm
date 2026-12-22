package customers

import (
	"math"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/detmath"
)

// The defaults of the reputation (MS v0.3 §7.4).
const (
	DefaultReputationInitial          = 1
	DefaultReputationSpikeDamage      = 0.1
	DefaultReputationRecoveryHalfLife = 30 * 24 * time.Hour
)

// ReputationParams are the company's reputation's parameters, checked,
// every default filled in.
type ReputationParams struct {
	Initial          float64       // the reputation at the start, in [0, 1]
	SpikeDamage      float64       // what each social spike takes off it
	RecoveryHalfLife time.Duration // the gap to Initial halves every RecoveryHalfLife, in calendar time
}

// DefaultReputationParams are the parameters of a scenario that sets none.
func DefaultReputationParams() ReputationParams {
	return ReputationParams{
		Initial:          DefaultReputationInitial,
		SpikeDamage:      DefaultReputationSpikeDamage,
		RecoveryHalfLife: DefaultReputationRecoveryHalfLife,
	}
}

// Reputation is the company's reputation (MS v0.3 §7.4): one figure in
// [0, 1], hidden, company-wide. Each social spike damages it; every minute
// it recovers towards its initial value. It scales the acquisition of
// every bass segment.
type Reputation struct {
	Level float64 // Rep, the state
	p     ReputationParams
	keep  float64 // what the gap keeps of itself over a calendar minute
}

// NewReputation starts the reputation at its initial value.
// @spec-link [[module_customer_segment]]
func NewReputation(p ReputationParams) *Reputation {
	return &Reputation{
		Level: p.Initial,
		p:     p,
		keep:  detmath.Exp(-math.Ln2 * calendar.SecondsPerMinute / p.RecoveryHalfLife.Seconds()),
	}
}

// Minute recovers one calendar minute towards the initial value. At its
// initial value the reputation stays exactly there.
// @spec-link [[rule_reputation]]
func (r *Reputation) Minute() {
	r.Level = r.p.Initial - (r.p.Initial-r.Level)*r.keep
}

// Spike takes a social spike's damage off the reputation, floored at 0: the
// hook the signals stage calls.
// @spec-link [[rule_reputation]]
func (r *Reputation) Spike() {
	r.Level = max(0, r.Level-r.p.SpikeDamage)
}
