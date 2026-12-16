---
id: specification_sim_boxes_state_route
status: DRAFT
type: SPECIFICATION
priority: 2
human_name: boxes: one method assigns a box's state
tags: [v0.5.2]
dependents: []
layer: ARCHITECTURE
version: 0.5
parents:
  - [[req_box_states]]
---

# boxes: one method assigns a box's state

## INTENT
A box's state is written at one place in the code, so reading that place shows every way a box changes state, and only the box's owner of life can call it.

## THE RULE / LOGIC
- The boxes package's Fleet has exactly one method that assigns a box's state, SetState, and boxlife is its only caller; no other game function assigns the field.
- Two exceptions exist. Loading a saved game sets the states the save holds without that method, and the decode checks refuse a state the save should not hold (a box up while encrypted, a box restoring with no restore in progress). And a test seam: the Force… methods (ForceState and its kin in boxes/force.go, the books' in books/force.go, the site's in site/force.go, reached through site.ForcesOf, the disks' in disks/force.go and boxlife's in boxlife/force.go) write a field directly, for the tests that put a game in a state the game cannot reach cheaply. They are allowed in test files only; TestNoGameCodeCallsAForce parses every non-test Go file of the repository and fails on a call of a method named Force….
- SetState assigns the state and gives the box a new generation, and does nothing else: the guards, the queues and the boot's end stay in boxlife. A Force assigns without a new generation.
- The ownership table marks boxes split and done: a function outside the package that touches a box's field is a violation.

## TECHNICAL INTERFACE
internal/sim/boxes/boxes.go: the method Fleet.SetState(i, st), called from internal/sim/boxlife/boxlife.go alone; internal/sim/boxes/force.go, internal/sim/books/force.go, internal/sim/site/force.go, internal/sim/disks/force.go and internal/sim/boxlife/force.go: the test seam; internal/sim/forces_test.go: TestNoGameCodeCallsAForce.

## EXPECTATION
- A search of the engine finds one assignment of a box's state outside loading a save and the test seam, inside SetState.
- boxlife is SetState's only caller, checked by the ownership table.
- A call of a Force… method outside a test file fails TestNoGameCodeCallsAForce.
