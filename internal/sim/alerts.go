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
func (g *Game) ruleIndex(id string) int {
	for i := range g.rules {
		if g.rules[i].id == id {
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
func (g *Game) applyAlert(q *queuedAction) {
	a := q.alertAction
	i := g.ruleIndex(a.Rule)
	switch a.Kind {
	case AlertSet:
		if i >= 0 {
			panic(fmt.Sprintf("sim: alert_set: rule %s is already set", a.Rule))
		}
		if len(g.rules) >= MaxAlertRules {
			panic(fmt.Sprintf("sim: alert_set: rule %s would be rule %d", a.Rule, len(g.rules)+1))
		}
		g.rules = append(g.rules, alertRule{id: a.Rule, cond: q.cond, state: AlertResolved, fresh: true})
	case AlertDelete:
		if i < 0 {
			panic(fmt.Sprintf("sim: alert_delete: no rule %s", a.Rule))
		}
		r := g.rules[i]
		g.rules = append(g.rules[:i], g.rules[i+1:]...)
		g.alertChanged(&r, ChangeDeleted, g.playerValue(r.cond.Observable, g.tick))
	case AlertAck:
		if i < 0 || g.rules[i].state != AlertFiring {
			panic(fmt.Sprintf("sim: alert_ack: rule %s has no firing alert", a.Rule))
		}
		r := &g.rules[i]
		r.state = AlertAcknowledged
		g.alertChanged(r, ChangeAcknowledged, g.playerValue(r.cond.Observable, g.tick))
	}
}

func (g *Game) alertChanged(r *alertRule, c ChangeKind, v Value) {
	g.alertOutbox = append(g.alertOutbox, AlertChange{
		Tick: g.tick, Rule: r.id, Condition: r.cond.Text, Change: c, Unit: r.cond.Unit, Value: v,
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
	all := endsMinute(t) || cash
	evaluates := all && len(g.rules) > 0
	for i := 0; !evaluates && i < len(g.rules); i++ {
		evaluates = g.rules[i].fresh
	}
	if !evaluates {
		return false
	}
	g.begin(LayerAlerts)
	for i := range g.rules {
		r := &g.rules[i]
		if !all && !r.fresh {
			continue
		}
		v := g.playerValue(r.cond.Observable, t+1)
		holds := r.cond.Holds(v) && (r.cond.Op != OpNoData || t+1 >= secondsPerMinute)
		switch {
		case holds && r.state == AlertResolved:
			r.state = AlertFiring
			g.alertChanged(r, ChangeFired, v)
			fired = true
		case !holds && r.state != AlertResolved:
			r.state = AlertResolved
			g.alertChanged(r, ChangeResolved, v)
		}
	}
	g.end(LayerAlerts)
	return fired
}

// clearFresh ends the tick for the rules set in it.
func (g *Game) clearFresh() {
	for i := range g.rules {
		g.rules[i].fresh = false
	}
}

// Alerts lists the alert rules in the order they were set, each with its
// condition and its alert's state.
func (g *Game) Alerts() []AlertStatus {
	out := make([]AlertStatus, len(g.rules))
	for i := range g.rules {
		r := &g.rules[i]
		out[i] = AlertStatus{Rule: r.id, Condition: r.cond.Text, State: r.state}
	}
	return out
}

// TakeAlertChanges returns the alert changes since the last call, in the
// order they happened, and empties the outbox.
func (g *Game) TakeAlertChanges() []AlertChange {
	out := g.alertOutbox
	g.alertOutbox = nil
	return out
}
