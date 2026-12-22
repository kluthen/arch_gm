---
id: specification_sim_class_index
status: REVIEW
type: SPECIFICATION
version: 0.5
priority: 2
tags: [v0.5
parents:
  - [[rule_box_used_twice_counts_twice]]
  - [[rule_more_boxes_changes_nothing_for_old_games]]
  - [[rule_one_queue_per_box]]
  - [[rule_workloads_beyond_customers]]
layer: ARCHITECTURE
human_name: The per-box class index
dependents: []
---

# The per-box class index

## INTENT
Every sum over a box's classes runs in one fixed order, and the tick visits each class a fixed number of times instead of scanning every journey for every box.

## THE RULE / LOGIC
- The layout builds, once, each box's list of the classes that reach it. A class is one step of one tree; a box a tree calls twice has both classes in its list.
- The list follows the flow input's order: the segments' journeys in scenario order, each in file order and step order; then each running marketing push's copies of its target segment's journeys; then the workloads in file order, each in step order; then the workloads made in play, in the order they were laid out. So every sum over a box's classes adds in the order it added before, and a map without workloads or cycles keeps its sums to the bit.
- A marketing push's class copies join the index when the push is laid out and leave it when it ends, as the input is laid out again (specification_flow_call_classes_from_journeys).
- A workload written in the scenario joins the index when the game is built, at the box its first step names and at every box its tree reaches; a segment that is not active still has none of its classes there.
- A workload made in play (a backup run, a restore, a test) is a single-step tree at the box it reads or writes: a database, object storage, or a server for its image's CPU. It adds its class to that box's list when it is laid out and leaves when it ends; the index gains none before then. It adds no call edge, so the order and the back edges stay as the file decided them.
- traffic fills each box's input from its classes through concrete pointers to the boxes, their life and their disks, handed at build (specification_sim_traffic_transfers).
- The tick reads each box's classes from its list for the box's queues, its memory, its sensors and its minute sums.

## TECHNICAL INTERFACE
internal/sim/layout_index.go (the lists and their layout calls); internal/sim/flow_layout.go, internal/sim/market/segments.go and internal/sim/market/push.go (the input laid out again on an activation or a push); internal/sim/tick.go reads the lists. Workloads of the scenario: internal/sim/workloads/workloads.go (chunk 5's drivers feed their arrivals); workloads made in play call the same layout.

## EXPECTATION
- Two segments' journeys through the server give the server one list in segment order, journey order and step order, and the sums equal today's bit for bit.
- A push starting adds its copies to the lists, and ending removes them.
- A workload's class sits after every journey's at the box it loads.
- A class made in play appears in its box's list only from the tick it is laid out.
- A box called twice by one tree lists both classes.
