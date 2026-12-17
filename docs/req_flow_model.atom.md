---
id: req_flow_model
status: STABLE
layer: BUSINESS
version: 0.5
priority: 1
tags: [v0.1, flow-model]
type: REQUIREMENT
human_name: Flow model: requests as rates through boxes
parents:
  - [[req_run_an_online_service]]
dependents:
  - [[api_flow_step]]
  - [[entity_flow_minute_integrals]]
  - [[rule_call_children_sequential_and_hard]]
  - [[rule_down_box_fails_every_request]]
  - [[rule_one_queue_per_box]]
  - [[rule_out_of_memory_kill]]
  - [[rule_request_holds_upstream_box]]
  - [[rule_saturation_builds_backlog_then_rejects]]
  - [[rule_site_box_serves_when_reachable]]
  - [[specification_flow_call_tree]]
  - [[specification_sim_flow_marks]]
  - [[specification_sim_traffic_api]]
  - [[specification_sim_traffic_plan]]
  - [[specification_sim_traffic_transfers]]
---

# Flow model: requests as rates through boxes

## INTENT
Customers feel the service through how their requests are served. Requests are modelled as rates through boxes, so load, saturation and failures have the consequences a practitioner expects, cheaply enough for the game to run at x10,000.

## THE RULE / LOGIC
- Requests are rates per tick through the boxes of each active segment's journeys, never individual requests: a fixed-step fluid model, analytical queueing below saturation, backlog accumulation above it.
- Arrivals at a journey's first step = the segment's customers (a contract segment's users) × the journey's requests per customer per second at full activity × the segment's activity for its local hour of the week, plus a marketing push's visitors on that segment.
- Step i of a journey runs on a box, calls_i times per request (1 for the first step), using D_i seconds of CPU per call. Each box is one first-in, first-out queue shared by every journey step that crosses it, served at the arrival-weighted mean CPU per call; a box with c vCPUs serves c / D calls per second at that mean D.
- Below saturation, a call waits as in an M/M/c queue (the Erlang C mean wait, with utilisation clamped at 0.99); above saturation a backlog accumulates and adds its own waiting; beyond the box's maximum queue, requests are rejected. Every call at a box waits the same queueing time there.
- A journey's mean response time sums over its call tree (each step's time holds its children's, called in order), each step's wait plus its own CPU per call, each downstream step multiplied by its calls.
- Each tick yields, per journey, the share of requests admitted, the Apdex (response time treated as exponential with that mean: satisfied below the Apdex threshold T, tolerating below 4T, so Apdex = admitted × (1 − ½·e^(−T/R) − ½·e^(−4T/R))) and the error rate (rejections plus timeouts past the client timeout); and per box its backlog, busy share, in-flight requests and memory.
- The equations hold for any call tree: a step may be called by an earlier step, siblings are called one after the other, and a later sibling is not called once an earlier sibling's subtree reaches a box that does not serve; rejection is per call class; a box that appears twice in a tree carries both appearances; a box with disk input/output has an I/O queue after its processor queue, and holds memory per call class. A chain, and a box with one class, compute exactly as before.
- Accepted approximations: response time is exponential (exact for M/M/1); timed-out requests still count as served work, with no retries; below saturation the steady state is reached instantly; work done at earlier steps is not refunded when a later step rejects; queues have no priorities; a rejection by a full queue does not stop a later sibling.

## TECHNICAL INTERFACE
Inputs: each active segment's journeys (requests_per_customer_per_second, apdex_t, timeout, steps of {box, cpu_ms, calls, id, from, mem_mb, io_ops, io_kb, writes_kb}, and a weight under journey_mix) and activity table, a running push's visitors, each box's size (vCPUs, RAM) and component parameters (memory at idle, memory per in-flight request, maximum queue). Outputs: the minute integrals (customer model, signals, sensors) and the omniscient view's per-tick quantities.

## EXPECTATION
- Unit tests reproduce the exact closed forms of the M/M/1 response time R = D/(1 − ρ) at utilisation 0.5, 0.8, 0.9, 0.95 and 0.99, and of the Erlang C wait for c = 1, 4, 16 at 0.8 and 0.9, to a relative 1e−9.
- Randomised checks: the backlog is never negative nor above the maximum queue; the admitted share and the Apdex stay in [0, 1].
- One segment with one journey gives bit for bit the figures of a single class.
