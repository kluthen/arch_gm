---
id: specification_sim_traffic_plan
status: DRAFT
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
priority: 2
human_name: traffic: the flow's call trees, handles and values
parents:
  - [[req_flow_model]]
  - [[rule_one_queue_per_box]]
version: 0.5
tags: [v0.5.2]
---

# traffic: the flow's call trees, handles and values

## INTENT
Every source of load describes its call trees once and gets a handle for each; one owner holds all the flow's working values, so a new source of load changes no existing package and no stored address points into another subsystem's slice.

## THE RULE / LOGIC
- A traffic type holds, for every call tree of every source, the flow's working values: the tree's place in the flow's input, its arrivals, its gate's shared success (1 at Add), its retry term and its back-edge values, in one array of its own. A back edge's stored value is an index into that array, never an address into another subsystem's slice.
- Add(group, tree) returns the tree's handle, at build or when a push or a transfer starts; a tree's values exist from Add, before any layout, because the save reads them first. Add copies the tree's path and sets each step's back edge on its copy, from the layout traffic keeps at Build: one allocation at build or at a push's start, none per tick, and no source's path slice is written by the layout. Ask(handle, demand) gives the tree's arrivals for the tick, straight into the input at the tree's place, and returns the demand blocked by the tree's requirement (0 without one). Require(handle, of) gates a tree's arrivals by another tree's success of the previous tick, and SetOn(handle, on) says whether a tree is laid out from the next layout; a segment's activation calls SetOn itself, and the coordinator decides nothing on the market's state. Result(handle) gives, after the run, the tree's arrivals, Apdex and errors. Remove(handle) takes a tree out and panics on a second remove of the same handle; the others keep their order, slots are never reused, and a removed push's back-edge slots are not reused.
- The plan is laid out again at one place in the tick, layoutStep, which ends the run phase after endPushes, when a tree was added or removed or switched on or off or a transfer started or ended, not at each subsystem that changes one; a transfer's start or end in the run phase asks for that layout (NeedsLayout or the durability flag) and never lays out itself. Outside a tick the plan is laid out once at build and once when a save is loaded or restored.
- The sources are registered by sim at build in groups, in today's order: the segments, the pushes, the workloads, the transfers. Inside a group the trees keep their source's own order (for the transfers, durability's visiting order, not the order they were added in). Layout, summation of the classes and both saved sections follow that order. traffic holds no list of sources: a new source is a new group registered by sim and changes no existing package. The groups and the metering order stay the coordinator's, in flowPlan. traffic fills each box's input itself at the start of its run, through concrete pointers to the boxes, their life and their disks handed at Build (specification_sim_traffic_transfers).
- Each source keeps what it makes of a result (a segment's minute sums, the blocked requests, a push's conversion) and what describes its tree (a step's requires); the readers of a tree's place or result read through the handle, no place copied back.
- The gates and back_edges saved sections are written in four parts each: gates as traffic's, market's push count, traffic's, market's blocked integrals; back_edges as traffic's, market's push count, traffic's, traffic's. The sections stay registered by sim.

## TECHNICAL INTERFACE
internal/sim/traffic.go: the traffic type (a type inside sim until the package is cut) with Add, Require, SetOn, Remove, Ask and Result, the groups and the flat lists of gates and back edges laid out with the input. The transfers' trees go through the handles (specification_sim_traffic_transfers); the marks are traffic's (specification_sim_flow_marks). Called by segments, pushes, workloads and transfers, and by the flow phase of the tick; read by the observables and the validator's reads through the handles.

## EXPECTATION
- Determinism holds and a save resumes to the same run; the golden replays and reports move only by the golden procedure, each difference with its cause, no outcome, loss or charge changed.
- Removing a handle twice fails loud.
- No stored address into another subsystem's slice remains, no source's out field is read outside traffic, and no source's path slice is written by the layout.
- The layout has one call site in the tick (layoutStep, at the run phase's end), besides the one at build and the one when a save is loaded or restored.
- api-gateway's tick cost stays within 5 % of the release's measure, with zero allocations per tick.
