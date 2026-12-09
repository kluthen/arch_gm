---
id: req_flow_model
status: STABLE
layer: BUSINESS
version: 0.1
priority: 1
tags: [v0.1, flow-model]
type: REQUIREMENT
human_name: Flow model: requests as rates through boxes
parents:
  - [[req_run_an_online_service]]
dependents:
  - [[api_flow_step]]
  - [[entity_flow_minute_integrals]]
  - [[rule_down_box_fails_every_request]]
  - [[rule_one_queue_per_box]]
  - [[rule_out_of_memory_kill]]
  - [[rule_request_holds_upstream_box]]
  - [[rule_saturation_builds_backlog_then_rejects]]
---

# Flow model: requests as rates through boxes

## INTENT
Customers feel the service through how their requests are served. Requests are modelled as rates through boxes, so load, saturation and failures have the consequences a practitioner expects, cheaply enough for the game to run at x10,000.

## THE RULE / LOGIC
- Requests are rates per tick through the boxes of a segment's journey, never individual requests: a fixed-step fluid model, analytical queueing below saturation, backlog accumulation above it.
- Arrivals at the first step = customers × requests per customer per second at full activity × the segment's activity for its local hour of the week.
- Step i of the journey runs on a box, calls_i times per request (1 for the first step), using D_i seconds of CPU per call; a box with c vCPUs serves c / D_i calls per second.
- Below saturation, a call waits as in an M/M/c queue (the Erlang C mean wait, with utilisation clamped at 0.99); above saturation a backlog accumulates and adds its own waiting; beyond the box's maximum queue, requests are rejected.
- The mean response time sums along the path, each downstream step multiplied by its calls.
- Each tick yields the share of requests admitted, the Apdex (response time treated as exponential with that mean: satisfied below the Apdex threshold T, tolerating below 4T, so Apdex = admitted × (1 − ½·e^(−T/R) − ½·e^(−4T/R))), the error rate (rejections plus timeouts past the client timeout), and per box its backlog, busy share, in-flight requests and memory.
- The equations hold for a journey of any length; the current topology has two steps, the server (one call) then the database (q queries per request).
- Accepted approximations: response time is exponential (exact for M/M/1); timed-out requests still count as served work, with no retries; below saturation the steady state is reached instantly; work done at earlier steps is not refunded when a later step rejects.

## TECHNICAL INTERFACE
Inputs: the segment's journey (requests_per_customer_per_second, apdex_t, timeout, steps of {box, cpu_ms, calls}) and activity table, each box's size (vCPUs, RAM) and component parameters (memory at idle, memory per in-flight request, maximum queue). Outputs: the minute integrals (customer model, sensors) and the omniscient view's per-tick quantities.

## EXPECTATION
- Unit tests reproduce the exact closed forms of the M/M/1 response time R = D/(1 − ρ) at utilisation 0.5, 0.8, 0.9, 0.95 and 0.99, and of the Erlang C wait for c = 1, 4, 16 at 0.8 and 0.9, to a relative 1e−9.
- Randomised checks: the backlog is never negative nor above the maximum queue; the admitted share and the Apdex stay in [0, 1].
