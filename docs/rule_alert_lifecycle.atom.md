---
id: rule_alert_lifecycle
status: STABLE
parents:
  - [[req_alert_rules]]
version: 0.1
priority: 2
dependents:
  - [[entity_alert_change]]
  - [[module_alert_engine]]
type: RULE
layer: BUSINESS
human_name: Alert lifecycle: resolved, firing, acknowledged
tags: [v0.1, alerting]
---

# Alert lifecycle: resolved, firing, acknowledged

## INTENT
An alert behaves as in a real monitoring tool: it fires, resolves, and can be acknowledged once seen.

## THE RULE / LOGIC
An alert is resolved when its rule is created or when its condition is false at an evaluation (it can fire again); firing when its condition becomes true at an evaluation (it notifies the player); firing and acknowledged once the player acknowledges it (no more notifications, and it cannot fire again until it has resolved). Deleting the rule removes it and resolves its alert; setting it again is the player's decision. When an alert fires it enters the alert log and the stream.

## TECHNICAL INTERFACE
Alert states in the alerts listing, the alert log and the stream's alert messages.

## EXPECTATION
A rule fires when its condition becomes true, resolves when it becomes false and can fire again; an acknowledged alert does not fire again until resolved; deleting a rule resolves its alert.
