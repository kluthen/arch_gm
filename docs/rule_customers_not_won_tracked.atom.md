---
id: rule_customers_not_won_tracked
status: STABLE
version: 0.3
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
Each minute, under the acquisition model steady_rate, customers not won grow by per_month/(30 × 1440) × (1 − v) × m: the shortfall against the sign-ups the segment would have had with full word of mouth. Under bass, they are the prospects bad word of mouth turned away. A marketing push's visitors who do not sign up add to them. The figure is never shown during play; the result reports it per segment, rounded to one decimal.

## TECHNICAL INTERFACE
The result's customers not won, per segment.

## EXPECTATION
With satisfaction at or below the acquisition threshold, customers not won grow at (1 − independent_share) of the sign-up rate, times the market factor; an outage that lowers satisfaction raises the final figure; a push's visitors met by bad service raise it too.
