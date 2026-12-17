---
id: specification_sim_restore_description
status: DRAFT
type: SPECIFICATION
layer: ARCHITECTURE
tags: [v0.5.2]
human_name: A restore's description handed to planning
parents:
  - [[rule_restore_phases_and_time]]
dependents: []
priority: 2
version: 0.5
---

# A restore's description handed to planning

## INTENT
A restore's plan is made from a description of the restore, so planning does not depend on the running restore's record and a restore changes its own state freely.

## THE RULE / LOGIC
- Restore choices and restores have their own types and receivers, handed what they read as the six durability types are, never the game.
- Planning (the time and the way a restore will take) receives a description of the restore: the values it plans from, copied out of the restore when asked. It never receives the restore's running record, and it changes nothing of it.
- The restore tests' holder is the restores type.

## TECHNICAL INTERFACE
internal/sim restore.go, split with the restore choices in restore_choices.go; the five exported reads of restores and choices, one line each in durability_reads.go; holders.go.

## EXPECTATION
- A plan made from the description equals the plan made from the running restore, tick for tick.
- No restore code outside the restores type reads a restore's record.
