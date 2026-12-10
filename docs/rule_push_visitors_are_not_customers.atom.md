---
id: rule_push_visitors_are_not_customers
status: DRAFT
dependents:
  - [[specification_marketing_push_state]]
  - [[specification_segment_minute_integrals]]
layer: BUSINESS
version: 0.3
type: RULE
priority: 2
human_name: A push's visitors are not customers
tags: [v0.3, pushes, customer-model, flow]
parents:
  - [[req_marketing_pushes]]
---

# A push's visitors are not customers

## INTENT
A push's visitors load the service without being its customers: what they feel decides only whether they sign up.

## THE RULE / LOGIC
A push's visitors' calls load the boxes like any segment's, but they count neither in the segment's weighted exposure nor in its incidents, satisfaction, signals or renewals. They have minute integrals of their own (weighted exposure and weighted Apdex over the segment's journeys), which only their conversion reads.

## TECHNICAL INTERFACE
Internal to the flow and the minute layer.

## EXPECTATION
A push during an outage changes the segment's satisfaction no more than the same outage without the push, while it loads the server.
