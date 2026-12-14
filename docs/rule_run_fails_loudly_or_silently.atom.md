---
id: rule_run_fails_loudly_or_silently
status: STABLE
type: RULE
layer: BUSINESS
priority: 2
human_name: A run fails and says so, or silently under a broken backup
tags: [v0.5,durability,transfers]
version: 0.5
parents:
  - [[req_data_durability]]
dependents: []
---

# A run fails and says so, or silently under a broken backup

## INTENT
The worst failure is the one that reports success.

## THE RULE / LOGIC
A run fails and says so when its source or a target does not serve or cannot be reached, a target is full or a line on the way is down: no copy is made at that target and the reservation is freed. Under a broken backup a run fails silently: it reports success with the size a good copy would have had, keeps that space, and its copy is unusable.

## TECHNICAL INTERFACE
Run report: succeeded or failed with reason.

## EXPECTATION
- A broken backup's run reports success and its copy occupies space.
