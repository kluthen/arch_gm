---
id: rule_slow_layers_read_minute_integrals
status: STABLE
version: 0.1
tags: [v0.1, determinism, clock]
parents:
  - [[req_deterministic_simulation]]
type: RULE
layer: BUSINESS
priority: 2
human_name: Slow layers read minute integrals
dependents:
  - [[entity_customer_minute_inputs]]
  - [[entity_flow_minute_integrals]]
  - [[specification_segment_minute_integrals]]
---

# Slow layers read minute integrals

## INTENT
A short outage between two minute boundaries is never lost: what runs once a minute sees the whole minute.

## THE RULE / LOGIC
Over each minute, the flow layer accumulates the offered requests, the request-weighted Apdex, the request-weighted error rate, the activity sum and, per box, the sums its sensor samples need. The customer model and the sensors read these integrals, never a single tick's values, so a 20-second outage is seen in full by both. Rates a scenario writes per month or per day are converted once, at load, into per-minute or per-tick constants; a month counts 30 days for that conversion only, while billing uses calendar months.

## TECHNICAL INTERFACE
Internal to the engine; the minute integrals are also what the omniscient view's minute error rate and later service level indicators read.

## EXPECTATION
A 20-second outage inside one minute changes that minute's Apdex as seen by the customer model and that minute's sensor sample.
