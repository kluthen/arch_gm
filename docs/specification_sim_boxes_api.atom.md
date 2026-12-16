---
id: specification_sim_boxes_api
status: DRAFT
version: 0.5
priority: 2
human_name: boxes package: exported API and read methods
tags: [v0.5.2]
parents:
  - [[req_box_states]]
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
---

# boxes package: exported API and read methods

## INTENT
What each box is (its state, size, queue, readings, sensors, minute sums) is held by one package that holds no pointer to the game, so the subsystems above read a box through named methods and only boxlife changes its state.

## THE RULE / LOGIC
- A boxes package under internal/sim holds the fleet type, exported, with the same state it holds today: the boxes, the lookup by id, the sizes by id, the sensors and each box's minute sums. It imports only the leaves, the registry, scenario and flow, never sim.
- One method assigns a box's state outside loading a save, SetState, which gives the box a new generation; boxlife is its only caller. The commands Await, EmptyQueue, Bill, RunBilled are the other writes, in the order today's code calls them.
- Reads are exported methods, one for each private read the tests and the other subsystems make: Count, ID, IDs, State, Size, BootTime, Own, Readings, Due, Completion, SizeOf, and the reads chunk 9 added: Profile, BoxSpec, BilledSize, Index, Stores, AnyStores. The sensors' observables type (SensorObservables) lives here and sim keeps a name for it.
- The saved box state keeps its bytes: the fleet encodes and decodes its own part through the codec. A box state's number (StateCode) and its inverse (the decode of that number, rejecting a number out of range) are one function each way here, replacing the two inline decodes of the boxes' part and of the recovery record.

## TECHNICAL INTERFACE
internal/sim/boxes/boxes.go: the fleet type and its commands and reads above, StateCode and its inverse, Encode and Decode. Called by sim (the coordinator, boxes.go's registry adapter, tick, hardware and the views), boxlife (SetState, Await, EmptyQueue, StateCode and its inverse), disks, traffic and the other subsystems through reads only. deps_test.go allows boxes to import the leaves, registry, scenario and flow.

## EXPECTATION
- Every test that read a box's field reads it through a method, with the same expected values.
- The save of the boxes' part and of a recovery record keeps its bytes; golden replays pass unchanged.
- No package outside boxes touches its fields; the ownership check passes with boxes marked split and done.
- boxes imports nothing above it; deps_test.go passes.
