package sim

// @spec-link [[module_alert_engine]]
// @spec-link [[entity_alert_change]]
// @spec-link [[req_alert_rules]]
// @spec-link [[rule_alert_lifecycle]]
// @spec-link [[rule_alert_evaluation_points]]
// @spec-link [[rule_alert_actions_are_player_actions]]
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
var AlertActionKinds = []string{AlertSet, AlertDelete, AlertAck}

// AlertAction is an alert action, already checked by its caller.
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

// QueueAlert queues an alert action, already checked by its caller, for
// the tick the game is at. Box actions and alert actions form one sequence
// of player actions, applied in the order they were queued whatever their
// kind. An action of an unknown kind, or setting a condition CheckCondition
// refuses, was not checked: a bug that panics.
func (g *Game) QueueAlert(a AlertAction) {
	q := queuedAction{route: routeAlert, alertAction: a}
	switch a.Kind {
	case AlertSet:
		c, err := g.CheckCondition(a.Condition)
		if err != nil {
			panic(fmt.Sprintf("sim: QueueAlert: rule %s: %v", a.Rule, err))
		}
		q.cond = c
	case AlertDelete, AlertAck:
	default:
		panic(fmt.Sprintf("sim: QueueAlert: unknown alert action %q", a.Kind))
	}
	g.actions = append(g.actions, q)
}

// ruleIndex is the index of rule id, −1 when there is none.
func (m *monitoring) ruleIndex(id string) int {
	for i := range m.rules {
		if m.rules[i].id == id {
			return i
		}
	}
	return -1
}

// applyAlert applies a queued alert action in the queue phase. Setting adds
// the rule, resolved, for this tick's alert step; deleting removes it and
// resolves its alert with it; acknowledging turns a firing alert
// acknowledged. An action that does not fit the state was not checked: a
// bug that panics.
func (m *monitoring) applyAlert(q *queuedAction, tick int64, co obsPorts) {
	a := q.alertAction
	i := m.ruleIndex(a.Rule)
	switch a.Kind {
	case AlertSet:
		if i >= 0 {
			panic(fmt.Sprintf("sim: alert_set: rule %s is already set", a.Rule))
		}
		if len(m.rules) >= MaxAlertRules {
			panic(fmt.Sprintf("sim: alert_set: rule %s would be rule %d", a.Rule, len(m.rules)+1))
		}
		m.rules = append(m.rules, alertRule{id: a.Rule, cond: q.cond, state: AlertResolved, fresh: true})
	case AlertDelete:
		if i < 0 {
			panic(fmt.Sprintf("sim: alert_delete: no rule %s", a.Rule))
		}
		r := m.rules[i]
		m.rules = append(m.rules[:i], m.rules[i+1:]...)
		m.alertChanged(&r, ChangeDeleted, m.playerValue(r.cond.Observable, tick, co), tick)
	case AlertAck:
		if i < 0 || m.rules[i].state != AlertFiring {
			panic(fmt.Sprintf("sim: alert_ack: rule %s has no firing alert", a.Rule))
		}
		r := &m.rules[i]
		r.state = AlertAcknowledged
		m.alertChanged(r, ChangeAcknowledged, m.playerValue(r.cond.Observable, tick, co), tick)
	}
}

func (m *monitoring) alertChanged(r *alertRule, c ChangeKind, v Value, tick int64) {
	m.alertOutbox = append(m.alertOutbox, AlertChange{
		Tick: tick, Rule: r.id, Condition: r.cond.Text, Change: c, Unit: r.cond.Unit, Value: v,
	})
}

// alertStep is tick t's last step, run only while the game is still
// running: on a tick that ends a minute or ran a cash batch it evaluates
// every rule, on any other only the rules set in this tick, in rule order,
// each on its observable's value in the player view once tick t has run
// (no data where the player cannot reach it). Resolved and true
// fires; firing or acknowledged and false resolves; anything else is
// unchanged. A =nodata condition is false until the game's first minute
// has ended (MS §14.3). It reports whether an alert fired. The layer hook
// sees LayerAlerts only when a rule is evaluated.
func (g *Game) alertStep(t int64, cash bool) (fired bool) {
	all, evaluates := g.monitoring.alertsDue(t, cash)
	if !evaluates {
		return false
	}
	g.begin(LayerAlerts)
	fired = g.monitoring.evaluateRules(t, all, g)
	g.end(LayerAlerts)
	return fired
}

// alertsDue tells whether tick t's alert step evaluates every rule (all)
// and whether it evaluates any.
func (m *monitoring) alertsDue(t int64, cash bool) (all, evaluates bool) {
	all = endsMinute(t) || cash
	evaluates = all && len(m.rules) > 0
	for i := 0; !evaluates && i < len(m.rules); i++ {
		evaluates = m.rules[i].fresh
	}
	return all, evaluates
}

// evaluateRules judges the rules of tick t's alert step, every rule when
// all, else those set in the tick, and reports whether an alert fired.
func (m *monitoring) evaluateRules(t int64, all bool, co obsPorts) (fired bool) {
	for i := range m.rules {
		r := &m.rules[i]
		if !all && !r.fresh {
			continue
		}
		v := m.playerValue(r.cond.Observable, t+1, co)
		holds := r.cond.Holds(v) && (r.cond.Op != OpNoData || t+1 >= secondsPerMinute)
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

// clearFresh ends the tick for the rules set in it.
func (m *monitoring) clearFresh() {
	for i := range m.rules {
		m.rules[i].fresh = false
	}
}

// alertStatuses lists the alert rules in the order they were set, each with its
// condition and its alert's state.
func (m *monitoring) alertStatuses() []AlertStatus {
	out := make([]AlertStatus, len(m.rules))
	for i := range m.rules {
		r := &m.rules[i]
		out[i] = AlertStatus{Rule: r.id, Condition: r.cond.Text, State: r.state}
	}
	return out
}

// takeAlertChanges returns the alert changes since the last call, in the
// order they happened, and empties the outbox.
func (m *monitoring) takeAlertChanges() []AlertChange {
	out := m.alertOutbox
	m.alertOutbox = nil
	return out
}

// RuleCount is the number of alert rules set.
func (m *monitoring) RuleCount() int { return len(m.rules) }

// ForceRuleState sets rule i's alert's state, for a test.
func (m *monitoring) ForceRuleState(i int, s AlertState) { m.rules[i].state = s }

// ForceRuleFresh marks rule i as set in the tick being run, for a test.
func (m *monitoring) ForceRuleFresh(i int) { m.rules[i].fresh = true }
