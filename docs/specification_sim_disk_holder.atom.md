---
id: specification_sim_disk_holder
status: DRAFT
priority: 2
human_name: disks.Holder - who stores bytes on a box
tags: [v0.5.2]
dependents: []
version: 0.5
parents:
  - [[specification_sim_disks]]
type: SPECIFICATION
layer: ARCHITECTURE
---

# disks.Holder - who stores bytes on a box

## INTENT
Whatever stores bytes on a box (copies, transfers, restores, logs) tells the disks what it holds, so the disks never import the subsystems above them and a new holder is added without a change to the disks.

## THE RULE / LOGIC
- disks declares an interface, Holder, with one method: the bytes it holds on a box, in GB, added into the box's total. It is defined by its consumer, disks, and implemented by the types above it.
- disks asks its holders when one changes, never per tick or per box in the flow, and in a fixed order that keeps today's sum: copies, transfers, restores, logs.
- Until the holders are cut (a later chunk), the stored totals are still recomputed by durability through disks' addStored command, and Holder is not yet declared.

## TECHNICAL INTERFACE
internal/sim/disks/disks.go (the interface, once declared); implemented by the durability types (copies, transfers, restores) and the logs.

## EXPECTATION
- With holders declared, a total equals the one the single recomputation gave, to the last digit.
- disks imports nothing of durability.
