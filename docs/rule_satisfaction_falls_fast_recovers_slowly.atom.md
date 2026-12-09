---
id: rule_satisfaction_falls_fast_recovers_slowly
status: STABLE
type: RULE
version: 0.1
human_name: Satisfaction falls fast and recovers slowly
tags: [v0.1, customer-model]
parents:
  - [[req_customer_model]]
layer: BUSINESS
priority: 2
dependents: []
---

# Satisfaction falls fast and recovers slowly

## INTENT
Bad service is remembered longer than good service, so repeated incidents and peaks matter more than averages.

## THE RULE / LOGIC
Each minute with traffic, satisfaction moves toward the minute's Apdex as customers felt it (X, the request-weighted mean): S ← S + k·(X − S), with k = 1 − exp(−60·f/τ), where f is the share of the minute customers were active and τ is fall_time when X is below S, rise_time otherwise. Both times count active time: a minute at half activity moves the stock as much as half a minute at full activity. Under a pattern repeated every day, satisfaction settles near the level where its falls and its climbs balance (the settle level), which for a daily slow hour lies far below what the average Apdex suggests.

## TECHNICAL INTERFACE
Trait model asymmetric_stock with parameters initial, fall_time, rise_time (adequacy serves the validator and the result).

## EXPECTATION
Satisfaction falls toward a bad minute's Apdex faster than it climbs back toward a good one; a minute at half activity moves it as half a minute at full activity.
