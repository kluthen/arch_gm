---
id: rule_request_holds_upstream_box
status: STABLE
type: RULE
version: 0.1
priority: 2
layer: BUSINESS
human_name: A request holds its box while it waits downstream
tags: [v0.1, flow-model]
parents:
  - [[req_flow_model]]
dependents:
  - [[api_flow_step]]
---

# A request holds its box while it waits downstream

## INTENT
Dependencies cascade: a slow database makes the server it serves heavier.

## THE RULE / LOGIC
A call holds its box for its own response time plus the time of the calls it makes downstream. The requests in flight at a box are its admitted rate times that holding time (Little's law), and a box's memory is its memory at idle plus its in-flight requests times the memory each one uses. So a slow database raises the server's in-flight count and memory.

## TECHNICAL INTERFACE
Component parameters base_mem_mb and mem_per_inflight_mb per box; the player sees the result as the box's mem percentage.

## EXPECTATION
Slowing the database raises the server's in-flight requests and memory.
