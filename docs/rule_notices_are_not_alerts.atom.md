---
id: rule_notices_are_not_alerts
status: STABLE
type: RULE
layer: BUSINESS
human_name: Notices are not alerts
tags: [v0.1, visibility, notices, alerting]
parents:
  - [[req_visibility_and_availability]]
version: 0.1
priority: 2
dependents: []
---

# Notices are not alerts

## INTENT
The game's own messages and the player's alerts stay distinct, so only the player decides what wakes them.

## THE RULE / LOGIC
A notice is the game's own message: the player does not define it, and it never changes the speed. An alert comes only from a rule the player set; it can fire, resolve and be acknowledged, and it drops the speed to x1. A player who wants to be woken when customers leave sets an alert rule on customers.

## TECHNICAL INTERFACE
Separate journals: notices and the alert log.

## EXPECTATION
A customers_lost notice never changes the speed.
