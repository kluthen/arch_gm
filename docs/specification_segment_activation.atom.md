---
id: specification_segment_activation
status: REVIEW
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
- Activation sets the segment's active flag when its activate_segment effect applies, inside the accepting answer's application in the player-action phase of the tick (specification_offer_effects_registry), with notice segment_activated. The activation tick is not stored: it is the answering tick of the accepted offer whose effect activated the segment (specification_offer_state).
- A self_serve segment's customers become its initial_customers then; delegated (spec silent): they bill as customers present at the start do, their billing days spread from the activation's date by the same rule, their current period counted as paid. They count at once in the segment's won and won_offer (the result's customers at the start of a segment inactive at the start is 0, so its customers at the end stay its customers at the start plus won minus lost); no customers_won notice is emitted for them, segment_activated announcing them.
- A contract segment's file accounts become active; stage 3 refuses started on an account of a segment declared active: false (started_on_inactive_segment) and requires it on an account of a segment active at the start (missing_field); their terms start at the next 00:00 UTC strictly after activation, as an account an offer adds. Until its term starts such an account is listed active with that term start but counts in no figure (customers, users, MRR, traffic, R_term) and issues no invoice; from its term start it counts, issues its first invoice, and counts once in won and won_offer.
- The segment's trees are switched on through the flow plan's SetOn, by the activation itself, and the coordinator decides nothing on the market's state; the flow's input is laid out again by the tick's one layout step, at the end of the run phase, so the segment's journeys are among the boxes' call classes from the next flow phase; its figures (customers, MRR, users) are recomputed; its satisfaction starts from its model's initial state then. Its minute integrals cover the ticks from the activation on, and its pipeline (specification_segment_minute_pipeline) runs from the first minute end after the activation, on those integrals.
- The player view, which reads the active flag, holds its business observables from then on; alert conditions may name them from then on.
- The player's history is prepared at session start for every observable the player view holds or may hold, an inactive segment's business observables included, in the observables table's order; while a segment is not active, its series' samples are no data. A history read on an observable outside the player view now is refused (unknown_observable), as before.
- The active flags keep their optional section; decoding a flag that changed lays the flow out again.
- Decoding checks, in the consistency pass after every optional section (specification_offer_state), that a segment is active exactly when it was active at the start or an accepted offer activated it at or before the tick before the game's, and, for its accounts and for the accounts offers added (the accounts section's issued-invoice check extended to them):the origin is the file's (-1, index) or an accepted offer's (event index, effect index) whose add_account names that segment, file accounts first then added ones in acceptance order; the term's start of a first term is the next 00:00 UTC after the activation or the acceptance; and the issued invoices equal the schedule's at the tick before the game's, 0 before the term's start. It derives each segment's won_offer from these and refuses a won that does not hold it. The accounts section's own check, which runs before the offers are read, takes an account's issue limit from these derived instants in that pass rather than from the active flag alone.

## TECHNICAL INTERFACE
internal/sim/ports.go (effectGame.ActivateSegment, the activate_segment effect's work, and the notice), internal/sim/market/market_front.go (ActivateSegment), internal/sim/market/segments.go and accounts_step.go (the active flag, the customers or the accounts' first terms, the trees switched on through SetOn); internal/sim/flow_layout.go: layoutStep (the tick's one layout) and layoutFlow; internal/sim/market_sections.go: the activeSection; internal/sim/market/market_front.go: CheckBroughtSegments in the consistency pass; internal/sim/market/accounts.go and accounts_codec.go: nextMidnight, startFirstTerm, the issue limit and checkBrought for an activated or added account; internal/scenario/effects.go: the stage-3 checks on activation and started; internal/session/history.go: the history list fixed at session start over the observables the player view may hold; internal/view/observables.go.

## EXPECTATION
- A segment activated by an offer loads the boxes from the activation tick, and its MRR and customers appear in the player view then.
- Its mrr history reads no data before the activation and the segment's figures after it, in a session started before the activation.
- A contract segment activated mid-day has 0 customers until the next 00:00 UTC, then its accounts, each issuing its first invoice then.
- A saved game with an activated contract segment and an added account restores and re-encodes to the same bytes; an encoding whose issued count disagrees with the schedule is refused.
- A game whose segments are all active at the start keeps its history list and its encoding as before.
