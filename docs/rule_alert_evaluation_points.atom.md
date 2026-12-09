---
id: rule_alert_evaluation_points
status: STABLE
human_name: When alert rules are evaluated
parents:
  - [[req_alert_rules]]
dependents:
  - [[module_alert_engine]]
  - [[specification_state_encoding]]
layer: BUSINESS
version: 0.1
priority: 2
tags: [v0.1, alerting]
type: RULE
---

# When alert rules are evaluated

## INTENT
Alerts react at the moments their observables can change, and the same game always fires the same alerts.

## THE RULE / LOGIC
Rules are evaluated in the last step of a tick, after the game checks, while the game is still running: at every tick that ends a minute (sensor samples, customer counts, unbilled hosting), at every tick with a cash batch, and at the tick a rule is created (against the current values). Evaluation reads only the player view's values, and its result is game state, included in the state hash.

## TECHNICAL INTERFACE
Internal to the engine; visible as alert changes in the alert log and stream.

## EXPECTATION
A rule created on a condition that already holds fires at its creation tick; two states differing only in hidden fields give the same evaluations.
