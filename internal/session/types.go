package session

import "github.com/kluthen/arch_gm/internal/sim"

// The simulation's types a Session's callers meet, re-exported as aliases
// so the layers above session (live, cli) reach them through session and
// import no sim.
type (
	// Condition is a checked alert or stop condition.
	Condition = sim.Condition
	// Unit is a condition's unit.
	Unit = sim.Unit
	// Notice is one event the game tells the player.
	Notice = sim.Notice
	// Severity is a notice's severity.
	Severity = sim.Severity
	// AlertChange is one entry of the alert log.
	AlertChange = sim.AlertChange
	// Stop is what a step ran and why it stopped.
	Stop = sim.Stop
	// StopOn says which events stop a step.
	StopOn = sim.StopOn
	// StopReason is why a step stopped.
	StopReason = sim.StopReason
)

// The stop reasons.
const (
	StopDone    = sim.StopDone
	StopEnded   = sim.StopEnded
	StopAlert   = sim.StopAlert
	StopOffer   = sim.StopOffer
	StopArrived = sim.StopArrived
)

// The severities.
const (
	SeverityInfo     = sim.Info
	SeverityWarning  = sim.Warning
	SeverityCritical = sim.Critical
)

// The alert states and alert changes the callers test.
const (
	AlertFiring   = sim.AlertFiring
	AlertResolved = sim.AlertResolved
	ChangeFired   = sim.ChangeFired
)

// UnitMoney is the unit of a money condition.
const UnitMoney = sim.UnitMoney

// ParseCondition reads a condition's text without checking its observable.
func ParseCondition(text string) (Condition, error) { return sim.ParseCondition(text) }
