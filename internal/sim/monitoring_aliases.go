// @spec-link [[module_simulation]]
// @spec-link [[specification_sim_monitoring_source]]
package sim

import "github.com/kluthen/arch_gm/internal/sim/monitoring"

// What monitoring defines and the layers above sim read through sim
// (spec D601).
type (
	Unit           = monitoring.Unit
	ObservableInfo = monitoring.ObservableInfo
	Value          = monitoring.Value
	Answer         = monitoring.Answer
	AlertAction    = monitoring.AlertAction
	AlertState     = monitoring.AlertState
	AlertStatus    = monitoring.AlertStatus
	ChangeKind     = monitoring.ChangeKind
	AlertChange    = monitoring.AlertChange
	Condition      = monitoring.Condition
	ConditionError = monitoring.ConditionError
	Op             = monitoring.Op
)

// How a figure reaches the player, worst to best.
const (
	NotMonitored     = monitoring.NotMonitored
	NoReadingYet     = monitoring.NoReadingYet
	Stopped          = monitoring.Stopped
	NothingToMeasure = monitoring.NothingToMeasure
	Arriving         = monitoring.Arriving
)

// The units, the grant and the disk gauge's name.
const (
	UnitPercent = monitoring.UnitPercent
	UnitCount   = monitoring.UnitCount
	UnitMoney   = monitoring.UnitMoney
	UnitNumber  = monitoring.UnitNumber
	GrantGame   = monitoring.GrantGame
	DiskMetric  = monitoring.DiskMetric
)

// The alert rules' limit, the actions' kinds, the states, the changes, the
// condition's refusals and comparisons.
const (
	MaxAlertRules = monitoring.MaxAlertRules

	AlertSet    = monitoring.AlertSet
	AlertDelete = monitoring.AlertDelete
	AlertAck    = monitoring.AlertAck

	AlertResolved     = monitoring.AlertResolved
	AlertFiring       = monitoring.AlertFiring
	AlertAcknowledged = monitoring.AlertAcknowledged

	ChangeFired        = monitoring.ChangeFired
	ChangeResolved     = monitoring.ChangeResolved
	ChangeAcknowledged = monitoring.ChangeAcknowledged
	ChangeDeleted      = monitoring.ChangeDeleted

	CodeInvalidCondition  = monitoring.CodeInvalidCondition
	CodeUnknownObservable = monitoring.CodeUnknownObservable

	OpLess         = monitoring.OpLess
	OpLessEqual    = monitoring.OpLessEqual
	OpGreater      = monitoring.OpGreater
	OpGreaterEqual = monitoring.OpGreaterEqual
	OpNoData       = monitoring.OpNoData
)

// AlertActionKinds lists the alert actions' kinds: they belong to the
// engine, not to the action registry.
var AlertActionKinds = monitoring.AlertActionKinds

// ParseCondition checks a condition's syntax alone.
func ParseCondition(text string) (Condition, error) { return monitoring.ParseCondition(text) }
