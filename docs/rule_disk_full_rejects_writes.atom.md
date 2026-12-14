---
id: rule_disk_full_rejects_writes
status: STABLE
human_name: A full disk rejects writes and serves reads
layer: BUSINESS
version: 0.5
tags: [v0.5,data,disk]
parents:
  - [[req_more_boxes]]
dependents:
  - [[specification_state_data_section]]
type: RULE
priority: 2
---

# A full disk rejects writes and serves reads

## INTENT
A disk filling up is a classic outage with a calm look: the box stays up and reads go on.

## THE RULE / LOGIC
At the minute's end the data at a box is capped at its capacity, net of the copies kept there; the cap stops the data's growth and never shrinks it below its size at the minute's start. From the next tick every write call at that box is rejected, reads go on, and the box stays up. The box's disk reading never exceeds 1. Room comes back by resizing (cloud), more or larger disks (site), or by deleting copies kept there. A resize to a disk smaller than the data is refused.

## TECHNICAL INTERFACE
Observable <box>.disk; action refusal code disk_too_small, path params.size.

## EXPECTATION
- A database whose data fills its disk rejects writes and serves reads.
- A resize below the data is refused.
