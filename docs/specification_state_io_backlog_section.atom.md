---
id: specification_state_io_backlog_section
status: REVIEW
human_name: The I/O backlog section of the state
parents:
  - [[rule_disk_io_is_a_queue]]
  - [[rule_state_encoded_only_when_present]]
type: SPECIFICATION
layer: ARCHITECTURE
priority: 2
tags: [v0.5
dependents: []
version: 0.5
---

# The I/O backlog section of the state

## INTENT
A save keeps each disk queue's backlog, so a saturated disk replays across a save as it runs uninterrupted.

## THE RULE / LOGIC
- An optional section named io_backlog, registered right after the workloads section and before the data section. Present when some step of the scenario has io_ops; decided from the scenario alone.
- It holds, as one float64 each, the I/O queue backlog of each box that carries an I/O class, in the boxes' scenario order. A box carries one when its kind has input/output and some step of the scenario that reaches it has io_ops. The count is fixed by the scenario, so nothing is prefixed.
- A backlog at a box that does not serve is 0, and a backlog is dropped when the box changes state, with its processor's. A backlog at a box with no I/O class is never written. Decoding refuses a value negative, not finite or above the box's maximum queue.

## TECHNICAL INTERFACE
internal/sim/disk.go (the section, its presence condition, encoder and decoder; the backlog carried into the flow's I/O input); internal/sim/encode.go and decode.go (its place in optionalSections).

## EXPECTATION
- A scenario with no io_ops has no io_backlog section and the bytes it had.
- A database whose disk is saturated, saved and restored, queues and rejects as the uninterrupted game does.
- A box with no I/O class has no entry.
