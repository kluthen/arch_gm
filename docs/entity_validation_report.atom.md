---
id: entity_validation_report
status: STABLE
human_name: The validation report document and its schema
tags: [v0.1, architecture, validator]
dependents: []
type: ENTITY
version: 0.1
parents:
  - [[req_headless_tools]]
  - [[req_validator]]
  - [[rule_validator_report_contents]]
layer: ARCHITECTURE
priority: 2
---

# The validation report document and its schema

## INTENT
The validator's verdict and what it measured are one document, the same as text or JSON, stored with the scenario and checked by a published schema, so the game master and their tools read the same report.

## THE RULE / LOGIC
- The report's fields, in this order, which is the JSON's key order:
  - format, the text archgm/validation-report; version, 1; engine, the engine version that wrote it.
  - scenario: id and sha256 (the scenario hash) once stages 1 to 3 have passed, else null.
  - valid; stage, the last stage run (7 when valid).
  - findings: each stage, code, path, line, column and message; [] when valid.
  - idle: outcome, reason, end, cash, lowest_balance, lowest_balance_at, customers (every segment's, at the end), bad_service_customer_minutes (summed over the segments); in a per-segment report, segments: per segment in scenario order, id, customers, bad_service_customer_minutes.
  - runway_months: a number, or null when the monthly costs at the start are zero or less.
  - healthy: outcome, reason, customers, lowest_active_apdex (null without an active minute), mean_response_time (seconds, null without traffic), settle_level; lowest_active_apdex and mean_response_time are null in any scenario but one segment with one journey. In a per-segment report, segments: per segment in scenario order, id, customers, lowest_active_apdex, mean_response_time (each null as above, for that segment) and settle_level, the settle level of its remembered satisfaction.
  - A report is per segment when the scenario is not shaped as v0.1's: more than one segment, or a segment whose journey model is not request_response, whose satisfaction model is peak_end, or which has a renewal trait. A v0.1-shaped scenario's report has no segments blocks, so its JSON is as before.
  - events: per event in file order, id, kind, target, expect, windowed, tick, time, outcome, measured (felt, unnoticed or barely_felt), max_satisfaction_difference, customers_lost, and, for an event declared offered that fired in the idle run, accept: its accept run's outcome, reason, end and customers. An offered event's measure is reported, never judged. A background event's tick is its first occurrence's and its outcome its occurrences' summed (fired with effect if one was). A conditional event that did not fire in the idle run is left out of the list; its warning names it.
  - renewals: every contract renewal decided in the healthy or the idle run, the healthy run's in the order decided then those only the idle run decided: segment, account, renewal (its rank for that account, from 1), and healthy and idle, each the run's draw (time, drawn, probability, renewed) or null when that run did not decide it. Left out of the JSON when no renewal was decided, so a report without contract segments is as before.
  - map, in the idle and the healthy summary, absent when the run has none of the figures below: the run's figures of the map, each list absent when empty: journeys (per journey that requires another, its id and most_blocked, the most requests blocked in a minute, null when no minute measured it), workloads (per workload, its id and lowest_success, its lowest minute's success, null without traffic), third_parties (per third party, its id and the events it lost over the run) and io_boxes (per box whose calls meet an I/O queue, its id, highest_busy and highest_backlog at a minute's end); an I/O box is one whose steps give io_ops (when a backup can run, every box whose kind has I/O: not yet built).
  - hardware, for a scenario with a hardware block, absent without one: failures, the idle run's drawn part failures in the order they happened, each time (an instant), part (its id) and effect (array_degraded, array_lost, box_down, site_unreachable, site_offline, ups_down or none); [] when none.
  - loads, the healthy run's, absent when empty: per box that two or more sources call, in the boxes' scenario order, its sources in the call trees' order, each with its calls_share over the healthy run and, for each resource the box has and a call uses, its cpu_share, io_share and memory_share at the box's own peak of that resource.
  - warnings: each code, one of the validator's warning codes (module_validate), circular_dependency (one per group of boxes that call each other round), unused_box, unused_line, heavy_hitter (one per source and box), peak_end_with_simplest_models, conditional_event_not_fired, felt_event_unheard, account_not_renewed_in_healthy_run, push_converts_nobody, segment_never_active, offer_accept_run_lost and the hardware warnings hw_unrepairable, hw_priced_size, hw_past_retirement, hw_hidden_model and hw_cuts_no_ups among them, and message; [] when none.
  - idle, runway_months, healthy and events are null unless the scenario is valid.
- Values: money as a decimal string with the currency's two decimals; instants in RFC 3339 UTC, whole seconds; counts and ticks as JSON integers; measures as JSON numbers in their shortest exact form.
- Written as JSON indented by two spaces, keys in the type's order, HTML escaping off, with a final newline; an empty list is [], never null.
- The text output gives the same content in readable lines, instants in UTC and in each segment's local time. An event line names its target after "on", and a targetless event's line (an opportunity, a catalogue_change) has no "on"; with a hardware block, the drawn failures follow the events, each "<part> fails at <instant>: <effect>", or a line saying none.
- Display rounding: the text output and every finding's and warning's message print each measure rounded half away from zero from its exact value, to four decimals for a fraction of one (an Apdex, a satisfaction, the settle level, a satisfaction difference, an adequacy, a churn threshold), three for seconds (a response time), one for months (the runway, the game's length) and for customer-minutes; a nonzero measure that rounds to zero prints as the smallest step at its decimals after < (< 0.0001 for a fraction of one), or after > and a minus sign when negative (> -0.0001). The JSON's numeric fields keep full precision, and warnings and verdicts compare the full values, never the printed ones.
- The schema: generated from the report's Go types (JSON Schema draft 2020-12), printed by archgm schema validation-report, committed as schema/validation-report-v1.schema.json and regenerated by make generate with the other schemas.

## TECHNICAL INTERFACE
internal/validate/report.go: the report's types and their text and JSON writers; internal/validate/schema.go: the schema's generator, validate.Schema(); schema/validation-report-v1.schema.json; archgm schema validation-report (internal/cli/schema.go); scenarios/<id>/validation.json.

## EXPECTATION
- A valid fixture's report matches its expected report.
- Every report validates against the committed schema, and the committed schema is what archgm schema validation-report prints.
- An invalid scenario's report has its findings and null summaries.
- The text report prints customer-minutes to one decimal, an Apdex to four, and < 0.0001 for a tiny nonzero difference, while the JSON's numbers are unchanged.
