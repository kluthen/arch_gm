---
id: rule_customers_not_won_tracked
status: REVIEW
version: 0.1
tags: [v0.1, customer-model, acquisition]
layer: BUSINESS
priority: 2
human_name: Customers not won are tracked
parents:
  - [[req_customer_model]]
dependents: []
type: RULE
---

# Customers not won are tracked

## INTENT
Show what an outage costs in growth, which is often more than it costs in churn.

## THE RULE / LOGIC
Each minute, customers not won grow by per_month/(30 × 1440) × (1 − v) × m: the shortfall against the sign-ups the segment would have had with full word of mouth. The figure is never shown during play; the result reports it, rounded to one decimal.

## TECHNICAL INTERFACE
The result's customers not won, per segment.

## EXPECTATION
With satisfaction at or below the acquisition threshold, customers not won grow at (1 − independent_share) of the sign-up rate, times the market factor; an outage that lowers satisfaction raises the final figure.
