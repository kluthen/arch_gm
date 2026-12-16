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
- A boxes package under internal/sim holds the fleet type (Fleet), exported: the boxes, the lookup by id, the sizes by id, the sensors and each box's minute sums. It imports only the leaves, the registry, scenario and flow, never sim.
- One method assigns a box's state outside loading a save, SetState, which gives the box a new generation; boxlife is its only caller (specification_sim_boxes_state_route). The commands Await, EmptyQueue, Bill, RunBilled and SetBacklog are the other writes, in the order the game's code calls them; AddSensor registers a sensor.
- Reads are exported methods, one for each read the tests and the other subsystems make: Count, ID, IDs, Index, State, Gen (the box's generation), Pending (its pending completion's tick), Backlog, Size (the size id), CurrentSize (the size's entry, read in place), SizeOf (a size by id), SizeID, BilledSize, BootTime, Own, Profile, Stores, AnyStores, Due, Completion, and BoxSpec (the box's spec, a pointer read in place, not a copy). Readings(i) is a view of the box's readings, not a copy: the caller never writes through it. The minute sums are read with BoxMinute(i), and Minute(i) gives the sums to add the tick to. The sensors' observables type (SensorObservables) lives here and sim keeps a name for it.
- The saved box state keeps its bytes: the fleet encodes and decodes its own part through the codec. A box state's number (StateCode) and its inverse (DecodeState, rejecting a number out of range) are one function each way here, used by the boxes' part and by the recovery record.

## TECHNICAL INTERFACE
internal/sim/boxes/boxes.go: Fleet, its commands and reads above, StateCode and DecodeState, Encode and Decode; internal/sim/boxes/minutes.go: BoxMinute, Minute, ClearMinutes, EncodeMinute and DecodeMinute; internal/sim/boxes/force.go: the test seam (Force… methods), called from test files only. Called by sim (the coordinator, boxes.go's registry adapter, tick, the site joins and the views), boxlife (SetState, Await, EmptyQueue, StateCode and DecodeState), disks, traffic and the other subsystems through reads only. deps_test.go allows boxes to import the leaves, registry, scenario and flow.

## EXPECTATION
- Every test that read a box's field reads it through a method, with the same expected values.
- The save of the boxes' part and of a recovery record keeps its bytes; golden replays pass unchanged.
- No package outside boxes touches its fields; the ownership check passes with boxes marked split and done.
- boxes imports nothing above it; deps_test.go passes.
