---
id: specification_sim_box_order
status: REVIEW
version: 0.5
tags: [v0.5
parents:
  - [[rule_circular_dependencies]]
  - [[rule_more_boxes_changes_nothing_for_old_games]]
  - [[rule_one_queue_per_box]]
type: SPECIFICATION
priority: 2
human_name: The simulation's order of boxes
dependents: []
layer: ARCHITECTURE
---

# The simulation's order of boxes

## INTENT
The flow computes a box after the boxes that feed it whatever map the scenario draws, and a map of the server and the database computes in the order it always did.

## THE RULE / LOGIC
- The layout fixes one order of the boxes, the order the flow indexes them in, when the game is built. Callers come before callees: the calls graph's topological order.
- Ties, and the choice inside a cycle, go by first reach: the boxes in the order the segments' journeys reach them (segment, journey, step order), then the boxes the workloads reach first (workloads in file order), then every other box in scenario order. Where every remaining box waits on another, the first-reached remaining box is placed next.
- A call whose callee's box comes before its caller's is a back edge. Its class is told so in the layout, on traffic's copy of the tree's path (the source's own path slice is never written), and takes its caller's admitted calls of the previous tick (specification_state_back_edges_section); every other class takes this tick's. An acyclic map has no back edge.
- On every map of the earlier versions the order is the server, then the database.
- The order is decided from the scenario alone: a workload made in play adds no call edge and moves no box.

## TECHNICAL INTERFACE
internal/sim/layout_index.go (the order and its back edges, computed once at layout); internal/sim/flow_layout.go (buildOrder, which hands the layout to traffic), internal/sim/market/segments.go (describes the journeys' trees; the order of the boxes the journeys reach), internal/sim/traffic/traffic.go (the flow input's boxes in that order); the class's caller and back-edge marks in the flow input are set by the layout, on the copy of the path traffic keeps for each tree.

## EXPECTATION
- A map of the server and the database lays out as before.
- A box called by two others comes after both.
- A cycle A to B to A to C is laid out in one order, with the call back into A the one back edge, the same on every build of the same scenario.
- A scenario's boxes the journeys never reach come last, in scenario order.
