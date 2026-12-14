---
id: rule_blocked_demand_is_failed_demand
status: STABLE
type: RULE
layer: BUSINESS
version: 0.5
human_name: Blocked demand is failed demand to the customer
tags: [v0.5,gates,customer-model]
dependents:
  - [[specification_state_gates_section]]
priority: 2
parents:
  - [[req_full_customer_model]]
  - [[req_more_boxes]]
---

# Blocked demand is failed demand to the customer

## INTENT
A customer who could not get in is a customer who failed; the satisfaction models need no new equation for it.

## THE RULE / LOGIC
Blocked requests never reach the boxes and count as failed requests of their journey, and the segment's minute carries the blocked demand at the blocked journey's weight with an Apdex of 0. The customer model's equations are unchanged.

## TECHNICAL INTERFACE
Minute inputs of the customer model.

## EXPECTATION
- A blocked journey lowers the segment's felt Apdex as failed requests do.
