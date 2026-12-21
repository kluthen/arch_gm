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
- Each subsystem package that holds state has one view type, View: a value with no exported field, no method that changes state, and no result that is a pointer to, or a slice or map of, the package's own state. It is embedded in Game, so a caller outside sim reads as before.
- The exported one-line reads that Game declared for a package's state move to that package's view; Game declares none a view now answers. Game keeps only what joins several packages (the offers, which join the market's offer info and the effects registry's texts) and the coordinator's own reads.
- A package whose reads would pass 40 methods on its view gives one read-only value view per inner type with reads, each holding its type unexported and offering that type's reads only; the site's view and the market's do so. A package that already has a view never gets a second view type: later cuts extend it.
- A caller that commands names the inner type that owns the state, or the front's command, never the view. The market's front-only API and the site's inner types stay as their atoms say.
- The ownership check holds a view type to the rule: a view method writes no field, assigns through no pointer, returns no pointer, slice or map of the package's state, and the same holds down every method or function of its own package it calls; a call through an interface or a function value is the check's stated limit.
- The direction table lists for sim/market and sim/monitoring only the packages each imports.

## TECHNICAL INTERFACE
One view.go in each subsystem package under internal/sim (site's view.go with view_types.go for the inner types' value views; market's market_views.go); internal/sim's durability_reads.go and market_reads.go removed, validator_reads.go, upcoming.go and result.go left with the coordinator's own reads; tools/quality/ownership/ownership.go (the view rule); internal/deps_test.go (the direction table).

## EXPECTATION
- Game declares none of the exported reads a package's view answers; its declared methods are fewer by them.
- No view method writes state or returns a pointer or a slice of the package's state, itself or through a method it calls in its package; the ownership check fails on a planted fault of each kind, one planted through a called method.
- No caller outside sim changes; the golden replays pass unchanged.
