---
id: rule_frames_carry_span_aggregates
status: STABLE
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
A frame carries, per box observable, the minimum, maximum, mean and last value over the samples in its span, never only the last state, with two counts: the minute samples that fell in the span, and the minutes in the span that had no data. When no sample fell in the span (most live frames at low speed), the four values repeat the latest sample, so an absent value means only that the latest sample is no data. The count of minutes without data keeps a short gap inside an otherwise valued span visible at high speed.

## TECHNICAL INTERFACE
Frame fields {min, max, mean, last, samples, nodata_minutes} per box and observable; null for a value with no data.

## EXPECTATION
A one-minute no-data gap inside a one-hour frame shows in that frame's aggregates and in its nodata_minutes; a frame in which no sample fell has samples 0 and repeats the latest sample.
