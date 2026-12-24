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
- Every figure is registered with its access. Leaving it out for a granted figure, giving one to a hidden figure, giving the game's own access to a figure the game does not grant, or another access to one it does, makes the game refuse to be built.
- A player's read returns a value and how it arrives, one of five answers: not monitored (nothing covers it), no reading yet (covered, never read), stopped (read before, not now; no cause), nothing to measure (read, but no request in the minute), arriving (the value).
- A figure's access is asked about one figure, named as its source is, at one tick. It gives an answer, never a value, and never says nothing to measure. When it says arriving, the gate reads the source: a value is arriving, no value is nothing to measure. With any other answer the source is not read.
- A figure nothing grants, or of a segment not yet active, is not monitored, without its access being asked.
- A free or sensor figure keeps no memory of having been read, so the clock decides: its access says arriving only if the player can reach it and its reading exists; otherwise no reading yet before the game's first minute has ended and stopped after, even on a box down since the start. It never gives nothing to measure.
- No tool can be bought yet, so each granted figure has one access, the game's own or its sensor's. Where several tools cover one box the best answer wins, best first: arriving, nothing to measure, stopped, no reading yet, not monitored. Nothing to measure comes from the figure, the other answers from the tool.
- The game's own figures (customers, money, tickets, social mentions) always arrive: their access cannot be closed. The documents' account of customers won and lost is not a figure and does not pass the gate. A reader inside the engine that needs a figure fails loudly when it does not arrive, never taking 0.
- Sources are not told who reads them. The omniscient read is a method of Monitoring, beside the player's read, for the author, the validator and scenario events; it reads the source alone and ignores whether a reading arrives.
- A stepped run's stop condition (Session.Holds) takes the player's read for a figure in the player's view, and the omniscient read for any other.
- The gate is to ask the bought tools who is watching, never the count that says which sums to keep, which a scenario's condition also raises; neither exists yet.
- A rule's figure is checked, when a save is loaded, for being one something grants, on an active segment, not for being monitored then. A rule whose figure is not monitored is not judged: it keeps its state.

## TECHNICAL INTERFACE
internal/sim/monitoring: access.go beside Source. Access is an interface of one method, Answer(r Ref, at int64) Answer, asked at each player's read. Monitoring.Read(i, at) is the gate, returning the value and its Answer; Monitoring.OmniscientRead(i, at) is the omniscient read. The game's own access is the type Own, which holds no state and is the only one a figure the game grants can be registered with. The sensors' access is sensorAccess (internal/sim/monitoring_sources.go). sim gives the player's read as Reading, Value and InPlayerView (internal/sim/player_reads.go).

## EXPECTATION
- With the gate closed on every figure but the game's own, no client of the player view receives a value of one.
- A figure registered without its access refuses to build.
- A free figure of a box down since the start reads no reading yet before the first minute ends, and stopped after.
