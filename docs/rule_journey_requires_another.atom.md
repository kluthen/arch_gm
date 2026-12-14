---
id: rule_journey_requires_another
status: STABLE
version: 0.5
tags: [v0.5,gates,call-tree]
dependents:
  - [[specification_scenario_journey_requires]]
  - [[specification_state_gates_section]]
layer: BUSINESS
priority: 2
human_name: A journey may require another
parents:
  - [[req_more_boxes]]
  - [[req_segments_and_journeys]]
type: RULE
---

# A journey may require another

## INTENT
Login is a tiny share of the requests and the most critical journey: a customer who cannot log in does nothing else.

## THE RULE / LOGIC
A journey may name one other journey of the same segment that it requires; chains are allowed, a cycle or a journey of another segment is refused. A journey's criticality is not written down: it follows from its weight and from what cannot be done without it. Each tick, the journey's demand reaching the service is its demand times the product of the previous tick's success of every journey it requires, through the chain; the rest is blocked. Success is one minus the error rate, or 1 when the required journey had no arrivals. At the first tick nothing is blocked. A journey without a requirement is unaffected. There are no sessions: every active customer needs the gate continuously; a scenario wanting "already logged in" puts the auth check in the call trees. A marketing push's visitors pass the same gates, judged on the push's own copy of the gate journey.

## TECHNICAL INTERFACE
Journey field requires; observable <journey>.blocked in the omniscient view.

## EXPECTATION
- With the login box down, every journey requiring login is blocked from the next tick, though its own boxes are up.
- A scenario with no requires computes as before.
