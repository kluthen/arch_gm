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
  - [[specification_durability_api]]
  - [[specification_sim_transfers]]
  - [[specification_state_io_backlog_section]]
---

# A backup run

## INTENT
A backup is real traffic with real costs on real boxes.

## THE RULE / LOGIC
A run moves a copy from its source to its first target, then from the first target to each further one, each a transfer of its own started when the one before completes; a transfer that finishes ends in the next tick's run phase, so a save taken in any tick resumes. At the source it is a workload of 1 MB reads in the source's I/O queue plus processor time for compression and checksums (2,000 ms per GB read, on a database or server); a server's image is read at its disk's rate, unqueued. On the way it is a bulk transfer over the lines between source and target (none for a copy on the source's own box). At the target it is a workload of 1 MB writes in the target's I/O queue, with the same processor time per GB on a database target; a removable disk writes at its own rate. Unthrottled, the default, a run asks the source disk's whole rate and so takes I/O from the customers' own calls: the throttle and the hour are the player's answer. A run reserves its expected size at the target when it starts, and with less free space it fails "target full". On a database box the reservation and the copies kept there count in its disk reading and can make the database's own writes fail. Changing or deleting a policy stops its run in progress and frees its reservation.

## TECHNICAL INTERFACE
Run reports in the player view: each policy keeps its last 32, each succeeded, failed (with its reason and the target it names), skipped or stopped.

## EXPECTATION
- A run on a nearly full database box can make that database's writes fail.
