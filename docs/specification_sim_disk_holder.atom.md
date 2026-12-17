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
- disks declares an interface, Holder, with one method, Hold(Stored): the bytes it holds on each box, in GB, added into the box's total through Stored.Add(box, gb). It is defined by its consumer, disks, and implemented by the types above it. The question is asked by a free function of disks, AskHolders(d, holders...), which clears the totals and asks each holder in the order given; it replaces the stored-size commands and is not a method of Disks.
- The holders are asked in a fixed order that keeps today's sum, to the last digit: copies (a copy's GB on its target), transfers (a transfer's reservation at its target), tests (a test restore's copy and log GB on its box; the other restores hold nothing), then logs (a continuous policy's KB waiting at its source box, then its shipped log at its first target, per policy in the policies' order). The coordinator gives that order to AskHolders.
- disks asks its holders when one changes, never per tick or per box in the flow.
- A holder that is not yet a type of its own (the restores) is asked through the coordinator until it is: the tests holder reads the coordinator's restores.

## TECHNICAL INTERFACE
internal/sim/disks/holder.go (Holder, Stored and AskHolders); implemented in internal/sim by heldCopies (copies.go), heldTransfers (transfers.go), heldTests (holders.go, the restores) and heldLogs (continuous.go); the coordinator's askHolders (holders.go) gives the order.

## EXPECTATION
- With holders declared, a total equals the one the single recomputation gave, to the last digit, in the order copies, transfers, tests, logs.
- disks imports nothing of durability; Disks has no new method.
