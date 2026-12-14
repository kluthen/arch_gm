---
id: rule_no_traffic_no_satisfaction_change
status: STABLE
parents:
  - [[req_customer_model]]
type: RULE
layer: BUSINESS
priority: 2
human_name: No traffic, no satisfaction change
tags: [v0.1, customer-model]
dependents: []
version: 0.1
---

# No traffic, no satisfaction change

## INTENT
Only failures customers perceive count.

## THE RULE / LOGIC
A minute in which nobody uses the service (offered requests below 1e−9) leaves satisfaction untouched. A crash at 3 a.m. that ends before anyone is active costs nothing. There is no idle drift. The one exception is a data loss settled in the minute: its shock is read with traffic or without, so a loss settled at 3 a.m. still moves satisfaction.

## TECHNICAL INTERFACE
Customer model, minute layer.

## EXPECTATION
A crash entirely inside a period of zero activity leaves satisfaction, customers and cash bit-identical to a run without it.
