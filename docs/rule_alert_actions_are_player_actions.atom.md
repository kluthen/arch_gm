---
id: rule_alert_actions_are_player_actions
status: STABLE
type: RULE
layer: BUSINESS
version: 0.1
priority: 2
human_name: Alert actions are player actions, always available
parents:
  - [[req_alert_rules]]
tags: [v0.1, alerting, actions]
dependents:
  - [[api_session]]
  - [[module_alert_engine]]
  - [[specification_alert_conditions]]
---

# Alert actions are player actions, always available

## INTENT
Alert rules are part of the game played, so they replay exactly, and no scenario can take them away.

## THE RULE / LOGIC
alert_set {rule, condition}, alert_delete {rule} and alert_ack {rule} are player actions: stamped with the tick they apply at, recorded in the save's action log and replayed exactly. They are always available: they belong to the engine, not to the action registry, so a scenario neither lists nor removes them, and they are not in the actions listing (the player reference documents them). They are rejected, and not logged, with invalid_condition, unknown_observable, rule_exists (delete it first), too_many_rules, no_such_rule, not_firing (acknowledging an alert that is not firing or is already acknowledged) or already_pending (another alert action on the same rule accepted for this tick).

## TECHNICAL INTERFACE
archgm game alert set <rule> <condition> | delete <rule> | ack <rule> | list; POST /v1/games/{id}/alerts, DELETE /v1/games/{id}/alerts/{rule}, POST /v1/games/{id}/alerts/{rule}/ack.

## EXPECTATION
Alert actions appear in the save's actions list and replay identically; each rejection code is returned in its case and leaves no trace in the save.
