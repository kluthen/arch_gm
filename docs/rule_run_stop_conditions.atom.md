---
id: rule_run_stop_conditions
status: DRAFT
type: RULE
layer: BUSINESS
tags: [v0.1, api, author]
dependents:
  - [[api_author_commands]]
  - [[specification_author_stop_conditions]]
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
run stops after the first tick at which any of its conditions holds, and always when the game ends. Conditions: a game instant (time=2027-01-20T12:00:00Z, at that tick); a duration from now (for=6h); the end of the current day or month (day-end, month-end, at 00:00 UTC); a notice of at least a severity (notice>=warning, as notices are emitted); an alert firing (alert, at alert evaluation); a metric threshold (app.cpu>80, at each minute sample); a metric gap (app.cpu=nodata, at each minute sample); customers (customers<9, when the count changes); cash (cash<100.00, after each cash batch). In the player view a condition reads only player observables; in the omniscient view it may read any numeric observable (journey.apdex<0.85, bakeries.satisfaction<0.7). run returns the stop reason, the tick, and the notices emitted since it started.

## TECHNICAL INTERFACE
archgm author run <game.json> --until <condition> [--until ...].

## EXPECTATION
Each condition stops the run at the first tick it holds; in the player view, a condition can read only player observables.
