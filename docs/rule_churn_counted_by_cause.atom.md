---
id: rule_churn_counted_by_cause
status: DRAFT
tags: [v0.1, customer-model, churn]
parents:
  - [[req_customer_model]]
layer: BUSINESS
dependents: []
type: RULE
version: 0.1
priority: 2
human_name: Churn is counted by cause
---

# Churn is counted by cause

## INTENT
The game can say why customers left, as a business owner learns it, without revealing satisfaction.

## THE RULE / LOGIC
Churn keeps one accumulator per cause, so every lost customer is either "unhappy with the service" (dissatisfaction churn) or "for other reasons" (base churn). The customers_lost notice and the result give that split; the split reveals cancellation reasons, not the satisfaction stock.

## TECHNICAL INTERFACE
customers_lost notice text, e.g. "2 customers cancelled their subscription: 1 unhappy with the service, 1 for other reasons."; the result's customers lost by cause.

## EXPECTATION
The two causes add up to the customers lost, in every notice and in the result.
