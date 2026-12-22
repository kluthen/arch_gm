package sim

// @spec-link [[entity_alert_change]]
// @spec-link [[req_alert_rules]]
// @spec-link [[rule_alert_lifecycle]]
// @spec-link [[rule_notices_are_not_alerts]]
// @spec-link [[rule_absent_data_is_data]]
// @spec-link [[rule_hardware_health_sensor]]

import "fmt"

// QueueAlert queues an alert action, already checked by its caller, for
// the tick the game is at. Box actions and alert actions form one sequence
// of player actions, applied in the order they were queued whatever their
// kind. An action of an unknown kind, or setting a condition CheckCondition
// refuses, was not checked: a bug that panics.
// @spec-link [[module_alert_engine]]
// @spec-link [[rule_alert_actions_are_player_actions]]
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

// alertStep is tick t's last step, run only while the game is still
// running: on a tick that ends a minute or ran a cash batch it evaluates
// every rule, on any other only the rules set in this tick, in rule order,
// each on its observable's value in the player view once tick t has run
// (no data where the player cannot reach it). Resolved and true
// fires; firing or acknowledged and false resolves; anything else is
// unchanged. A =nodata condition is false until the game's first minute
// has ended (MS §14.3). It reports whether an alert fired. The layer hook
// sees LayerAlerts only when a rule is evaluated.
// @spec-link [[module_alert_engine]]
// @spec-link [[rule_alert_evaluation_points]]
func (g *Game) alertStep(t int64, cash bool) (fired bool) {
	all, evaluates := g.monitoring.Due(t, cash)
	if !evaluates {
		return false
	}
	g.begin(LayerAlerts)
	fired = g.monitoring.Evaluate(t, all)
	g.end(LayerAlerts)
	return fired
}
