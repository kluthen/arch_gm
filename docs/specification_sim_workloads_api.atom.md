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
- A workloads package under internal/sim holds the scenario's workloads and third parties, with their drivers, call trees, minute sums and the third parties' lost events. It imports the leaves, registry, scenario, flow, detmath and traffic, never sim, market or durability; it sits above traffic in the layering.
- Built once by sim from the scenario, with traffic, the segments' index by id (segByID, which flowPlan gives to it) and a reader of a segment's activity and active customers, defined by workloads as its consumer and implemented by the coordinator; the workloads' trees are added to traffic as the workloads group, in file order, and each workload keeps its tree's handle.
- Exported, in the order of the minute: Build; Arrivals (each workload's arrivals for the tick, asked of traffic); AddMinute (the minute's sums from the flow's results) and Minute (the minute's end); the observables' reads (the workload's rate, success and lost, the third party's lost), given to sim to register; the saved outputs, EncodeOutputs and DecodeOutputs. The workloads' own state section is written and read by free functions of the package; sim registers the section around them.
- A workload's caller (the box a step is called from) is traffic's exported callerBox on traffic's pathStep; the workloads' back edges are set by traffic through the handles, not written by workloads.
- No field is read from outside. Test-only forces, if any, are in force.go.

## TECHNICAL INTERFACE
internal/sim/workloads/: workloads.go (the workloads and third parties, their build and minute) and codec.go (the state section and the saved outputs). Called by sim (the coordinator, tick, observables). deps_test.go allows workloads to import the leaves, registry, scenario, flow, detmath and traffic, widened only by what the moved code imports outside sim.

## EXPECTATION
- A game's determinism holds and a save resumes to the same run; the golden replays and reports move only by the golden procedure, each difference with its cause, no outcome, loss or charge changed.
- No package outside workloads touches its fields; the ownership check passes with workloads marked split and done.
- workloads imports nothing of sim, market or durability; deps_test.go passes.
