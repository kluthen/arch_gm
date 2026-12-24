package monitoring

// @spec-link [[rule_notices_are_not_alerts]]
// @spec-link [[rule_absent_data_is_data]]
// @spec-link [[rule_hardware_health_sensor]]

import "fmt"

// MaxAlertRules is the most alert rules a game holds (MS §14.3).
const MaxAlertRules = 32

// The alert actions' kinds, the save's names (MS §14.3).
const (
	AlertSet    = "alert_set"
	AlertDelete = "alert_delete"
	AlertAck    = "alert_ack"
)

// AlertActionKinds lists the alert actions' kinds: they belong to the
// engine, not to the action registry.
// @spec-link [[rule_alert_actions_are_player_actions]]
var AlertActionKinds = []string{AlertSet, AlertDelete, AlertAck}

// AlertAction is an alert action, already checked by its caller.
// @spec-link [[rule_alert_actions_are_player_actions]]
type AlertAction struct {
	Kind      string // AlertSet, AlertDelete or AlertAck
	Rule      string // the rule's id
	Condition string // for AlertSet: the condition's text
}

// AlertState is an alert's state.
type AlertState uint8

// The alert states, numbered as the encoding writes them.
const (
	AlertResolved AlertState = iota
	AlertFiring
	AlertAcknowledged // firing and acknowledged
)

var alertStateNames = map[AlertState]string{
	AlertResolved: "resolved", AlertFiring: "firing", AlertAcknowledged: "acknowledged",
}

func (s AlertState) String() string {
	if n, ok := alertStateNames[s]; ok {
		return n
	}
	return fmt.Sprintf("AlertState(%d)", int(s))
}

// AlertStatus is one alert rule and its alert's state.
type AlertStatus struct {
	Rule      string
	Condition string // as set
	State     AlertState
}

// ChangeKind is what happened to an alert.
type ChangeKind uint8

// The changes.
const (
	ChangeFired ChangeKind = iota + 1
	ChangeResolved
	ChangeAcknowledged
	ChangeDeleted
)

var changeKindNames = map[ChangeKind]string{
	ChangeFired: "fired", ChangeResolved: "resolved", ChangeAcknowledged: "acknowledged", ChangeDeleted: "deleted",
}

func (k ChangeKind) String() string {
	if n, ok := changeKindNames[k]; ok {
		return n
	}
	return fmt.Sprintf("ChangeKind(%d)", int(k))
}

// AlertChange is one change of an alert, the alert log's entry
// (entity_alert_change). Changes are not game state: they are not encoded
// and change no hash.
// @spec-link [[entity_alert_change]]
type AlertChange struct {
	Tick      int64 // the tick being processed when it happened
	Rule      string
	Condition string // as set
	Change    ChangeKind
	// Unit and Value are the condition's observable's value: the one the
	// evaluation read for fired and resolved, the one when the action
	// applied for acknowledged and deleted.
	Unit  Unit
	Value Value
}

// Apply applies a queued alert action, with the condition CheckCondition
// made of an alert_set's text, in the queue phase. Setting adds
// the rule, resolved, for this tick's alert step; deleting removes it and
// resolves its alert with it; acknowledging turns a firing alert
// acknowledged. An action that does not fit the state was not checked: a
// bug that panics.
// @spec-link [[module_alert_engine]]
// @spec-link [[rule_alert_lifecycle]]
func (m *Monitoring) Apply(a AlertAction, cond Condition, tick int64) {
	m.apply(m, a, cond, tick)
}

// Evaluate judges the rules of tick t's alert step, every rule when
// all, else those set in the tick, and reports whether an alert fired. A
// rule whose figure is not monitored is not judged: it keeps its state.
// @spec-link [[module_alert_engine]]
// @spec-link [[rule_alert_lifecycle]]
func (m *Monitoring) Evaluate(t int64, all bool) (fired bool) {
	return m.evaluate(m, t, all)
}
