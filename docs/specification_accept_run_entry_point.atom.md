---
id: specification_accept_run_entry_point
status: DRAFT
human_name: The accept run's entry point
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.3
tags: [v0.3
parents:
  - [[rule_validator_accept_run]]
priority: 2
dependents: []
---

# The accept run's entry point

## INTENT
The validator builds an accept run the way it builds an ablation run, by an option of the game's construction, without submitting actions it could not submit before the offer exists.

## THE RULE / LOGIC
- sim.Options gains Accept []int, beside Without: the indexes, in the scenario's events, of the opportunity events whose offers the game accepts as they open (every occurrence of a background one).
- Such an offer is accepted in the event class of its opening tick, right after it opens and its offer_received is emitted: status accepted, answered at the opening tick, its acceptance rank taken then, its effects applied then in order, offer_accepted emitted. No action enters the action log: the acceptance is the run's construction, as a left-out event is.
- The state records the accepted offer as any accepted offer, so the run's encoding, hash and checkpoints are those of a game whose player accepted at the opening tick; the option itself is not encoded. A game built with Accept is a validator run, never saved.
- The accept run of an event is the idle run (every event, no player action) built with Accept [i]; it runs to the end or to a loss, and an engine error there is the event's finding. Its outcome and customers are read as the idle run's are (Result, the segments' figures). Every accept run, ablation, idle and healthy run is built from its own Options and shares nothing with another, so they may run in parallel.

## TECHNICAL INTERFACE
internal/sim/state.go: Options.Accept; internal/sim/offers.go: the acceptance at opening; internal/validate/validate.go and ablation.go: the accept runs built with it.

## EXPECTATION
- An accept run of an offer adding an account shows that account in its result, where the idle run does not.
- An accept run of a background offer accepts each occurrence at its opening tick.
- The same accept run, repeated, ends on the same state hash.
