---
id: specification_sim_durability_receivers
status: DRAFT
dependents: []
layer: ARCHITECTURE
tags: [v0.5.2]
type: SPECIFICATION
priority: 2
version: 0.5
human_name: Durability: six types' receivers and a transfer's outcome
parents:
  - [[rule_transfers_progress_tick_by_tick]]
---

# Durability: six types' receivers and a transfer's outcome

## INTENT
Durability's policies, copies, estimates, transfers, media and shipping each carry their own logic, so a change to one type's rule is made in that type and reaches no coordinator.

## THE RULE / LOGIC
- Each of the six types has its own receivers and is handed its records and concrete pointers to the lower things it reads (the clock and tick, disks, the fleet, the hardware, the books, the scenario, the flow plan's traffic and its groups, boxlife, the notice outbox); none holds or receives the game.
- The holders of bytes on a box (copies, transfers in flight, shipping's logs) are the copies, transfers and shipping types themselves, answering the disks package's Holder.
- A transfer's end or failure is returned by transfers as an outcome, not acted on by it. The durability front hands the outcome on to policies, copies or media, in the order the code has today, so transfers calls none of them and the call cycle among copies, media, policies, restores and transfers is cut.
- A transfer's reads of its source's rate and way are read-only asks transfers makes of the source, through an interface transfers declares or a value its caller passes.
- The saved state's checks of a transfer's source run where the decoder holds both records, not inside transfers.
- The nine exported reads (run reports, policies, policy action and backup checks, copies, estimate, runs, disks, window) stay on the game as one-line delegations in the coordinator's durability_reads.go.

## TECHNICAL INTERFACE
internal/sim policies.go, copies.go, estimate.go, transfers.go, transfer_trees.go, transfer_codec.go, couriers.go, continuous.go, media.go, holders.go; durability.go (the front handing outcomes on); durability_reads.go (the one-line reads); decode.go (the source checks).

## EXPECTATION
- No method of the six types names the game, and no field of theirs holds it.
- A game plays the same ticks and the same saved bytes as before, the goldens unchanged or moved by the golden procedure.
- A transfer's end and a transfer's failure each reach policies, copies or media once, in one order.
