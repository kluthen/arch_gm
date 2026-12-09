---
id: specification_flow_call_single_class
status: REVIEW
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.3
human_name: The simulation's call to the flow with one class per box
parents:
  - [[rule_flow_reduces_to_single_class]]
  - [[rule_one_queue_per_box]]
priority: 2
tags: [v0.3, flow, determinism, compatibility]
---

# The simulation's call to the flow with one class per box

## INTENT
The flow's multi-class equations go into the engine while every game still builds one segment with one journey, so the change is proved to alter nothing before several segments use it.

## THE RULE / LOGIC
- The simulation calls the flow, each tick, through the flow's call-class input, giving it exactly the classes of its one segment's one journey: one class per step of the path, at that step's box, with the step's CPU seconds per call and its calls per request. The arrivals at the first step stay customers × requests per customer per second × the segment's activity for its local hour.
- Each box therefore carries a single class, and the flow takes that class's CPU per call as the box's mean, without division, as the single-class reduction requires.
- The simulation reads the outputs back exactly as before: each box's backlog carried to the next tick, the out-of-memory signal acted on, the minute integrals advanced from the journey's outputs, every box metered at the size it is billed at.
- Building several segments' and journeys' classes is not part of this call; it belongs to the per-segment minute pipeline.

## TECHNICAL INTERFACE
internal/sim/tick.go: the flow phase's call to internal/flow with its call-class input, one class per step of the single journey.

## EXPECTATION
- Every game replays to its committed checkpoints, results and streams through the call-class input.
- A one-class input and the single-class expressions give bit-identical outputs, at saturation, with a box down and with no arrivals.
