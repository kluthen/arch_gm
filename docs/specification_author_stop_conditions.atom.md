---
id: specification_author_stop_conditions
status: DRAFT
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
- A stop condition is one --until value of archgm author run; a run takes one or more and stops after the first tick at which any of them holds, and always when the game ends. It runs at full speed, past firing alerts unless alert is one of its conditions.
- The forms, and when each is judged:
  - time=<instant>, an RFC 3339 UTC instant: holds at that tick;
  - for=<duration>: holds once that much game time has run since the run started;
  - day-end, month-end: hold at the next 00:00 UTC that ends a day, or a month;
  - notice>=<severity> (info, warning, critical): holds at a tick that emits a notice of at least that severity;
  - alert: holds at alert evaluation, at a tick an alert fires;
  - a metric threshold (app.cpu>80, db.mem>=90) or a metric gap (app.cpu=nodata): judged at each minute sample;
  - customers (customers<9, customers>=20, <segment>.customers): judged when the count changes;
  - cash (cash<100.00): judged after each cash batch.
- The threshold, gap, customers and money forms are written and judged as alert conditions are (specification_alert_conditions: operators <, <=, >, >=; =nodata; a threshold against no data is false; money exact). In the player view a condition may name only a player observable; in the omniscient view it may name any numeric observable, its limit in the observable's unit (journey.apdex<0.85, bakeries.satisfaction<0.7).
- A condition outside these forms is refused before the run steps any tick, with invalid_condition or unknown_observable as alert conditions are, and the save is left as it was.
- The run returns the stop reason (the condition that held, or the game's end), the tick, and the notices emitted since it started.

## TECHNICAL INTERFACE
archgm author run <game.json> --until <condition> [--until ...]; internal/cli/author_run.go; errors invalid_condition, unknown_observable.

## EXPECTATION
- run stops after the first tick a condition holds, each form at its own judgment point, and on an alert only with alert.
- The same save and conditions stop at the same tick on every run.
- A malformed condition, or one naming an observable outside the view, is refused and the save unchanged.
