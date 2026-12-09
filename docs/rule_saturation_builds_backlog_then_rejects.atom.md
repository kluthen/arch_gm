---
id: rule_saturation_builds_backlog_then_rejects
status: REVIEW
tags: [v0.1, flow-model]
type: RULE
priority: 2
parents:
  - [[req_flow_model]]
dependents: []
layer: BUSINESS
version: 0.1
human_name: Saturation builds a backlog, then rejects
---

# Saturation builds a backlog, then rejects

## INTENT
Overload behaves as it does in production: latency climbs first, errors follow.

## THE RULE / LOGIC
When arrivals at a box exceed its capacity, its backlog grows by the excess each second and adds backlog ÷ capacity seconds of waiting. Once the backlog reaches the box's maximum queue, the extra requests are rejected (HTTP 503). Latency therefore climbs for seconds before errors start, and the backlog drains only once the load falls below capacity.

## TECHNICAL INTERFACE
Component parameter max_queue per box; the omniscient view shows each box's backlog.

## EXPECTATION
A box driven past capacity shows a growing backlog and response time, then a non-zero error rate once its backlog reaches max_queue; the backlog never exceeds max_queue.
