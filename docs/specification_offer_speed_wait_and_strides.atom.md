---
id: specification_offer_speed_wait_and_strides
status: DRAFT
priority: 2
tags: [v0.3
dependents: []
human_name: An offer's drop to x1
layer: ARCHITECTURE
version: 0.3
parents:
  - [[rule_offer_drops_speed_to_x1]]
  - [[rule_offer_wakes_the_wait]]
  - [[rule_run_stop_conditions]]
type: SPECIFICATION
---

# An offer's drop to x1

## INTENT
An offer's opening reaches the live driver, the blocking wait and an author's run through what the simulation already reports per tick, with no state of its own.

## THE RULE / LOGIC
- The simulation's step reports a stop reason offer (sim.StopOffer) when an offer opened at the last tick processed, no alert fired at it, and the caller asked to stop on offers: the batch of ticks stops after that tick. In the alert step, an alert firing on the same tick gives StopAlert instead, which subsumes the offer's drop. The live driver always asks to stop on offers (the drop is the offer's own rule); an author's run and the validator's runs do not.
- The live driver, on StopOffer, sets the speed to x1 and sends the speed message with reason offer; it holds nothing: the next speed request is accepted as after any speed message. On StopAlert, as before (reason alert, held while the alert is firing and unacknowledged).
- The wait (internal/live/wait.go) gains the reason offer, checked after alert and before the others: it returns offer when an offer in the list has its opening tick at or after since (at once if one already has). When an alert fired at the same tick, alert is checked first, and the notices since since carry the offer_received.
- An author's run (archgm author run) is not a live game: it never changes speed, and an offer opening does not end its stride unless a condition asks for it (notice>=info).
- Author run strides and an offer's payment (spec D245, delegated where the spec is silent): a money stop condition is judged after every tick that ran the cash checks, and an offer's payment runs them at the tick its accept_offer is applied, inside a minute. The simulation exposes Game.NextCashCheck(): the earlier of the next cash batch's tick (NextCashBatch) and the tick of the earliest pending answer accepting an offer that has a cash effect; the session passes it on, and the run's stride ends right after that tick when it holds a money condition. An answer is submitted before a run and stamped with the tick the game is at, so the stride ending after it is the run's first tick.
- Alerts keep their evaluation points (minute ends, cash batches, a rule's creation): an alert rule on cash sees an offer's payment at the minute's end. Changing that would change rule_alert_evaluation_points, a confirmed rule.

## TECHNICAL INTERFACE
internal/sim/tick.go: StopOffer; internal/sim/alerts.go: the alert step's choice between alert and offer; internal/live/observer.go and livelog.go: the speed message's reason offer; internal/live/wait.go: the wait reason offer; internal/sim/offers.go: Game.NextCashCheck(); internal/session/conditions.go: Session.NextCashCheck(); internal/cli/author_run.go: the money stride on NextCashCheck.

## EXPECTATION
- At x10,000, an offer opening stops the batch at its tick and the speed message gives reason offer; a speed request right after it is accepted.
- An alert firing on an offer's opening tick gives one stop, reason alert, held until acknowledged; a wait over it returns alert with the offer_received among its notices.
- An author who accepts an offer whose cash effect takes the balance below 100.00, then runs --until cash<100.00, stops after the accepting tick, not at the minute's end.
