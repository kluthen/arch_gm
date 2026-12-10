---
id: rule_segment_feels_weighted_journeys
status: REVIEW
layer: BUSINESS
version: 0.3
priority: 2
type: RULE
human_name: A segment feels its journeys by weight
tags: [v0.3, customer-model, flow]
parents:
  - [[req_segments_and_journeys]]
dependents:
  - [[specification_segment_minute_integrals]]
  - [[specification_segment_minute_pipeline]]
---

# A segment feels its journeys by weight

## INTENT
What customers feel of a minute is the service of the journeys they care about, weighted by how much each matters, so a failing heavy export hurts as the customer says it does.

## THE RULE / LOGIC
Per segment, over a minute's ticks: the weighted exposure is the sum over ticks and journeys of the journey's weight times its arrivals; the minute's Apdex as the segment felt it is the weight-and-arrival-weighted mean of the journeys' Apdex; the active share of the minute is the mean of the segment's activity over its ticks. A segment with one journey of weight 1 has exactly the single-journey figures. A segment whose weighted exposure is below 1e-9 had nobody using the service that minute, and its satisfaction does not change.

## TECHNICAL INTERFACE
The segment's minute integrals, read by its satisfaction, signals and churn models.

## EXPECTATION
- A segment with one journey of weight 1 feels each minute exactly as before journeys could be several.
- A minute with no customer traffic in a segment leaves that segment's satisfaction unchanged.
