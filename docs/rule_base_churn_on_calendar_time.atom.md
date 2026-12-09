---
id: rule_base_churn_on_calendar_time
status: REVIEW
parents:
  - [[req_customer_model]]
dependents: []
human_name: Base churn runs on calendar time
type: RULE
layer: BUSINESS
version: 0.1
priority: 2
tags: [v0.1, customer-model, churn]
---

# Base churn runs on calendar time

## INTENT
Some customers leave for reasons that have nothing to do with the service, whatever the player does.

## THE RULE / LOGIC
Base churn stands for budgets, closures and failed cards. Every minute, its accumulator grows by N × base_per_month / (30 × 1440), on calendar time, whatever the activity or the satisfaction.

## TECHNICAL INTERFACE
Trait model linear_hazard, parameter base_per_month; reported as "other reasons".

## EXPECTATION
A healthy service still loses customers at the base rate, reported as other reasons.
