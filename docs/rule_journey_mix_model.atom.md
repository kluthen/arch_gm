---
id: rule_journey_mix_model
status: DRAFT
parents:
  - [[req_segments_and_journeys]]
dependents:
  - [[specification_flow_call_classes_from_journeys]]
layer: BUSINESS
priority: 2
human_name: Journey model journey_mix
tags: [v0.3, customer-model, flow, catalogue]
type: RULE
version: 0.3
---

# Journey model journey_mix

## INTENT
A segment uses the service through several endpoints, and cares about some more than others whatever their share of requests: a monthly export is rare, heavy and important.

## THE RULE / LOGIC
The journey trait gains the model journey_mix beside request_response. It lists 1 to 6 journeys, each with an id unique within the segment, a label, a weight, and request_response's own parameters with their names, units, ranges and rules (requests_per_customer_per_second, apdex_t, timeout at least four times apdex_t, steps of {box, cpu_ms, calls}). The weight (0.1 to 100, default 1) says how much the journey matters to the customer. Journey j of segment s receives, per tick, the segment's customers (or, for a contract segment, its users) times the journey's rate times the segment's activity at that tick, plus a marketing push's visitors on that segment.

## TECHNICAL INTERFACE
Trait model journey_mix: {journeys: [{id, label, weight, requests_per_customer_per_second, apdex_t, timeout, steps}]}.

## EXPECTATION
- A journey_mix with seven journeys, two journeys with the same id, or a journey whose timeout is under four times its apdex_t, is refused.
- A journey's arrivals scale with the segment's customers (or users) and its activity, and with a push's visitors when one runs.
