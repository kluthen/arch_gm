---
id: rule_alert_conditions_on_signals
status: DRAFT
layer: BUSINESS
priority: 2
parents:
  - [[req_alert_rules]]
  - [[req_signals_without_monitoring]]
dependents:
  - [[specification_signal_observables]]
type: RULE
version: 0.3
human_name: Alert conditions on signals and segment MRR
tags: [v0.3, alerting, signals]
---

# Alert conditions on signals and segment MRR

## INTENT
A player can be woken by what customers say, as a business without monitoring is, and by one segment's revenue moving, as by the company's.

## THE RULE / LOGIC
An alert condition may watch v0.3's business observables: the signals <segment>.tickets or social, then <, <=, > or >=, then an integer (for example social>=5); or a segment's monthly recurring revenue <segment>.mrr, then an operator, then an amount, compared as money exactly as mrr and cash are (for example shop.mrr<500.00). Run conditions may watch them the same way.

## TECHNICAL INTERFACE
Alert and run conditions on <segment>.tickets, social (integers) and <segment>.mrr (money).

## EXPECTATION
- An alert rule shop.tickets>0 fires at the first minute tickets have arrived in the last hour, and resolves an hour after the last one.
- An alert rule shop.mrr<500.00 fires when that segment's MRR falls below 500.00, as mrr<500.00 does for the total.
