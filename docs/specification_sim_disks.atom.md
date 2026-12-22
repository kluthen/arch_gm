---
id: specification_sim_disks
status: DRAFT
priority: 2
tags: [v0.5.2]
parents:
  - [[req_data_durability]]
dependents:
  - [[specification_sim_disk_holder]]
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
human_name: disks - what each box's disk holds
---

# disks - what each box's disk holds

## INTENT
What a box's disk holds, how full it is and how its queue stands are written by one owner through a few named commands, so the recomputation of the stored totals, the flow plan and the box's changes of state cannot reach into the disks' fields, and a save keeps the bytes it had.

## THE RULE / LOGIC
- A disks package under internal/sim holds the disks type, which owns each box's disk state: the data sizes and the KB written to each in the minute, the I/O queue backlogs, the stored total per box beside its own data and the cloud object storage boxes' GB-days of the month. It holds no index into the flow's input. It saves its two parts, io_backlog and data, in the order they have.
- The data's losses, and whether its RPO and RTO objectives failed, are not the disks': they are durability's loss state, one record per data indexed as the data are, read and written by the losses and the restores there.
- Every write goes through a command, in the order today's code writes: resetStored and addStored(box, GB) (the stored totals, durability's recomputation calling addStored once per holder in the order the total is summed today, so the last digit of a sum keeps); keepIO(box, output) and dropIO(box) (a box's disk queue kept from the flow's output, or emptied when the box changes state); addWritten(box, KB) (the KB one writing class of the tick's flow wrote at a box, added to the minute's writes of the data the box holds, called by traffic per writing class in today's order); addWrites(outs) (the minute's admitted KB onto each data, from the flow's outputs); growData(tick) (the data's growth at the minute's end, which can fail on a bad growth); closeStorageDay(t, start) (the object storage's GB-days of the day); setDataGB(k, gb) (a data's size set to a restored copy's).
- Reads are answers, not fields: a box's used GB, its capacity, whether its disk is full, its I/O rates, whether it stores copies rather than data, the data a box holds, a data's size.
- The recomputation of the stored totals stays with durability; the question of who stores bytes on a box is asked of the holders by durability for now and by disks once the holders implement an interface of disks' own.

## TECHNICAL INTERFACE
internal/sim/disks/disks.go (the disks type, its commands and reads) and internal/sim/disks/codec.go (its two parts' encoder and decoder, its section presence condition), with internal/sim/disk.go registering the two sections; called by internal/sim/durability/ (transfers.go, restore.go, recovery.go, losses.go, continuous.go, estimate.go, holders.go), internal/sim/traffic (the writes), internal/sim/tick.go, and boxlife (DropIO, downward). The ownership table marks disks split, with its files records.

## EXPECTATION
- No function outside disks touches its fields: the ownership check passes with disks marked split.
- A game's determinism holds and a save resumes to the same run; the golden replays and reports move only by the golden procedure, each difference with its cause, no outcome, loss or charge changed.
- The stored totals sum in the same order as before.
- A box's change of state empties its disk queue after the hardware's end of boot and the box's own change, as boxlife orders it.
