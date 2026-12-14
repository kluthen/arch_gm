---
id: rule_policy_estimate
status: STABLE
type: RULE
layer: BUSINESS
priority: 2
human_name: The estimate shown before saving
tags: [v0.5,durability,policy,view]
parents:
  - [[req_data_durability]]
version: 0.5
dependents:
  - [[specification_ui_v05_durability_slices]]
  - [[specification_v05_durability_view]]
---

# The estimate shown before saving

## INTENT
Protection has a price, and the player sees it before paying.

## THE RULE / LOGIC
Saving a policy shows its estimate, labelled a projection, from what the player can see: space at each target (copies kept under retention times their size, against the target's free space), storage money (cloud object storage), egress per run (what leaves the cloud for a site), disk load at the source (throttle against the source disk, and the run's duration), line load (against the slowest line on the way, and its duration), restore time from the latest copy at today's rates with no other transfer running, and worst-case RPO (the interval between copies, or the log segment for continuous). An incremental's size is estimated from its past runs, or 5% of the data a day until it has some. Its assumptions: the way is the one a run takes; copies kept are the retention over the interval, rounded up (for an incremental, with a full every full_every); a continuous policy keeps no copies, its space 5% of the data a day over the retention, its RPO one minute; the restore is from the first target, from a copy not yet tested, over the whole chain; egress per run is at the egress price without the month's free GB (the month's other runs use it), the same price the ledger charges; a target's free space is its capacity less what its box uses now; a removable disk keeps one copy. The data's tier sits beside it. The reports say what actually happened.

## TECHNICAL INTERFACE
Player view policy estimate.

## EXPECTATION
- The estimate's lines match a hand computation.
