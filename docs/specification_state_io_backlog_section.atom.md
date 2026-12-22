---
id: specification_state_io_backlog_section
status: REVIEW
human_name: The I/O backlog section of the state
parents:
  - [[rule_backup_run]]
  - [[rule_disk_io_is_a_queue]]
  - [[rule_state_encoded_only_when_present]]
type: SPECIFICATION
layer: ARCHITECTURE
priority: 2
tags: [v0.5,architecture,io,save]
dependents: []
version: 0.5
---

# The I/O backlog section of the state

## INTENT
A save keeps each disk queue's backlog, so a saturated disk replays across a save as it runs uninterrupted.

## THE RULE / LOGIC
- An optional section named io_backlog, registered right after the workloads section and before the data section. Present when some step of the scenario has io_ops, or when a backup can run (the scenario declares policies, or makes set_policy, backup or restore available or unlockable); decided from the scenario alone.
- It holds, as one float64 each, the I/O queue backlog of each box that carries an I/O class, in the boxes' scenario order. Without a backup that can run, a box carries one when its kind has input/output and some step of the scenario that reaches it has io_ops. When a backup can run, every box whose kind has input/output carries one, since a run's 1 MB reads and writes queue at a database or object storage box with no io_ops step. The count is fixed by the scenario, so nothing is prefixed.
- A backlog at a box that does not serve is 0, and a backlog is dropped when the box changes state, with its processor's. A backlog at a box with no I/O class is never written. Decoding refuses a value negative, not finite or above the box's maximum queue.

## TECHNICAL INTERFACE
internal/sim/disks/codec.go (EncodeIO and DecodeIO, the io_backlog part's encoder and decoder), internal/sim/disks/disks.go (the backlog carried into the flow's I/O input, kept by KeepIO and emptied by DropIO), internal/sim/disk.go (the section's registration and presence condition); internal/sim/encode.go and decode.go (its place in optionalSections). Both halves are built, the backup half with the runs (internal/sim/durability/transfers.go).

## EXPECTATION
- A scenario with no io_ops and no backup that can run has no io_backlog section and the bytes it had.
- A database whose disk is saturated, saved and restored, queues and rejects as the uninterrupted game does.
- A box with no I/O class has no entry.
- A scenario with a policy and no io_ops step has an entry for each database and object storage box.
