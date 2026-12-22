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
- The front (Front) is a type of its own. It holds its types' records side by side and each type bound to them and to the lower things it reads (Build, Lower), and holds the test of whether durability has any work this tick (hasWork).
- Each tick the front's Phase ends the region's outage whose time has passed, settles the losses due, and then, when durability has work, runs the transfers moved whole ended, the couriers, the restores' phase, the recovery's phase, the policies' runs due, the restore tests and each transfer's way; its Move moves the transfers, then hands each standing transfer's KB shipped (front.move reads shippedKB) to the shipping, in the visiting order, a broken backup on what its policy protects breaking its segments. A loss aborting a restore and a restore settling losses are one knot kept in this order, a loss settling once.
- The losses type owns the losses' logic; the recovery type owns a box's recovery.
- The front answers what its types ask of what they hold not themselves (frontAsks); what it asks of the coordinator, whether a site box's console answers and an action failed, goes through siteAsks (SiteAsks), answered in sim by durabilitySite, which holds no durability rule.
- The view is a type with no state of its own, reading the durability types.
- Ransomware and the region's outage are the front's routines (Ransomware, RegionOutage), taken from the registry's port; the outage changes box state through boxlife. The effects' adapters in sim only call them.
- The game declares none of durability's exported reads: they are the durability view's, which the game embeds among the packages' views (specification_sim_package_views).

## TECHNICAL INTERFACE
internal/sim/durability: front.go (the front, Lower, SiteAsks, Build, Move, Phase, Ransomware, RegionOutage, frontAsks), coordinator.go (what the coordinator calls), losses.go, recovery.go, durability_view.go (the view); internal/sim site_joins.go (durabilitySite), ports.go (the adapters), views.go (the view embedded).

## EXPECTATION
- A tick with no durability work runs no phase beyond the region's outage ending and the losses due settling.
- The phases run in the order they ran before the front; the goldens are unchanged or moved by the golden procedure.
- No durability logic and no exported durability read is a method the game declares.
