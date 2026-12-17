---
id: specification_sim_durability_front
status: DRAFT
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.5
tags: [v0.5.2]
parents:
  - [[rule_events_during_a_restore]]
  - [[rule_loss_settles_once]]
dependents: []
priority: 2
human_name: Durability front: phase order
---

# Durability front: phase order

## INTENT
Durability's step in a tick is one front that runs its phases in a fixed order, so a loss that aborts a restore and a restore that settles losses resolve the same way each tick.

## THE RULE / LOGIC
- The front is a type of its own. It runs the restores' phase, then the losses' phase, each tick, and holds the test of whether durability has any work this tick.
- The losses type owns the losses' logic. A loss aborting a restore and a restore settling losses are one knot kept in this order, a loss settling once.
- The view is a type with no state of its own, reading the durability types.
- Ransomware and the region's outage are durability's routines, taken from the registry's port; the outage changes box state through boxlife. The effects' adapters only call them.
- The only durability methods left on the game are one-line exported reads, each one call to the view or to a type's read.

## TECHNICAL INTERFACE
internal/sim durability.go (the front), losses.go, recovery.go, durability_view.go, effects.go (the adapters), durability_reads.go.

## EXPECTATION
- A tick with no durability work runs no phase.
- A tick's restores come before its losses, as before; the goldens are unchanged or moved by the golden procedure.
- No durability logic is a method of the game apart from the one-line reads.
