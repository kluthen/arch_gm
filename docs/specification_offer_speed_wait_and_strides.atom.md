---
id: specification_offer_speed_wait_and_strides
status: REVIEW
priority: 2
tags: [v0.3, offers, live-play, author-path]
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
- The simulation's StepOn(n, StopOn{Alert, Offer}) reports a stop reason offer (sim.StopOffer) when an offer opened in the last tick processed, no alert fired in it, the game is still running, and the caller asked to stop on offers: the batch of ticks stops after that tick. An alert firing on the same tick gives StopAlert instead, when the caller stops on alerts, which subsumes the offer's drop. Step(n, stopOnAlert) never stops on offers. The live driver always asks to stop on offers (the drop is the offer's own rule); an author's run and the validator's runs do not.
- The live driver, on StopOffer, sets the speed to x1 and, when the speed was above x1, sends the speed message with reason offer; it holds nothing: the next speed request is accepted as after any speed message. On StopAlert, as before (reason alert, held while the alert is firing and unacknowledged). The live log records the reason offer like the others.
- The wait (internal/live/wait.go) gains the reason offer, checked after alert and before the others: it returns offer when an offer in the list has its opening tick at or after since (at once if one already has; Session.OfferOpenedSince). When an alert fired at the same tick, alert is returned, and the notices since since carry the offer_received.
- An author's run (archgm author run) is not a live game: it never changes speed, and an offer opening does not end its stride unless a condition asks for it (notice>=info).
- Author run strides and an offer's payment: a money stop condition is judged after every tick that ran the cash checks, and an offer's payment runs them at the tick its accept_offer is applied, inside a minute. The simulation exposes Game.NextCashCheck(): the next cash batch's tick (NextCashBatch), or the game's tick when a queued answer accepts an offer that has a cash effect, whichever is earlier; the session passes it on, and the run's stride ends right after that tick when it holds a money condition. An answer is submitted before a run and stamped with the tick the game is at, so the stride ending after it is the run's first tick.
- Alerts keep their evaluation points (minute ends, cash batches, a rule's creation): an alert rule on cash sees an offer's payment at the minute's end.

## TECHNICAL INTERFACE
internal/sim/tick.go: StopOn, StepOn and StopOffer; internal/sim/market/offers.go: the offer-opened flag of the tick; internal/live/game.go: the driver's StepOn with Offer and its drop; internal/live/observer.go and livelog.go: the speed reason offer (ReasonOffer); internal/live/wait.go: the wait reason offer (WaitOffer); internal/sim/player_reads.go: Game.NextCashCheck(); internal/session/conditions.go: Session.NextCashCheck(); internal/session/observe.go: Session.OfferOpenedSince(since); internal/cli/author_run.go: the money stride on NextCashCheck.

## EXPECTATION
- At x10,000, an offer opening stops the batch at its tick and the speed message gives reason offer; a speed request right after it is accepted.
- An alert firing on an offer's opening tick gives one stop, reason alert, held until acknowledged; a wait over it returns alert with the offer_received among its notices.
- An author who accepts an offer whose cash effect takes the balance below 100.00, then runs --until cash<100.00, stops after the accepting tick, not at the minute's end.
