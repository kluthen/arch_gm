package monitoring

import (
	"fmt"
	"slices"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/sim/clock"
)

// rules are the alert rules and their alerts, with the outbox of their
// changes. They hold no figure: what judges them is handed the figures.
// @spec-link [[specification_sim_speed_holds_read]]
// @spec-link [[module_alert_engine]]
type rules struct {
	list   []alertRule // in the order they were set
	outbox []AlertChange
}

// alertRule is one alert rule and its alert.
type alertRule struct {
	id    string
	cond  Condition // checked
	state AlertState
	fresh bool // set in the tick being run: never outlives its tick
}

// figures is what the rules ask for: observable i's value once ticks
// 0 … at−1 have run, and how it reaches the player.
type figures interface {
	Read(i int, at int64) (Value, Answer)
}

// RuleIndex is the index of rule id, −1 when there is none.
func (rs *rules) RuleIndex(id string) int {
	return slices.IndexFunc(rs.list, func(r alertRule) bool { return r.id == id })
}

// apply applies a queued alert action (Monitoring.Apply).
// @spec-link [[module_alert_engine]]
// @spec-link [[rule_alert_lifecycle]]
func (rs *rules) apply(f figures, a AlertAction, cond Condition, tick int64) {
	i := rs.RuleIndex(a.Rule)
	switch a.Kind {
	case AlertSet:
		if i >= 0 {
			panic(fmt.Sprintf("sim: alert_set: rule %s is already set", a.Rule))
		}
		if len(rs.list) >= MaxAlertRules {
			panic(fmt.Sprintf("sim: alert_set: rule %s would be rule %d", a.Rule, len(rs.list)+1))
		}
		rs.list = append(rs.list, alertRule{id: a.Rule, cond: cond, state: AlertResolved, fresh: true})
	case AlertDelete:
		if i < 0 {
			panic(fmt.Sprintf("sim: alert_delete: no rule %s", a.Rule))
		}
		r := rs.list[i]
		rs.list = append(rs.list[:i], rs.list[i+1:]...)
		v, _ := f.Read(r.cond.Observable, tick)
		rs.changed(&r, ChangeDeleted, v, tick)
	case AlertAck:
		if i < 0 || rs.list[i].state != AlertFiring {
			panic(fmt.Sprintf("sim: alert_ack: rule %s has no firing alert", a.Rule))
		}
		r := &rs.list[i]
		r.state = AlertAcknowledged
		v, _ := f.Read(r.cond.Observable, tick)
		rs.changed(r, ChangeAcknowledged, v, tick)
	}
}

// @spec-link [[entity_alert_change]]
func (rs *rules) changed(r *alertRule, c ChangeKind, v Value, tick int64) {
	rs.outbox = append(rs.outbox, AlertChange{
		Tick: tick, Rule: r.id, Condition: r.cond.Text, Change: c, Unit: r.cond.Unit, Value: v,
	})
}

// Due tells whether tick t's alert step evaluates every rule (all)
// and whether it evaluates any.
// @spec-link [[module_alert_engine]]
// @spec-link [[rule_alert_evaluation_points]]
func (rs *rules) Due(t int64, cash bool) (all, evaluates bool) {
	all = clock.EndsMinute(t) || cash
	evaluates = all && len(rs.list) > 0
	for i := 0; !evaluates && i < len(rs.list); i++ {
		evaluates = rs.list[i].fresh
	}
	return all, evaluates
}

// evaluate judges the rules of tick t's alert step (Monitoring.Evaluate).
// @spec-link [[rule_absent_data_is_data]]
// @spec-link [[module_alert_engine]]
// @spec-link [[rule_alert_lifecycle]]
func (rs *rules) evaluate(f figures, t int64, all bool) (fired bool) {
	for i := range rs.list {
		r := &rs.list[i]
		if !all && !r.fresh {
			continue
		}
		v, how := f.Read(r.cond.Observable, t+1)
		if how == NotMonitored {
			continue
		}
		holds := r.cond.Holds(v) && (r.cond.Op != OpNoData || t+1 >= calendar.SecondsPerMinute)
		switch {
		case holds && r.state == AlertResolved:
			r.state = AlertFiring
			rs.changed(r, ChangeFired, v, t)
			fired = true
		case !holds && r.state != AlertResolved:
			r.state = AlertResolved
			rs.changed(r, ChangeResolved, v, t)
		}
	}
	return fired
}

// speedHolds lists the rules that hold the speed, in the order they were
// set: those whose alert is firing and unacknowledged. It reads the rules'
// states alone: a rule no longer judged, its figure not monitored, still
// holds.
// @spec-link [[specification_sim_speed_holds_read]]
// @spec-link [[rule_firing_alert_drops_speed_to_x1]]
// @spec-link [[rule_held_speeds_shown_held]]
func (rs *rules) speedHolds() []string {
	var out []string
	for i := range rs.list {
		if rs.list[i].state == AlertFiring {
			out = append(out, rs.list[i].id)
		}
	}
	return out
}

// ClearFresh ends the tick for the rules set in it.
func (rs *rules) ClearFresh() {
	for i := range rs.list {
		rs.list[i].fresh = false
	}
}

// Statuses lists the alert rules in the order they were set, each with its
// condition and its alert's state.
func (rs *rules) Statuses() []AlertStatus {
	out := make([]AlertStatus, len(rs.list))
	for i := range rs.list {
		r := &rs.list[i]
		out[i] = AlertStatus{Rule: r.id, Condition: r.cond.Text, State: r.state}
	}
	return out
}

// TakeChanges returns the alert changes since the last call, in the
// order they happened, and empties the outbox.
func (rs *rules) TakeChanges() []AlertChange {
	out := rs.outbox
	rs.outbox = nil
	return out
}
