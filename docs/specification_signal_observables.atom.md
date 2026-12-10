---
id: specification_signal_observables
status: REVIEW
human_name: The signals' observables and their conditions
tags: [v0.3, observables, signals, alerts]
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.3
priority: 2
parents:
  - [[rule_alert_conditions_on_signals]]
  - [[rule_business_observables_history]]
  - [[rule_signals_are_business_observables]]
---

# The signals' observables and their conditions

## INTENT
The signals are business figures in the player's view, watched and charted like MRR, named the same way in every game and kept out of the stream until it is ready for them.

## THE RULE / LOGIC
- Names, after every name already in the observables table (after reputation), in this order: <segment>.tickets for every segment in scenario order, then social once. Unit count. Business, granted by the game, with history at one-minute resolution as mrr. Every game has them; under signals none a segment's tickets read 0, and social counts the delayed_signals segments' mentions only.
- <segment>.tickets is the sum of the segment's 60-minute tickets window, social the sum of the company's mentions window (specification_signal_delay_lines), both as the last minute's end left them.
- An inactive segment's tickets are out of the player view, as its mrr (specification_added_observable_names).
- They are in the stream, hello and frames, as the other business figures are (specification_v03_stream_additions); alert conditions, the observables listing, run stop conditions, conditional triggers and the omniscient view read them.
- Alert conditions and run conditions take <segment>.tickets and social with <, <=, > or >= and an integer, as the customers form; and <segment>.mrr with an operator and an amount, compared as money exactly as mrr and cash. A condition may still name only an observable in the player view.

## TECHNICAL INTERFACE
internal/sim/observables.go: the names, after reputation, and their values. The condition forms need no code of their own: internal/sim/conditions.go and internal/session/conditions.go take a count observable's limit as an integer and a money observable's as an amount, so <segment>.tickets, social and <segment>.mrr are accepted by their units. Names as specification_observable_names defines them.

## EXPECTATION
- Every committed game's hello list and frames are unchanged.
- An alert rule on <segment>.tickets>0 fires at the first minute tickets arrived, and one on <segment>.mrr below an amount fires when the segment's MRR falls under it.
- A condition naming an inactive segment's tickets is refused as for any name outside the player view.
