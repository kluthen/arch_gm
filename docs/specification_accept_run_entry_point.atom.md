---
id: specification_accept_run_entry_point
status: REVIEW
human_name: The accept run's entry point
type: SPECIFICATION
layer: ARCHITECTURE
version: 0.3
tags: [v0.3, offers, validator]
parents:
  - [[rule_validator_accept_run]]
priority: 2
dependents: []
---

# The accept run's entry point

## INTENT
The validator builds an accept run the way it builds an ablation run, by an option of the game's construction, without submitting actions it could not submit before the offer exists.

## THE RULE / LOGIC
- sim.Options gains Accept []int, beside Without: the indexes, in the scenario's events, of the opportunity events whose offers the game accepts as they open (every occurrence of a background one). An index that is not an opportunity event is an error of the game's construction.
- Such an offer is accepted in the event class of its opening tick, right after it opens and its offer_received is emitted: status accepted, answered at the opening tick, its acceptance rank taken then, its effects applied then in order, offer_accepted emitted. No action enters the action log: the acceptance is the run's construction, as a left-out event is.
- The state records the accepted offer as any accepted offer, so the run's encoding, hash and checkpoints are those of a game whose player accepted at the opening tick; the option itself is not encoded. A game built with Accept is a validator run, never saved.
- The validator builds an accept run for each event declared expect: offered that fired in the idle run: the idle run (every event, no player action) built with Accept [i], recorded as the idle run is; it runs to the end or to a loss, and an engine error there is the event's finding, at the event's path. Its outcome, reason, end and customers are read as the idle run's are. Every accept run, ablation, idle and healthy run is built from its own Options and shares nothing with another, so stage 6 runs the ablations and the accept runs in parallel.

## TECHNICAL INTERFACE
internal/sim/state.go: Options.Accept; internal/sim/schedule.go: its check in the events' construction; internal/sim/market/offers.go and internal/sim/ports.go: the acceptance at opening; internal/validate/ablation.go: the accept runs built with it, beside the ablations (EventResult.Accept); internal/validate/validate.go: the stages that run them.

## EXPECTATION
- An accept run of an offer adding an account shows that account in its result, where the idle run does not.
- An accept run of a background offer accepts each occurrence at its opening tick.
- The same accept run, repeated, ends on the same state hash.
