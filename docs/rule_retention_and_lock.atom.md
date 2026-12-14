---
id: rule_retention_and_lock
status: STABLE
type: RULE
version: 0.5
priority: 2
parents:
  - [[req_data_durability]]
layer: BUSINESS
human_name: Retention and object lock
tags: [v0.5,durability,policy]
dependents:
  - [[specification_scenario_policies]]
---

# Retention and object lock

## INTENT
Keeping copies costs space; an immutable copy survives what deletes the others.

## THE RULE / LOGIC
Retention is how long copies are kept; copies older are deleted, whole chains, and a chain goes when its last link expires. An object lock (in days, object storage targets only) forbids deleting a copy before it expires, an operator's mistake or ransomware included, and outlives retention. Retention long enough to reach back before a slow corruption is what saves from it. Retention is kept on each copy as its expiry: changing a policy recomputes its copies' expiry under the new retention, so a shorter retention removes older copies sooner (a locked copy excepted), and deleting a policy keeps its copies' expiry as it was.

## TECHNICAL INTERFACE
Policy retention, object_lock.

## EXPECTATION
- A locked copy older than its retention is kept until its lock expires.
- Shortening a policy's retention removes its older unlocked copies at once.
