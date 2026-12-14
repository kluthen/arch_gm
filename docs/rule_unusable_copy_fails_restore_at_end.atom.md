---
id: rule_unusable_copy_fails_restore_at_end
status: STABLE
dependents:
  - [[specification_sim_restore]]
type: RULE
layer: BUSINESS
tags: [v0.5,durability,restore]
version: 0.5
priority: 2
human_name: An unusable copy fails the restore at its end
parents:
  - [[req_data_durability]]
---

# An unusable copy fails the restore at its end

## INTENT
The cruellest lesson of a broken backup is the time already spent.

## THE RULE / LOGIC
A restore from an unusable copy fails at its end, its whole time spent and the data still lost; the player picks another copy.

## TECHNICAL INTERFACE
Restore outcome.

## EXPECTATION
- A restore of an unusable copy ends failed after its full duration.
