---
id: rule_untested_copy_is_slower
status: STABLE
dependents: []
layer: BUSINESS
version: 0.5
human_name: An untested copy takes half as long again
tags: [v0.5,durability,restore]
parents:
  - [[req_data_durability]]
type: RULE
priority: 2
---

# An untested copy takes half as long again

## INTENT
An untested backup is a hope; the game charges for the surprises.

## THE RULE / LOGIC
A restore from a copy that was never proved by a test takes 50% longer: the start is 45 minutes and every asked rate is divided by 1.5. A copy proved by a test restores at the nominal pace.

## TECHNICAL INTERFACE
Restore estimate and duration.

## EXPECTATION
- The same restore from a proved copy is shorter than from an untested one.
