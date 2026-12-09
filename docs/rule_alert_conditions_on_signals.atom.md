---
id: rule_alert_conditions_on_signals
status: DRAFT
layer: BUSINESS
priority: 2
parents:
  - [[req_alert_rules]]
  - [[req_signals_without_monitoring]]
dependents: []
type: RULE
version: 0.3
human_name: Alert conditions on signals
tags: [v0.3, alerting, signals]
---

# Alert conditions on signals

## INTENT
A player can be woken by what customers say, as a business without monitoring is.

## THE RULE / LOGIC
An alert condition may watch the signals: <segment>.tickets or social, then <, <=, > or >=, then an integer (for example social>=5).

## TECHNICAL INTERFACE
Alert conditions on <segment>.tickets and social.

## EXPECTATION
An alert rule shop.tickets>0 fires at the first minute tickets have arrived in the last hour, and resolves an hour after the last one.
