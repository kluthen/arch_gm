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
- The boxes' record has exactly one method that assigns a box's state, and boxlife is its only caller; no other function assigns the field.
- Loading a saved game sets the states the save holds without that method; it is the one exception, and the decode checks refuse a state the save should not hold (a box up while encrypted, a box restoring with no restore in progress).
- The method assigns the state and the generation the command gives, and does nothing else: the guards, the queues and the boot's end stay in boxlife.
- boxes is not marked split in the ownership table while its state types are in sim: marking it there would make every coordinator function that touches a box a violation; it is marked when its package holds them.

## TECHNICAL INTERFACE
internal/sim/fleet.go: the method fleet.setState(i, st), which assigns the state and gives a new generation; it is called from internal/sim/boxlife.go alone.

## EXPECTATION
- A search of the engine finds one assignment of a box's state outside loading a save, inside that method.
- boxlife is the method's only caller, checked by the ownership table once boxes is marked split.
