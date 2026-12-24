---
id: module_alert_engine
status: STABLE
layer: ARCHITECTURE
version: 0.1
priority: 2
human_name: sim: the alert engine
tags: [v0.1, architecture, simulation, alerting]
parents:
  - [[req_alert_rules]]
  - [[rule_alert_actions_are_player_actions]]
  - [[rule_alert_evaluation_points]]
  - [[rule_alert_lifecycle]]
  - [[rule_step_is_the_only_way_time_moves]]
  - [[rule_tick_processing_order]]
type: MODULE
dependents: []
---

# sim: the alert engine

## INTENT
The player's alert rules live inside the game: set, deleted and acknowledged as player actions, evaluated by the engine at the moments their observables can change, and able to stop a run after the tick an alert fires.

## THE RULE / LOGIC
- State: the rules in the order they were set, each with its id, its condition as set, and its alert's state: resolved, firing, or acknowledged (firing and acknowledged). At most 32 rules. A deleted rule leaves the list; set again, it joins the end.
- The alert actions. Game.QueueAlert(a AlertAction) queues an alert action already checked by its caller for the tick the game is at: Kind alert_set, alert_delete or alert_ack (the save's names), Rule, and Condition for alert_set. Box actions and alert actions form one sequence of player actions, the queue's last class, applied in the order they were queued whatever their kind. Applying alert_set adds the rule, resolved, marked for this tick's alert step; alert_delete removes the rule and resolves its alert with it; alert_ack turns a firing alert acknowledged. An alert action that does not fit the state (a rule already set, a 33rd rule, an unknown rule, acknowledging an alert that is not firing, a condition Game.CheckCondition refuses) was not checked: a bug that panics.
- The alert step, the tick's last, after the game checks and the end-of-game evaluation, runs only while the game is still running. On a tick that ends a minute or ran a cash batch it evaluates every rule; on any other tick only the rules set in this tick. Rules are evaluated in their order, each on its observable's value then (specification_alert_conditions). Until the game's first minute has ended (ticks 0 to 58) a =nodata rule is judged false whatever its value, so a rule on no data set at the start is first judged at tick 59, on the first sample. Transitions: resolved and true becomes firing (fired); firing or acknowledged and false becomes resolved (resolved); everything else is unchanged, so an acknowledged alert cannot fire again until it has resolved.
- The daily checkpoint is taken after the alert step, once every step of the tick has run.
- The layer hook gains LayerAlerts, between the checks and the day, called only on a tick whose alert step evaluates at least one rule.
- The rules are a type of their own within the monitoring package. The engine says which rules hold the speed, those whose alert is firing and unacknowledged, in the order they were set (specification_sim_speed_holds_read).
- The alert log's source: each change (fired, resolved, acknowledged, deleted) goes to an outbox as it happens (entity_alert_change); Game.TakeAlertChanges() returns those since the last call and empties it.
- Game.Alerts() lists the rules in order, each with its id, its condition and its alert's state (AlertResolved, AlertFiring, AlertAcknowledged, written resolved, firing and acknowledged).
- Stepping: Game.Step(n int64, stopOnAlert bool) (Stop, error). With stopOnAlert, it stops after the first tick in which an alert fired, with the reason alert (StopAlert); without it, it runs on whatever fires. The reasons are done, ended and alert; when the n-th tick is the firing tick, the reason is alert. The game cannot end on a tick an alert fires, since the alert step runs only while the game runs.
- The rules and their alerts' states are game state: the alerts section of specification_state_encoding.

## TECHNICAL INTERFACE
internal/sim/monitoring/rules.go: the rules, their evaluation and the rules holding the speed; internal/sim/monitoring/alerts.go: AlertAction, AlertState and its three values, AlertStatus, AlertChange; internal/sim/monitoring/view.go: Alerts, SpeedHolds. internal/sim/alerts.go: Game.QueueAlert and the alert step's call. internal/sim/tick.go: the alert step, LayerAlerts, the checkpoint after the alert step, StopAlert, Game.Step(n int64, stopOnAlert bool).

## EXPECTATION
- A rule fires when its condition becomes true, resolves when it becomes false, and fires again; an acknowledged alert does not fire again until it has resolved; deleting a rule resolves its alert.
- A rule set on a condition that already holds fires at the tick it is set, except a =nodata rule set before the first minute's end: it stays resolved until tick 59 and fires then only if the box was down throughout the first minute; on an up box it never fires.
- A crash fires app.cpu=nodata and resolves app.cpu>80 at the first minute's end for which the box was down throughout.
- Step(n, true) stops after the firing tick with the reason alert; Step(n, false) runs its n ticks.
