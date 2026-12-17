---
id: rule_one_queue_per_box
status: STABLE
human_name: One queue per box, shared by its call classes
layer: BUSINESS
version: 0.5
tags: [v0.3, flow, traffic-mix]
parents:
  - [[req_flow_model]]
  - [[req_segments_and_journeys]]
dependents:
  - [[rule_flow_reduces_to_single_class]]
  - [[specification_flow_call_classes_from_journeys]]
  - [[specification_flow_call_single_class]]
  - [[specification_flow_io_queue]]
  - [[specification_sim_box_order]]
  - [[specification_sim_class_index]]
  - [[specification_sim_traffic_api]]
  - [[specification_sim_traffic_plan]]
  - [[specification_sim_traffic_transfers]]
type: RULE
priority: 2
---

# One queue per box, shared by its call classes

## INTENT
Heavy calls delay cheap ones: a box's traffic mix decides how long every request waits there, which is the lesson of the traffic mix, kept as cheap as one queue per box.

## THE RULE / LOGIC
A call class is one step of one journey of one segment, as its box sees it, with its own arrival rate and its own CPU seconds per call. A box is one first-in, first-out queue shared by all its classes, with no priorities. The flow's per-box equations run once per box per tick on the classes' totals: the arrival rate is the sum of the classes' rates; the service time is their arrival-weighted mean CPU per call (the unweighted mean over the active segments' classes when nothing arrives); saturation, rejections, utilisation, backlog and memory follow from these as for a single class. The queueing wait is the same for every class at the box; a class's time at the box is that wait plus its own CPU per call; its admitted calls are its arrivals times the box's admitted share. Boxes are computed callers before callees; a call's arrivals are its caller's admitted calls times the step's calls, and rejection is per call class. A box with disk input/output also has one I/O queue after its processor queue, shared by its I/O classes. Each journey's admitted share, response time, Apdex and error rate follow from its own times at the boxes it crosses. The backlog is counted in calls and served at the current mix's mean; response times are treated as exponential for Apdex.

## TECHNICAL INTERFACE
Internal to the flow; visible through each journey's Apdex, rate and error rate in the omniscient view and through the boxes' sensor metrics.

## EXPECTATION
- Two journeys at one box, one cheap and one heavy: raising the heavy journey's rate raises the cheap journey's response time.
- Every journey crossing a box sees the same queueing wait there.
