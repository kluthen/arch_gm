---
id: rule_remembered_satisfaction
status: DRAFT
type: RULE
layer: BUSINESS
version: 0.3
priority: 2
tags: [v0.3, customer-model, satisfaction]
human_name: Remembered satisfaction
parents:
  - [[req_full_customer_model]]
dependents: []
---

# Remembered satisfaction

## INTENT
The models of the customer model in depth (remembered_hazard churn, bass acquisition, logistic_renewal) and the validator read one figure for how customers remember being served, whatever the satisfaction model.

## THE RULE / LOGIC
Under peak_end, the remembered satisfaction R is clamp((1 - worst_weight) x S + worst_weight x (1 - P) - grievance_penalty x max(0, G - patience), 0, 1), where S is the satisfaction stock (unchanged from the simplest model, with its own parameters and defaults), P the worst episode and G the grievances. A segment shrugs off up to patience grievances; each one beyond costs grievance_penalty. Defaults and ranges: worst_weight 0.3 (0 to 0.9), patience 2 (0 to 20 incidents), grievance_penalty 0.1 (0 to 1). Under asymmetric_stock, R is S. R is read by remembered_hazard, bass, logistic_renewal and the validator. The simplest models keep reading the stock S whatever the satisfaction model: linear_hazard and steady_rate keep their meaning, so under peak_end with only those for churn and acquisition, the memories change nothing but the segment's signals.

## TECHNICAL INTERFACE
peak_end parameters worst_weight, patience, grievance_penalty (beside initial, adequacy, fall_time, rise_time); omniscient observable <segment>.remembered.

## EXPECTATION
- R stays in [0, 1].
- Under asymmetric_stock, every model reading R reads the satisfaction stock.
- With grievances at or below patience, R depends only on the stock and the worst episode.
- Under peak_end, linear_hazard and steady_rate give the same churn and sign-ups as under asymmetric_stock with the same stock parameters.
