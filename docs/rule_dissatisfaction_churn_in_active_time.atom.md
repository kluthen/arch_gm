---
id: rule_dissatisfaction_churn_in_active_time
status: STABLE
type: RULE
human_name: Dissatisfaction churn runs in active time only
tags: [v0.1, customer-model, churn]
dependents: []
layer: BUSINESS
version: 0.1
priority: 2
parents:
  - [[req_customer_model]]
---

# Dissatisfaction churn runs in active time only

## INTENT
Customers cancel while they use the service and find it wanting, not at 02:00 on a Saturday.

## THE RULE / LOGIC
Below the churn threshold θ, dissatisfaction is g = clamp((θ − S)/θ, 0, 1). Each minute, the dissatisfaction accumulator grows by N × dissatisfied_per_active_day × g × f / 1440, where f is the share of the minute customers were active. It is linear in the shortfall and reaches dissatisfied_per_active_day per day of full activity at zero satisfaction. Churn uses the held satisfaction at night and at weekends but advances only when customers come back: a segment that went to bed unhappy resumes leaving the next morning, until it is served well again; the same outage costs the same on a Friday afternoon as on a Monday morning.

## TECHNICAL INTERFACE
Trait model linear_hazard, parameters threshold and dissatisfied_per_active_day; reported as "unhappy with the service".

## EXPECTATION
With satisfaction below the threshold and no activity, the dissatisfaction accumulator does not move; it moves again when activity resumes.
