---
id: rule_run_stop_conditions
status: STABLE
type: RULE
layer: BUSINESS
tags: [v0.1, api, author]
dependents:
  - [[api_author_commands]]
  - [[specification_author_stop_conditions]]
  - [[specification_offer_speed_wait_and_strides]]
version: 0.1
priority: 2
human_name: Stop conditions for author run
parents:
  - [[req_author_path]]
---

# Stop conditions for author run

## INTENT
An author can step a game straight to the moment of interest.

## THE RULE / LOGIC
run stops after the first tick at which any of its conditions holds, and always when the game ends. Conditions: a game instant (time=2027-01-20T12:00:00Z, at that tick); a duration from now (for=6h); the end of the current day or month (day-end, month-end, at 00:00 UTC); a notice of at least a severity (notice>=warning, as notices are emitted); an alert firing (alert, at alert evaluation); a condition on an observable, judged at each minute's end on the values then: a metric threshold (app.cpu>80), a metric gap (app.cpu=nodata), customers (customers<9), money (cash<100.00, mrr, unbilled>=500.00), and in the omniscient view any observable (journey.apdex<0.85, bakeries.satisfaction<0.7). A condition on money (cash, mrr, unbilled) is also judged right after each tick with a cash batch: in v0.1 the month's billing runs in the tick starting at 00:00 UTC on the 1st, a minute's first tick, so judged at minute ends only a run would stop 59 ticks after the bill. Every other condition on an observable is judged at minute ends only. In v0.1 a customer count changes only at a minute's end, so these judging points see every change of a customer count and every cash batch.

A condition on an observable is level-triggered: it holds or not on the values at each point it is judged, whatever it was before, so one already true when run starts stops it at the first point it is judged at which it still holds, without waiting for a change.

run judges its conditions in the view --view names, the player view by default. In the player view a condition reads exactly what an alert rule may watch; in the omniscient view it may read any observable. A condition on an observable is written, checked and judged as an alert condition is, so a player observable reads alike in an alert rule and in a stop condition.

A run steps at least one tick: time= at or before the game's time, and for= under one second, are refused invalid_condition. A refused condition (invalid_condition, unknown_observable) steps no tick and leaves the save unchanged.

run returns the stop reason, the tick, and the notices emitted since it started.

## TECHNICAL INTERFACE
archgm author run <game.json> --until <condition> [--until ...] [--view player|omniscient].

## EXPECTATION
Each condition stops the run at the first tick it holds, a condition on an observable at the first minute's end it holds (a condition on money, cash, mrr or unbilled, also right after a tick with a cash batch, so unbilled<0.01 over a 1st stops right after the billing tick), including one already true when the run starts; in the player view a condition reads only player observables; a refused condition steps no tick and leaves the save unchanged.
