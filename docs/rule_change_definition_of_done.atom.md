---
id: rule_change_definition_of_done
status: DRAFT
layer: BUSINESS
priority: 2
tags: [v0.1, quality]
parents:
  - [[req_quality]]
dependents: []
version: 0.1
human_name: What done means for a change
type: RULE
---

# What done means for a change

## INTENT
Every change leaves the project in a state that can be trusted.

## THE RULE / LOGIC
A change is done when its tests pass; make check-env and the lint are clean; generated files are current; a model change regenerates the golden files in the same commit, says so, and is followed by a whole-game check; a change of the Go toolchain leaves the golden files unchanged or is treated as a model change; and the specification is updated in the same change when a behaviour changes.

## TECHNICAL INTERFACE
CI and review.

## EXPECTATION
No change merges with stale generated files, a failing test, or a build for another target or level.
