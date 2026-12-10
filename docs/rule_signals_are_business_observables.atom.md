---
id: rule_signals_are_business_observables
status: DRAFT
layer: BUSINESS
priority: 2
human_name: Signals are business observables
tags: [v0.3, signals, visibility, alerting]
version: 0.3
parents:
  - [[req_player_view]]
  - [[req_signals_without_monitoring]]
dependents:
  - [[specification_signal_observables]]
  - [[specification_ui_v03_store_slices]]
type: RULE
---

# Signals are business observables

## INTENT
Tickets and mentions are business figures a company has without monitoring, and a player learns to use them by watching them.

## THE RULE / LOGIC
<segment>.tickets (the tickets that arrived in the segment in the last 60 minutes) and social (the company's mentions, all segments, in the last 60 minutes) are business observables in the player view: no sensor grants them, they have a history like the other business figures, and alert rules may watch them. social is a reserved identifier.

## TECHNICAL INTERFACE
Observables <segment>.tickets and social in the state, the history read, stream frames and alert conditions.

## EXPECTATION
- An alert rule on <segment>.tickets or social is accepted on a scenario with no sensor.
- A segment named social is refused.
