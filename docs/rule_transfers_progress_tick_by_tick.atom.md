---
id: rule_transfers_progress_tick_by_tick
status: STABLE
dependents:
  - [[specification_sim_durability_receivers]]
  - [[specification_sim_traffic_transfers]]
  - [[specification_sim_transfers]]
type: RULE
version: 0.5
priority: 2
human_name: Transfers progress tick by tick
tags: [v0.5,durability,transfers]
parents:
  - [[req_data_durability]]
layer: BUSINESS
---

# Transfers progress tick by tick

## INTENT
A backup at peak takes longer than one at night; that is the lesson.

## THE RULE / LOGIC
Each tick a transfer asks the source and the target for its asked rate, the lowest of the throttle, its line share and the target's throughput, and moves the lower of what the two queues admitted of it that tick. A line's rate is split equally among the transfers crossing it that tick; a transfer's line share is the lowest of its shares on every line it crosses; a share one transfer cannot use is not handed to the others. Transfers are visited in a fixed order (start tick, policy id, target order, then a saved transfer sequence number), so replays are exact. There are at most 16 policies with at most three targets each, plus one restore or test per box at a time.

## TECHNICAL INTERFACE
Omniscient per-transfer rate and line shares.

## EXPECTATION
- Two transfers on one line each get half its rate.
- The same backup takes longer at peak than at night.
