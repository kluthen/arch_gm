---
id: rule_out_of_memory_kill
status: STABLE
version: 0.5
human_name: A box out of memory is killed and restarts
tags: [v0.1, flow-model, box-states]
parents:
  - [[req_flow_model]]
dependents:
  - [[api_flow_step]]
  - [[rule_step_memory_cost]]
type: RULE
priority: 2
layer: BUSINESS
---

# A box out of memory is killed and restarts

## INTENT
Memory has a consequence, and the game shows its first cascade: a slow database raises the server's in-flight requests until the server runs out of memory.

## THE RULE / LOGIC
A call's memory is its step's mem_mb when given, else the box's memory per in-flight request, so one heavy journey can reach the kill alone. If a box's memory exceeds its RAM at the end of a tick's flow, the out-of-memory killer kills it: from the next tick it is restarting for its boot time, its backlog is dropped, and it comes back up empty. No notice announces it; the player learns of it only through what it causes (a gap in the box's metrics, the customers' reaction).

## TECHNICAL INTERFACE
The box's size (ram_mb) and component parameters; state restarting in the omniscient view only.

## EXPECTATION
A box whose memory passes its RAM is restarting from the next tick for its boot time, then up with an empty backlog; no notice is emitted.
