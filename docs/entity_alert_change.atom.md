---
id: entity_alert_change
status: STABLE
layer: ARCHITECTURE
version: 0.1
priority: 2
dependents: []
type: ENTITY
human_name: An alert change: the alert log's entry
tags: [v0.1, architecture, alerting]
parents:
  - [[req_alert_rules]]
  - [[rule_alert_lifecycle]]
---

# An alert change: the alert log's entry

## INTENT
Every change of an alert is recorded with what the watched observable showed, so the alert log and the stream tell exactly when and why an alert fired or resolved.

## THE RULE / LOGIC
- An alert change holds: Tick, the tick being processed when it happened; Rule; Condition, as set; Change, one of fired, resolved, acknowledged, deleted; Unit and Value, the condition's observable's value in its unit, or no data.
- fired and resolved carry the value the evaluation read; acknowledged and deleted carry the observable's value when the action applied.
- Within a tick: first the queue phase's acknowledged and deleted, in the order of the actions; then the alert step's fired and resolved, in rule order.
- Setting a rule records no change: the action log holds it. Deleting a rule records deleted, whatever its alert's state.
- Changes are not game state: they are not encoded and change no hash. The alert log, and reading it since a tick, are the session's journal; the stream's alert message is built from a change.

## TECHNICAL INTERFACE
internal/sim/alerts.go: AlertChange; ChangeKind, with ChangeFired, ChangeResolved, ChangeAcknowledged and ChangeDeleted (fired, resolved, acknowledged, deleted); Game.TakeAlertChanges (module_alert_engine).

## EXPECTATION
- A rule that fires, then resolves, yields fired then resolved, each with the value read.
- Taking the changes empties the outbox, and the state hash is the same whether or not they were taken.
