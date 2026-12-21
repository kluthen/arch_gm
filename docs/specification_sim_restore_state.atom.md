---
id: specification_sim_restore_state
status: DRAFT
type: SPECIFICATION
version: 0.5
human_name: A restore: its state split into types
parents:
  - [[rule_restore_button]]
  - [[rule_restore_phases_and_time]]
dependents: []
layer: ARCHITECTURE
priority: 2
tags: [v0.5.2]
---

# A restore: its state split into types

## INTENT
A restore's record stays small enough to read and change: what it holds about its phase, its legs and its way is split into types that each hold their own state and logic, so a change to one never reaches the others and a save taken in any phase still resumes identically.

## THE RULE / LOGIC
- A restore or test is one record per box, restoreState, with at most 20 fields of its own. Its phase state (the phase, its end tick, whether it is paused), its leg state (what the copy and the replay legs move and have left to move) and its way state (how the copy reaches the box: a dump, a carried removable disk, a log) are each a type of their own that the record holds, with its fields and its logic on its own receivers; the commit names the fields each takes.
- No one of these types declares logic on another's receiver, and none holds a pointer to the site, the boxes, the disks or the front: the restores type, which runs the phases, reads those and hands each type the values it needs. A read of the site by a restore (an array lost, a part's id, whether a part is a removable disk) is made in the restores type's own methods, on the concrete site pointer it was built with.
- The order of a restore's phases is unchanged: start, fetch, copy, replay; each type reads or sets its state at the point the phase order had it read or set before, and an effect that happened in one tick still happens in that tick.
- The save of a restore keeps each field's meaning: the restores' encoder and decoder write and read the split state field by field, in the order the fields had, so a save taken in any phase resumes to the same state. The bytes are those of today where the split allows; if they change, the golden procedure moves the saves.
- The test mirror RestoreRec reads its fields from the split state and lays the fields a test sets back over it, a mode and a phase by their names, so the tests' records are unchanged.
- Each type split off is in the ownership table under the restores' owner, and the restoreState line is gone from the exceptions list.

## TECHNICAL INTERFACE
internal/sim/durability/restore_state.go (restoreState and the types split off it: restoreStage, restoreLegs, restoreWay), restore.go (the restores' phases, encoder and decoder), restore_seam.go (RestoreRec, which reads and lays its fields over the split state), restore_seam_test.go; tools/quality/ownership table and tools/quality/type-exceptions.txt (no restoreState line).

## EXPECTATION
- restoreState has at most 20 fields and the per-type size check passes without an exception line for it.
- A save taken in each phase resumes identically; the snapshot sweep, the restore tests and the order tests pass with no expectation changed.
- No type split off the restore holds a pointer to what lies outside durability's types, and none declares logic on another's receiver.
