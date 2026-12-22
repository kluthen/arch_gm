---
id: specification_sim_site_view
status: DRAFT
type: SPECIFICATION
layer: ARCHITECTURE
priority: 2
human_name: site.View: the one read surface of the site
parents:
  - [[req_sites_and_hardware]]
dependents: []
version: 0.5
tags: [v0.5.2]
---

# site.View: the one read surface of the site

## INTENT
What lies above or beside the site reads it through one view and commands it through the inner types that own the state, so the site has no read surface of its own that holds state and no command that reaches across the types.

## THE RULE / LOGIC
- The site has one read type, View, which holds no state of its own. It embeds one read-only value view per inner type with reads (ShopView, PartsView, InventoryView, ArraysView, PowerView, ReachView, WorkView, OrdersView, TicketsView, PlayerView, KnownView), each holding its type unexported and offering that type's reads only, under an unexported alias, so a read is reached on View itself; the hardware sensors' observable is one of them, Observable(at), returned by value. No result is a pointer. The game embeds View among the packages' views (specification_sim_package_views). The old read surfaces (Reads and Views) are gone: their methods are methods of the inner type that owns what they read, the reads only tests call among them, none dropped.
- The functions over the hardware that were free (an array's rates and capacity, the shop's change of model and unlock of models) are methods of the inner type that owns their state: an array's capacity belongs to the arrays, its rates to the work, the shop's commands to the shop.
- The test forces are split the same way: each inner type's force methods assign its own fields, all kept in force.go, with ForcesOf the tests' one entry, and the guard that no game code calls a Force still holds.
- Callers outside the site (the coordinator, boxlife, disks, durability, the tests) call the view or the inner type that owns the state, and the call replaces the old one without changing what it answers. View is the one view type: later cuts extend it and never add a second.
- Nothing exported in the site reaches across the inner types' state: View and the forces expose only the inner types' own methods.

## TECHNICAL INTERFACE
internal/sim/site/view.go (View, the value views and Hardware.View), the inner types' files (their reads, commands and force methods), force.go (Forces, ForcesOf); the callers in internal/sim (views.go, player_reads.go, result_reads.go, monitoring_sources.go, site_joins*.go, observables.go, state.go, tick.go, queue.go and the tests) and in internal/sim/durability, boxlife and disks.

## EXPECTATION
- Reads and Views no longer exist; one View does, holding no state.
- Every caller and test reads and commands as before and expects what it expected; the goldens pass unchanged.
- TestNoGameCodeCallsAForce passes.
