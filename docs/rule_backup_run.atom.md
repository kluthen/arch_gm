---
id: rule_backup_run
status: STABLE
type: RULE
layer: BUSINESS
version: 0.5
priority: 2
human_name: A backup run
tags: [v0.5,durability,transfers]
parents:
  - [[req_data_durability]]
dependents:
  - [[specification_sim_transfers]]
  - [[specification_state_io_backlog_section]]
---

# A backup run

## INTENT
A backup is real traffic with real costs on real boxes.

## THE RULE / LOGIC
A run moves a copy from its source to its first target, then from the first target to each further one, each a transfer of its own started when the one before completes. At the source it is a workload of 1 MB reads in the source's I/O queue plus processor time for compression and checksums (2,000 ms per GB read, on a database or server); a server's image is read at its disk's rate, unqueued. On the way it is a bulk transfer over the lines between source and target (none for a copy on the source's own box). At the target it is a workload of 1 MB writes in the target's I/O queue; a removable disk writes at its own rate. A run reserves its expected size at the target when it starts, and with less free space it fails "target full". On a database box the reservation and the copies kept there count in its disk reading and can make the database's own writes fail.

## TECHNICAL INTERFACE
Run reports in the player view.

## EXPECTATION
- A run on a nearly full database box can make that database's writes fail.
