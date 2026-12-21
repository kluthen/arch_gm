---
id: rule_segment_minute_order
status: DRAFT
human_name: Order of a segment's minute
parents:
  - [[req_full_customer_model]]
type: RULE
layer: BUSINESS
version: 0.3
priority: 2
tags: [v0.3, customer-model]
dependents:
  - [[specification_segment_minute_pipeline]]
  - [[specification_sim_market_api]]
  - [[specification_sim_market_front]]
---

# Order of a segment's minute

## INTENT
Everything a segment does in a minute happens in one fixed order, so what a minute's service caused is read the same way every time.

## THE RULE / LOGIC
In each segment's minute, in this order: satisfaction, then signals, then churn (nothing for a contract segment, whose accounts leave only at renewal), then acquisition, then the conversion of a marketing push's visitors.

## TECHNICAL INTERFACE
Internal to the minute layer; visible through the order of notices.

## EXPECTATION
A minute that ends an incident adds its grievance before churn reads the remembered satisfaction, and its signals are queued before that minute's churn.
