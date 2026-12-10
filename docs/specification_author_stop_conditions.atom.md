---
id: specification_author_stop_conditions
status: STABLE
human_name: The author run stop-condition grammar
dependents: []
layer: ARCHITECTURE
version: 0.1
priority: 2
tags: [v0.1, architecture, cli, author]
parents:
  - [[rule_run_stop_conditions]]
  - [[rule_stepping_runs_past_alerts]]
type: SPECIFICATION
---

# The author run stop-condition grammar

## INTENT
An author or a test stops a stepped game exactly where something happens, written one way, so the same save and conditions always stop at the same tick.

## THE RULE / LOGIC
- A stop condition is one --until value of archgm author run; a run takes one or more and stops after the first tick at which any of them holds, and always when the game ends. It runs at full speed, past firing alerts unless alert is one of its conditions. It judges its conditions in the view --view names, player or omniscient, the player view by default.
- The forms, and when each is judged:
  - time=<instant>, an RFC 3339 UTC instant in whole seconds: holds at that tick;
  - for=<duration>, a duration written as a scenario's (integer-and-unit parts, whole seconds: 90s, 1h30m, 3d): holds once that much game time has run since the run started;
  - day-end, month-end: hold at the next 00:00 UTC that ends a day, or a month;
  - notice>=<severity> (info, warning, critical): holds at a tick that emits a notice of at least that severity;
  - alert: holds at alert evaluation, at a tick an alert fires;
  - a condition on an observable: a threshold (app.cpu>80, db.mem>=90, customers<9, bakeries.customers<=5, cash<100.00, and in the omniscient view any observable, journey.apdex<0.85) or a gap (app.cpu=nodata): judged at each minute's end, on the values then (a per-tick omniscient quantity as it stands at that tick); a condition on money (cash, mrr, unbilled, <segment>.mrr) is also judged after every tick that ran the cash checks, as the cash objectives are: a tick whose cash batch booked anything (the 1st's billing, or with day-level cash the daily batch at any 00:00 UTC, a minute's first tick), and a tick at which an entry was booked outside a batch (a refund, an offer's payment); every other condition on an observable, <segment>.tickets and social among them, is judged at minute ends only. A customer count changes at a minute's end, but for a contract segment's at a renewal decided in the contract step, which a condition sees at the next minute's end.
- A condition on an observable is written, checked and judged by the alert condition code (specification_alert_conditions), in the run's view: the same operators, limits, refusals and judgment. The player view accepts exactly what an alert rule may watch; the omniscient view accepts any observable. An observable in the number unit, which only the omniscient view holds, takes a decimal limit compared exactly with the value against the binary64 nearest that decimal; =nodata applies to any observable that can lack data, never to the game's business figures; a threshold against no data is false; counts and money compare as exact integers.
- Level-triggered: a condition on an observable holds or not on the values at each point it is judged, whatever it was before; one already true when run starts stops it at the first point it is judged at which it still holds.
- A run steps at least one tick: time= at or before the game's time, and for= under one second, are refused invalid_condition.
- run checks each condition on an observable before stepping with the session's CheckCondition(view, text), and while one is set steps in strides that end at each minute's end, and with a condition on money also right after the tick the game's cash checks next run at (the session's NextCashCheck: the next cash batch, the daily batch with day-level cash, else the month's billing; or the tick the game is at when a queued answer accepts an offer with a cash effect, whose payment runs the checks then), and judges it there with the session's Holds(c): at a minute's end, and for money also after a tick the session's CashChecked reports ran the cash checks.
- A condition outside these forms, or naming an observable outside the view, is refused before the run steps any tick, with invalid_condition or unknown_observable, and the save is left unchanged, byte for byte.
- The run returns the stop reason (the condition that held, or the game's end), the tick, and the notices emitted since it started.

## TECHNICAL INTERFACE
archgm author run <game.json> --until <condition> [--until ...] [--view player|omniscient]; internal/cli/author_run.go; session.Session.CheckCondition, session.Session.Holds, session.Session.CashChecked, session.Session.NextCashBatch, session.Session.NextCashCheck (on sim's Game.CashChecked, Game.NextCashBatch, Game.NextCashCheck); errors invalid_condition, unknown_observable.

## EXPECTATION
- run stops after the first tick a condition holds, each form at its own judgment point, and on an alert only with alert.
- run --view omniscient --until journey.apdex<0.85 stops at the first minute's end whose journey.apdex is below 0.85; the same condition without --view is refused unknown_observable and the save file is unchanged, byte for byte.
- On a game with fewer than 9 customers, customers<9 stops at the next minute's end; cash<100.00 stops right after the cash batch that takes cash below it, a daily batch on any day included (a last_working_day expense line), the save one tick past the batch's tick, and unbilled<0.01 over a 1st right after the billing tick (the save one tick past it); app.cpu>80 and app.cpu=nodata stop at the minute's end they first hold.
- time= at the game's time and for=0s are refused invalid_condition.
- The same save and conditions stop at the same tick on every run.
