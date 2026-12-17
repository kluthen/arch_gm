---
id: specification_sim_workloads_api
status: DRAFT
type: SPECIFICATION
human_name: workloads package: exported API
tags: [v0.5.2]
parents:
  - [[rule_workload_drivers]]
  - [[rule_workloads_beyond_customers]]
dependents: []
layer: ARCHITECTURE
priority: 2
version: 0.5
---

# workloads package: exported API

## INTENT
The load that no customer journey produces (the scenario's workloads and their third parties) is kept by one package that holds no pointer to the game, so a workload asks the flow only through traffic's handles and reads the segments only through what it is handed.

## THE RULE / LOGIC
- A workloads package under internal/sim holds the scenario's workloads and third parties, with their drivers, call trees, minute sums and the third parties' lost events. It imports the codec leaf, calendar, customers, registry, scenario, flow, detmath and traffic, never sim, market or durability; it sits above traffic in the layering.
- Built once by sim, by Build(scenario, registry set, a box's index by id, the segments' ids), from the scenario; the segments are read through Segments, defined by workloads as its consumer and implemented by the coordinator: a segment's activity and its active customers, by the segment's index, given to each Arrivals call and kept no longer than it. AddTrees adds the workloads' trees to traffic as the workloads group, in file order, and each workload keeps its tree's handle.
- Exported, in the order of the minute: Build and AddTrees; EachCaller (each step called from a place, for the boxes' callers the site's reach is planned from); Arrivals (each workload's arrivals for the tick, asked of traffic); AddMinute (the minute's sums from the flow's results) and Minute (the minute's end). The reads: Len and Workload(i), ThirdPartyLen and ThirdParty(i); a workload's ID, Tree (its handle), Path, Arrived, Rate and Success (the last minute's share of arrivals admitted, and whether it has data); a third party's ID, Lost (the current minute's) and Last (the last minute's), given to sim to register as observables. The saved outputs are EncodeOutputs and DecodeOutputs; the workloads' own state section is EncodeState and DecodeState, free functions of the package, and sim registers the section around them.
- A workload's caller (the box a step is called from) is traffic's exported CallerBox on traffic's PathStep; the workloads' back edges are set by traffic through the handles, not written by workloads.
- No field is read from outside. Test-only forces, if any, are in force.go.

## TECHNICAL INTERFACE
internal/sim/workloads/: workloads.go (the workloads and third parties, their build and minute), read.go (their reads) and codec.go (the state section and the saved outputs). Called by sim through workloads_game.go (the segments' reads, the callers, the observables and the state section), the coordinator and the tick. deps_test.go allows workloads to import the leaves, calendar, customers, registry, scenario, flow, detmath and traffic, widened only by what the moved code imports outside sim.

## EXPECTATION
- A game's determinism holds and a save resumes to the same run; the golden replays and reports move only by the golden procedure, each difference with its cause, no outcome, loss or charge changed.
- No package outside workloads touches its fields; the ownership check passes with workloads marked split and done.
- workloads imports nothing of sim, market or durability; deps_test.go passes.
