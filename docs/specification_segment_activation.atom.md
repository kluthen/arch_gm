---
id: specification_segment_activation
status: DRAFT
human_name: Activating a segment mid-game
tags: [v0.3, segments, offers, history]
parents:
  - [[req_offer_effects]]
  - [[rule_business_observables_history]]
  - [[rule_inactive_segment]]
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.3
priority: 2
dependents: []
---

# Activating a segment mid-game

## INTENT
A segment that becomes active mid-game joins everything the active segments are part of at once, the flow, the figures, the view and the player's history, so it appears whole from the tick it is activated.

## THE RULE / LOGIC
- Activation sets the segment's active flag at the tick of its activate_segment effect, in the queue phase (chunk 12b), with notice segment_activated.
- A self_serve segment's customers become its initial_customers then; delegated (spec silent): they bill as customers present at the start do, their billing days spread from the activation's date by the same rule, their current period counted as paid.
- A contract segment's file accounts become active; delegated (spec silent): stage 3 refuses started on an account of a segment declared active: false, and their terms start at the next 00:00 UTC after activation, as an account an offer adds.
- The flow's input is laid out again at once (the game's layoutFlow), so the segment's journeys are among the boxes' call classes from that tick's flow; its figures (customers, MRR, users) are recomputed; its satisfaction starts from its model's initial state then.
- The player view, which reads the active flag, holds its business observables from then on; alert conditions may name them from then on.
- The player's history is prepared at session start for every observable the player view holds or may hold, an inactive segment's business observables included, in the observables table's order; while a segment is not active, its series' samples are no data. A history read on an observable outside the player view now is refused (unknown_observable), as before.
- The active flags keep their optional section; decoding a flag that changed lays the flow out again.

## TECHNICAL INTERFACE
internal/sim/segments.go: activation, layoutFlow, the activeSection; internal/session/history.go: the history list fixed at session start over the observables the player view may hold; internal/view/observables.go.

## EXPECTATION
- A segment activated by an offer loads the boxes from the activation tick, and its MRR and customers appear in the player view then.
- Its mrr history reads no data before the activation and the segment's figures after it, in a session started before the activation.
- A game whose segments are all active at the start keeps its history list and its encoding as before.
