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
- disks declares an interface, Holder, with one method: the bytes it holds on a box, in GB, added into the box's total. It is defined by its consumer, disks, and implemented by the types above it. The question is asked by a free function of disks, or replaces the stored-size commands it supersedes, not by a method of Disks.
- The holders are asked in a fixed order that keeps today's sum, to the last digit: copies (a copy's GB on its target), transfers (a transfer's reservation at its target), tests (a test restore's copy and log GB on its box; the other restores hold nothing), then logs (a continuous policy's KB waiting at its source box, then its shipped log at its first target, per policy in the policies' order). The order is the one durability's restock uses today; restock is gone once the holders are declared.
- disks asks its holders when one changes, never per tick or per box in the flow.
- A holder that is not yet a type of its own (the restores) is asked through the coordinator until it is.

## TECHNICAL INTERFACE
internal/sim/disks/disks.go (the interface and the free function that asks); implemented by the durability copies and transfers types, the tests (restores) and the logs (continuous policies).

## EXPECTATION
- With holders declared, a total equals the one the single recomputation gave, to the last digit, in the order copies, transfers, tests, logs.
- disks imports nothing of durability; Disks has no new method.
