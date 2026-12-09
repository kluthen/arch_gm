---
id: rule_frames_carry_span_aggregates
status: REVIEW
type: RULE
layer: BUSINESS
version: 0.1
priority: 2
dependents:
  - [[specification_state_stream]]
human_name: Frames carry span aggregates
tags: [v0.1, api, stream]
parents:
  - [[req_state_stream]]
---

# Frames carry span aggregates

## INTENT
A short outage between two frames is never lost at high speed.

## THE RULE / LOGIC
A frame carries, per observable, the minimum, maximum, mean and last value over the samples in its span, never only the last state.

## TECHNICAL INTERFACE
Frame fields {min, max, mean, last} per box and observable.

## EXPECTATION
A one-minute no-data gap inside a one-hour frame shows in that frame's aggregates.
