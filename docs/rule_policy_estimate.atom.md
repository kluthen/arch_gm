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
dependents: []
---

# The estimate shown before saving

## INTENT
Protection has a price, and the player sees it before paying.

## THE RULE / LOGIC
Saving a policy shows its estimate, labelled a projection, from what the player can see: space at each target (copies kept under retention times their size, against the target's free space), storage money (cloud object storage), egress per run (what leaves the cloud for a site), disk load at the source (throttle against the source disk, and the run's duration), line load (against the slowest line on the way, and its duration), restore time from the latest copy at today's rates with no other transfer running, and worst-case RPO (the interval between copies, or the log segment for continuous). An incremental's size is estimated from its past runs, or 5% of the data a day until it has some. The data's tier sits beside it. The reports say what actually happened.

## TECHNICAL INTERFACE
Player view policy estimate.

## EXPECTATION
- The estimate's lines match a hand computation.
