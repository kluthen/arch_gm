---
id: rule_remembered_hazard_churn
status: REVIEW
version: 0.3
human_name: Churn model remembered_hazard
tags: [v0.3, customer-model, churn]
dependents: []
type: RULE
layer: BUSINESS
priority: 2
parents:
  - [[req_full_customer_model]]
---

# Churn model remembered_hazard

## INTENT
Customers leave on how they remember being served, not only on how they feel this minute.

## THE RULE / LOGIC
The churn model remembered_hazard is the simplest model's linear hazard with the remembered satisfaction in place of the satisfaction stock: the same parameters (threshold, base_per_month, dissatisfied_per_active_day), the same defaults, the same accumulators and the same two causes (unhappy with the service, other reasons). Dissatisfaction churn still advances only in active time, and base churn on calendar time.

## TECHNICAL INTERFACE
Churn trait model remembered_hazard; the customers_lost notice and the result's customers lost by cause.

## EXPECTATION
With peak_end, repeated short incidents past the segment's patience lower the remembered satisfaction below the threshold and cost customers unhappy with the service, where linear_hazard on the stock alone would cost none.
