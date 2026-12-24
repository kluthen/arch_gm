---
id: specification_sim_figure_access
status: DRAFT
version: 0.6
priority: 2
tags: [v0.6, monitoring]
dependents: []
human_name: How a figure reaches the player: access and the five answers
parents:
  - [[rule_figure_states]]
  - [[rule_observables_granted_by_sensors]]
  - [[rule_unwatched_figure_is_not_kept]]
type: SPECIFICATION
layer: ARCHITECTURE
---

# How a figure reaches the player: access and the five answers

## INTENT
One place, the monitoring package, says how every figure reaches the player, so a figure cannot be hidden on one route and shown on another.

## THE RULE / LOGIC
- Monitoring alone says how a figure reaches the player, and everything the player gets passes it: screens, alert rules, history and stream.
- Every figure is registered with its access. Leaving it out for a granted figure, or giving one to a hidden figure, makes the game refuse to start.
- A player's read returns a value and how it arrives, one of five answers: not monitored (nothing covers it), no reading yet (covered, never read), stopped (read before, not now; no cause), nothing to measure (read, but no request in the minute), arriving (the value).
- Where several tools cover one box the best answer wins, best first: arriving, nothing to measure, stopped, no reading yet, not monitored. Nothing to measure comes from the figure, the other answers from the tool.
- The game's own figures (customers, money, tickets, social mentions) always arrive: their access cannot be closed. The documents' account of customers won and lost is not a figure and does not pass the gate. A reader inside the engine that needs a figure fails loudly when it does not arrive, never taking 0.
- Sources are not told who reads them. The omniscient read is a method of its own, for the author, the validator and scenario events; it ignores whether a reading arrives.
- The gate asks the bought tools who is watching, never the count that says which sums to keep, which a scenario's condition also raises.
- A rule's figure is checked for existence when a save is loaded, not for being monitored.

## TECHNICAL INTERFACE
internal/sim/monitoring: access.go beside Source. Access is an interface of one method, asked once a minute, with many implementations. Its signature, and where the omniscient read method is declared, are not settled; nor is which of the five answers a free or sensor figure with no data gives.

## EXPECTATION
- With the gate closed on every figure but the game's own, no client of the player view receives a value of one.
- A figure registered without its access refuses to build.
