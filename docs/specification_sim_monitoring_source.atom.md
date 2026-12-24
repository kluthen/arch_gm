---
id: specification_sim_monitoring_source
status: DRAFT
parents:
  - [[req_alert_rules]]
  - [[req_signals_without_monitoring]]
dependents: []
type: SPECIFICATION
priority: 2
tags: [v0.5.2]
layer: ARCHITECTURE
version: 0.5
human_name: monitoring package: Source
---

# monitoring package: Source

## INTENT
The alert engine and the observables' list live in one package that imports no subsystem, and every subsystem that provides figures answers for them through one interface, so a new figure is a new source and the engine changes nowhere else.

## THE RULE / LOGIC
- A monitoring package under internal/sim holds the alert engine's state and logic: the rules, the evaluation of their conditions, the observables' list and their lookup. It declares Source, an interface of one method, Read(r Ref, at int64) Value, by which it reads a figure when a rule or a screen asks, and imports none of the subsystems. Ref is three integers, Kind, Idx and At, that only the source's own numbering gives a meaning. A source is not told who reads: whether the player gets the figure is the figure's access, registered beside the source (specification_sim_figure_access). Source names no model or subsystem type: the source is an adapter in sim over that subsystem's reads, deciding nothing.
- Each subsystem that provides figures has such an adapter in sim (monitoring_sources.go): the boxes, the site hardware, the market, the books, the disks, the workloads and the flow's outputs. The interface the game offered monitoring for what it had not extracted (obsPorts) is gone. The disks give a percent and a flag; sim builds the Value from them.
- Value, ObservableInfo, Answer and the alert types stay reachable in sim. Game's reads of monitoring are one line each; the alert step stays the coordinator's call, in its place in the tick; QueueAlert and the conditional events stay on the coordinator.
- A read added to a subsystem's parts goes on its Inventory, never on Parts.
- The rules and their alerts' states are written by the coordinator's encode, as before.

## TECHNICAL INTERFACE
internal/sim/monitoring/ (monitoring.go with Source and Ref, access.go, observables.go, rules.go, alerts.go, conditions.go, codec.go, view.go, force.go and their tests). internal/sim keeps the sources' adapters (monitoring_sources.go), the names it keeps for monitoring's types (monitoring_aliases.go), the coordinator's call of the alert step and the alert changes the session takes (monitoring.go); monitoring's reads are its View's (monitoring/view.go).

## EXPECTATION
- The alerts section and the observables keep their bytes and order; the golden replays pass unchanged.
- monitoring imports none of the subsystems; obsPorts no longer exists.
- No Game method in monitoring's files decides; the ownership check passes with monitoring marked split and done.
