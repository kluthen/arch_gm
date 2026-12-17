---
id: specification_sim_traffic_api
status: DRAFT
type: SPECIFICATION
layer: ARCHITECTURE
priority: 2
version: 0.5
human_name: traffic package: exported API
tags: [v0.5.2]
dependents: []
parents:
  - [[req_flow_model]]
  - [[rule_one_queue_per_box]]
---

# traffic package: exported API

## INTENT
The flow's input, its call trees and its marks are kept by one package that holds no pointer to the game, so every source of load asks it through named methods and nothing outside it names the flow's input.

## THE RULE / LOGIC
- A traffic package under internal/sim holds the traffic type, exported, with the plan of specification_sim_traffic_plan, the transfers' trees of specification_sim_traffic_transfers and the marks of specification_sim_flow_marks. It imports the leaves, flow, scenario, registry, boxes, site, boxlife and disks, never sim, workloads, market or durability.
- Built once by sim, by Build(layout, box count, fleet, boxlife, disks), with the layout of the scenario's boxes and the fleet, the boxlife and the disks as concrete pointers. The marks read the site's hardware and the boxlife through MarkFrom(site, boxlife), which sim calls once the reach, the disks and durability are built, not inside Build; either is nil where the game has none. The marks' two interfaces, siteMarks and lifeMarks, point downward and are gone, and so is the coordinator's siteReach adapter.
- Exported, in the order a tick uses them: Build and MarkFrom; Group, Add, Insert, Remove, SetOn, Require and NeedsLayout for the trees; Ask and Result, Outputs and Classes for the run's figures; Index, SetTick, SetActivity, Run and Written for the run; BoxIndex, BoxInput and BoxOut for a box's place in the input and its output; Reach and Layout for the layout; SetLost for the share of a box's data lost, told by durability. The marks are computed inside Run's preparation, not called from outside. Reads of the plan, in read.go: Input, Order, BackEdges (the BackEdge records), Place, Success, IsGate, BackStep, BackValues and GroupTrees.
- PathStep, a call tree's step, StepCosts, and CallerBox, the box a step is called from (a pure function of a path and a step), live in traffic and are exported from it; workloads, the market and the coordinator's site joins call them. The layout of the boxes' order and of the back edges (Layout, NewLayout and the layout's back-edge test) moves with it; gatesSection and backEdgesSection stay in sim as the coordinator's list of parts, with the four parts each of specification_sim_traffic_plan.
- traffic's saved parts are free functions of the package, one pair per part the plan names, taking the traffic and the codec: EncodeSuccesses and DecodeSuccesses (the gates part, a group's gate trees' successes) and EncodeBacks and DecodeBacks (the back_edges part), registered by sim in its sections; the metering order and the groups stay the coordinator's, in flowPlan, which gives segByID to workloads.
- No field is read from outside; nothing outside names the flow's input. Test-only forces, if any, are in force.go.

## TECHNICAL INTERFACE
internal/sim/traffic/: traffic.go (the type, the groups and trees), marks.go (the marks), layout.go (the layout and the back edges), read.go (the reads of the plan), codec.go (the saved parts). Called by sim (the coordinator, tick, segments, pushes, transfers, site joins), workloads and durability. deps_test.go allows traffic to import the leaves, flow, scenario, registry, boxes, site, boxlife and disks, widened only by what the moved code imports outside sim.

## EXPECTATION
- A game's determinism holds and a save resumes to the same run; the golden replays and reports move only by the golden procedure, each difference with its cause.
- No package outside traffic names the flow's input; the ownership check passes with traffic marked split and done.
- traffic declares no interface to a package below it, or the reason is recorded with the commit.
- traffic imports nothing above it; deps_test.go passes.
