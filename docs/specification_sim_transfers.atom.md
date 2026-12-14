---
id: specification_sim_transfers
status: DRAFT
tags: [v0.5,architecture,durability,transfers]
parents:
  - [[rule_backup_run]]
  - [[rule_line_rate_for_bulk_transfers]]
  - [[rule_saves_resume_with_backups_in_flight]]
  - [[rule_transfers_progress_tick_by_tick]]
dependents: []
type: SPECIFICATION
version: 0.5
human_name: A transfer's state and visiting order
layer: ARCHITECTURE
priority: 2
---

# A transfer's state and visiting order

## INTENT
Transfers move tick by tick in an order no two share, with a state a save restores exactly, so two games with the same seed and saves replay the same backups.

## THE RULE / LOGIC
- A transfer is one leg of a run (source to first target, first target to a further one), a restore leg or a test leg. Its state: its sequence number (the game's counter of transfers created, which no two share), its policy, its leg's source and target, its start tick, its phase and the KB still to move or the phase's end tick, and the reservation it holds at the target.
- Each tick, in the visiting order, a transfer asks the source and the target for its asked rate (the lowest of the throttle, its line share and the target's mb_s) and moves the lower of what the two queues admitted of it. A line's rate is split equally among the transfers crossing it that tick, a transfer's share being the lowest of its shares on every line; a share one cannot use is not handed to the others.
- A run's chain: an incremental extends the latest chain at the first target while that chain's full copy is younger than full_every, a starting copy's chain included; otherwise the run is a full.
- The lines a transfer crosses: a site's switch between two boxes of the site, a site's internet line leaving or entering it, and one cloud line per pair of cloud boxes.
- A run fails when its source or a target does not serve or cannot be reached, a target is full, or a line on the way is down. Each tick the reasons are checked in the order source_down, line_down, unreachable; target_full is checked when a leg starts. The first leg failing ends the run; a later leg failing goes on to the next target, from the first. The run's report names the first failure.
- The visiting order is the start tick, then the policy id, then the target order, then the sequence number. The counter is saved in the durability section, and the transfers in progress follow it in that order.
- The workload class a transfer makes at its source and its target (1 MB reads, 1 MB writes) is a class made in play, laid out when the transfer starts and gone when it ends (specification_sim_class_index). A removable disk's write and a server's image read are rate caps, unqueued.
- A transfer's rate and line shares are omniscient figures; the player view shows only a run's progress share.

## TECHNICAL INTERFACE
internal/sim/transfers.go (the transfer, the visiting order, the tick's moves), internal/sim/durability.go (its place in the section, specification_state_durability_section), internal/sim/couriers.go and continuous.go for the courier and the continuous standing transfer.

## EXPECTATION
- Two transfers on one line each get half its rate; a share one cannot use is not given to the other.
- Two transfers started in one tick are visited by policy id, then target order, then sequence number, whatever the order they were saved in.
- A save mid-transfer resumes identically.
