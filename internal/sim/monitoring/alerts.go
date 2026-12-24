package monitoring

// @spec-link [[rule_notices_are_not_alerts]]
// @spec-link [[rule_absent_data_is_data]]
// @spec-link [[rule_hardware_health_sensor]]

import (
	"fmt"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/sim/clock"
)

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

// alertRule is one alert rule and its alert.
type alertRule struct {
	id    string
	cond  Condition // checked
	state AlertState
	fresh bool // set in the tick being run: never outlives its tick
}

// RuleIndex is the index of rule id, −1 when there is none.
func (m *Monitoring) RuleIndex(id string) int {
	for i := range m.rules {
		if m.rules[i].id == id {
			return i
		}
	}
	return -1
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
	i := m.RuleIndex(a.Rule)
	switch a.Kind {
	case AlertSet:
		if i >= 0 {
			panic(fmt.Sprintf("sim: alert_set: rule %s is already set", a.Rule))
		}
		if len(m.rules) >= MaxAlertRules {
			panic(fmt.Sprintf("sim: alert_set: rule %s would be rule %d", a.Rule, len(m.rules)+1))
		}
		m.rules = append(m.rules, alertRule{id: a.Rule, cond: cond, state: AlertResolved, fresh: true})
	case AlertDelete:
		if i < 0 {
			panic(fmt.Sprintf("sim: alert_delete: no rule %s", a.Rule))
		}
		r := m.rules[i]
		m.rules = append(m.rules[:i], m.rules[i+1:]...)
		v, _ := m.Read(r.cond.Observable, tick)
		m.alertChanged(&r, ChangeDeleted, v, tick)
	case AlertAck:
		if i < 0 || m.rules[i].state != AlertFiring {
			panic(fmt.Sprintf("sim: alert_ack: rule %s has no firing alert", a.Rule))
		}
		r := &m.rules[i]
		r.state = AlertAcknowledged
		v, _ := m.Read(r.cond.Observable, tick)
		m.alertChanged(r, ChangeAcknowledged, v, tick)
	}
}

// @spec-link [[entity_alert_change]]
func (m *Monitoring) alertChanged(r *alertRule, c ChangeKind, v Value, tick int64) {
	m.outbox = append(m.outbox, AlertChange{
		Tick: tick, Rule: r.id, Condition: r.cond.Text, Change: c, Unit: r.cond.Unit, Value: v,
	})
}

// Due tells whether tick t's alert step evaluates every rule (all)
// and whether it evaluates any.
// @spec-link [[module_alert_engine]]
// @spec-link [[rule_alert_evaluation_points]]
func (m *Monitoring) Due(t int64, cash bool) (all, evaluates bool) {
	all = clock.EndsMinute(t) || cash
	evaluates = all && len(m.rules) > 0
	for i := 0; !evaluates && i < len(m.rules); i++ {
		evaluates = m.rules[i].fresh
	}
	return all, evaluates
}

// Evaluate judges the rules of tick t's alert step, every rule when
// all, else those set in the tick, and reports whether an alert fired. A
// rule whose figure is not monitored is not judged: it keeps its state.
// @spec-link [[module_alert_engine]]
// @spec-link [[rule_alert_lifecycle]]
func (m *Monitoring) Evaluate(t int64, all bool) (fired bool) {
	for i := range m.rules {
		r := &m.rules[i]
		if !all && !r.fresh {
			continue
		}
		v, how := m.Read(r.cond.Observable, t+1)
		if how == NotMonitored {
			continue
		}
		holds := r.cond.Holds(v) && (r.cond.Op != OpNoData || t+1 >= calendar.SecondsPerMinute)
		switch {
		case holds && r.state == AlertResolved:
			r.state = AlertFiring
			m.alertChanged(r, ChangeFired, v, t)
			fired = true
		case !holds && r.state != AlertResolved:
			r.state = AlertResolved
			m.alertChanged(r, ChangeResolved, v, t)
		}
	}
	return fired
}

// ClearFresh ends the tick for the rules set in it.
func (m *Monitoring) ClearFresh() {
	for i := range m.rules {
		m.rules[i].fresh = false
	}
}

// Statuses lists the alert rules in the order they were set, each with its
// condition and its alert's state.
func (m *Monitoring) Statuses() []AlertStatus {
	out := make([]AlertStatus, len(m.rules))
	for i := range m.rules {
		r := &m.rules[i]
		out[i] = AlertStatus{Rule: r.id, Condition: r.cond.Text, State: r.state}
	}
	return out
}

// TakeChanges returns the alert changes since the last call, in the
// order they happened, and empties the outbox.
func (m *Monitoring) TakeChanges() []AlertChange {
	out := m.outbox
	m.outbox = nil
	return out
}
