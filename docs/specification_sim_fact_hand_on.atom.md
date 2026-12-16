---
id: specification_sim_fact_hand_on
status: DRAFT
type: SPECIFICATION
priority: 2
human_name: The hand-on rule for facts
tags: [v0.5.2]
layer: ARCHITECTURE
version: 0.5
parents:
  - [[specification_sim_fact_routing]]
dependents: []
---

# The hand-on rule for facts

## INTENT
A reason is stated before its consequence, as it always was: when two facts follow from one change, what the first one provokes is handled before the second is taken.

## THE RULE / LOGIC
- The coordinator hands on everything a receiver returns, in the order returned, before it takes the next fact.
- When an array is lost while its box is restoring, the facts are the box's equipment changed and then the array's data lost; boxlife returns that the restoring box changed, durability fails the restore, and only then is data lost handled: the restore failed, then data lost, and never the reverse.
- The rule is held by the coordinator's loop, not by a receiver.

## TECHNICAL INTERFACE
internal/sim/facts.go (the loop that takes the facts and what is returned), pinned by TestOrderOfAHardwareChange (internal/sim/order_hardware_test.go), whose restore case has an array lost during a restore.

## EXPECTATION
- An array lost during a restore gives the notice restore failed before data lost.
- Taking the next fact before handing on a returned one fails that test.
