---
id: req_marketing_pushes
status: DRAFT
layer: BUSINESS
version: 0.3
tags: [v0.3, customer-model, events, pushes]
priority: 1
human_name: Marketing pushes
parents:
  - [[req_full_customer_model]]
  - [[req_run_an_online_service]]
dependents:
  - [[rule_marketing_owns_its_pushes]]
  - [[rule_push_announcement]]
  - [[rule_push_conversion_by_service_quality]]
  - [[rule_push_visitors_are_not_customers]]
  - [[specification_marketing_push_state]]
  - [[specification_sim_market_api]]
  - [[specification_sim_market_front]]
type: REQUIREMENT
---

# Marketing pushes

## INTENT
A campaign, a conference talk or a forum post brings a burst of prospects who try the service and sign up by how it held up while they tried: a launch is wasted by an outage, and a large push is a flash crowd on servers sized for normal days.

## THE RULE / LOGIC
- A marketing push is made by a scenario event of kind marketing_push, or by an accepted offer's start_push effect. Its target is a self_serve segment, never a contract one: who the prospects would become.
- Parameters: prospects (required, 1 to 100,000), how many come over the push; duration (required, 10 minutes to 30 days), over which they arrive evenly; visit_length (default 10 minutes, 1 minute to 4 hours), how long each trial visit lasts; conversion (default 0.1, 0 to 1), the share who sign up if the service held up; min_apdex (default 0.5, 0 to 0.95), at or below which nobody signs up; announce (none by default, at_start or ahead); ahead (1 hour to 30 days, with announce ahead only), how long before the start.
- Traffic: prospects arrive at prospects / duration per minute; each visits for visit_length at full activity, whatever the hour, on the segment's journeys at its per-customer rates. The visitors in the system are the arrivals per minute times the visit length in minutes.
- Converts join the segment's stock, with no satisfaction of their own; customers who leave go back to the market under bass, or simply leave under steady_rate.

## TECHNICAL INTERFACE
Scenario event {kind: marketing_push, target: <segment>, timing, expect: felt, params: {prospects, duration, visit_length, conversion, min_apdex, announce, ahead}}.

## EXPECTATION
- A push of 6,000 prospects over a day brings about 4.2 arrivals per minute and, with 10-minute visits, about 42 visitors in the system.
- A push targeting a contract segment is refused.
