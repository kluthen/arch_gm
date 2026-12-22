---
id: specification_sim_package_views
status: DRAFT
layer: ARCHITECTURE
version: 0.5
tags: [v0.5.2]
human_name: Each subsystem package: one read-only view
parents:
  - [[req_quality]]
dependents: []
type: SPECIFICATION
priority: 2
---

# Each subsystem package: one read-only view

## INTENT
Whatever reads a subsystem's state reads it through that package's one view, which changes nothing, so a read can never change the game and the coordinator's own methods are the phases, the queue and the save's list, not the subsystems' answers.

## THE RULE / LOGIC
- Each subsystem package the game reads through has one view type, View: a value with no exported field, no method that changes state, and no result that is a pointer to, or a slice or map of, the package's own state. traffic and workloads have none: no read of the game is answered by either alone.
- The views are grouped in one struct, packageViews, which the game embeds (with the join types, specification_sim_join_reads, in one struct), so a caller outside sim reads as before. packageViews also carries the reads of the coordinator's own schedule, objectives and availability (scheduleReads, objectiveReads, availabilityReads), each over one of the game's fields and held to the views' rule. A view is embedded under an unexported alias, is bound once at build, and no two views promote the same name.
- The exported one-line reads of a package's state are that package's view's; the game declares none a view answers and keeps no forward to a view. What joins several packages or needs the coordinator's own state is on the join types, whose reads the game promotes too; the game declares the phases, the queue, the save's list and the entry points, and what builds a game is New's own functions.
- A package whose reads would pass 40 methods on its view gives one read-only value view per inner type with reads, each holding its type unexported and offering that type's reads only; the view embeds them. The site's view and the market's do so. A package that already has a view never gets a second view type: later cuts extend it.
- A caller that commands names the inner type that owns the state, or the front's command, never the view. The market's front-only API and the site's inner types stay as their atoms say.
- The ownership check holds to the view rule every named type called View or ending in View, and every type a "view" record of the ownership table names (the two join types and the coordinator's three reads types): such a method writes no field, assigns through no pointer, returns no pointer, slice or map of the package's state, and the same holds down every method or function of its own package it calls. The check's stated limits: a call through an interface or a function value, and a call into another package, are taken to write nothing and hand out nothing; a value stored into an element or a field of a local is not followed.
- The direction table lists for sim/market and sim/monitoring only the packages each imports.

## TECHNICAL INTERFACE
internal/sim/views.go (packageViews, its aliases and its binding); view.go in internal/sim/boxes, books, boxlife, disks, monitoring and site (site's inner types' value views in view_types.go when view.go would pass the file limit); durability's view in durability/durability_view.go; market's in market/market_views.go; the coordinator's reads types in schedule.go, objectives.go and availability.go; tools/quality/ownership/views.go (the view rule) and owners.txt (the view record); internal/deps_test.go (the direction table).

## EXPECTATION
- The game declares none of the exported reads a package's view answers; its declared methods are fewer by them.
- No view method writes state or returns a pointer or a slice of the package's state, itself or through a method it calls in its package; the ownership check fails on a planted fault of each kind, one planted through a called method.
- A test lists the names the views promote and fails on one promoted twice.
- No caller outside sim changes; the golden replays pass unchanged.
