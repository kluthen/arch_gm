---
id: specification_conditional_event_state
status: REVIEW
type: SPECIFICATION
tags: [v0.3, events, state-encoding]
parents:
  - [[rule_conditional_timing]]
  - [[rule_state_encoded_only_when_present]]
human_name: A conditional event's evaluation
layer: ARCHITECTURE
version: 0.3
priority: 2
dependents: []
---

# A conditional event's evaluation

## INTENT
A conditional event is judged once a minute on the omniscient figures, fires once, through the queue, and its progress is part of the state, so it replays identically and adds state only to scenarios that have one.

## THE RULE / LOGIC
- The check: when the game is built, each conditional's observable and value are checked in the omniscient scope, as an alert condition is: an observable the game does not have is unknown_observable, a value that does not fit the observable's unit is invalid_condition, each a stage-3 finding at the event's timing.when.observable or timing.when.value.
- Evaluation: at each minute's end, in the minute layer, after every segment's pipeline and the boxes' sensor readings, before the minute's integrals are emptied. Each conditional event not yet triggered and not left out of the run is evaluated in file order on the omniscient observable it names, as the minute leaves it.
- The comparison: money observables (cash, mrr, unbilled, <segment>.mrr) compare exactly in micro-units with value read as money; count and percent observables compare their integer with value; number observables compare their float64 with value. An observable reading no data makes the condition false.
- Holding: the event counts the consecutive minute ends at which its condition has been true; a false evaluation resets the count to 0. At the first minute end, tick t, at which the count in minutes reaches for, the event is triggered: its due tick is t + 1 + delay in seconds, and it is never evaluated again.
- Firing: once triggered, the event is a queue entry in the event class, due at its due tick while not fired, ordered by its index in the file, and fires its kind once. Section 7 records its outcome, as for any event.
- It draws nothing. Being triggered emits no notice; only the firing's own effects are seen.
- A conditional that has not fired has no tick to report: the validation report's events leave it out, and its warning names it.
- State: the optional section conditional_events (specification_state_optional_sections), present when the scenario has an event with a when timing. It holds, for each such event in file order, with no length prefix, two int64: the consecutive true minute ends so far, and the due tick, -1 until triggered. The decoder refuses a negative count, a due tick below -1, and a count other than 0 alongside a due tick.

## TECHNICAL INTERFACE
internal/sim/conditions.go (the comparison on omniscient observables), the minute layer in internal/sim/tick.go (the evaluation), internal/sim/queue.go (the conditional's queue entry), internal/sim/encode.go and decode.go (the conditional_events section).

## EXPECTATION
- A conditional on bakeries.customers fires once, at the expected minute plus its delay.
- A condition that holds for less than for and then breaks does not fire, and its count restarts from 0.
- A game without a conditional event encodes byte for byte as before; one with a conditional restores from its encoding, mid-hold and after its trigger, to the same bytes.
