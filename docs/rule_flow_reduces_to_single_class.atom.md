---
id: rule_flow_reduces_to_single_class
status: REVIEW
priority: 2
human_name: The flow reduces bit for bit to one class
tags: [v0.3, flow, determinism, compatibility]
dependents:
  - [[specification_flow_call_classes_from_journeys]]
  - [[specification_flow_call_single_class]]
type: RULE
layer: BUSINESS
version: 0.3
parents:
  - [[req_deterministic_simulation]]
  - [[rule_one_queue_per_box]]
---

# The flow reduces bit for bit to one class

## INTENT
Generalising the flow to several call classes changes nothing for a game with one, so every earlier game replays to the same checkpoints.

## THE RULE / LOGIC
When a box carries a single call class (every scenario of one segment with one journey), the flow computes exactly the single-class equations: the box's mean CPU per call is that class's own, taken, not computed by division, and every expression is the single-class one, bit for bit.

## TECHNICAL INTERFACE
Internal to the flow; a unit test of the reduction.

## EXPECTATION
The reduction test passes, and the golden replays of single-segment, single-journey games reach their committed checkpoints.
