---
id: specification_flow_call_single_class
status: REVIEW
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
human_name: The flow's call with one class per box, for one segment with one journey
parents:
  - [[rule_flow_reduces_to_single_class]]
  - [[rule_one_queue_per_box]]
priority: 2
tags: [v0.3, flow, determinism, compatibility]
---

# The flow's call with one class per box, for one segment with one journey

## INTENT
A game of one active segment with one journey calls the flow with one class per box, so it plays exactly as it did before the flow took several classes.

## THE RULE / LOGIC
- When the flow's input holds one active segment with one journey (the general input is specification_flow_call_classes_from_journeys), it holds exactly that journey's classes: one class per step of the path, at that step's box, with the step's CPU seconds per call and its calls per request (its other fields at their defaults: the chain's caller, no disk costs, the box's own memory per call). The arrivals at the first step are customers × requests per customer per second × the segment's activity for its local hour.
- Each box on the path therefore carries a single class, and the flow takes that class's CPU per call as the box's mean, without division, as the single-class reduction requires.
- The simulation reads the outputs back as for one journey: each box's backlog carried to the next tick, the out-of-memory signal acted on, the minute integrals advanced from the journey's outputs, every box metered at the size it is billed at.

## TECHNICAL INTERFACE
internal/sim/tick.go: the flow phase's call to internal/flow with its call-class input, here one class per step of the single journey.

## EXPECTATION
- Every game replays to its committed checkpoints, results and streams through the call-class input.
- A one-class input and the single-class expressions give bit-identical outputs, at saturation, with a box down and with no arrivals.
