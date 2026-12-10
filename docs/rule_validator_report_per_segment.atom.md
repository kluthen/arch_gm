---
id: rule_validator_report_per_segment
status: DRAFT
type: RULE
version: 0.3
priority: 2
human_name: The validation report per segment and renewal
tags: [v0.3, validator]
dependents: []
layer: BUSINESS
parents:
  - [[req_validator]]
  - [[rule_validator_report_contents]]
---

# The validation report per segment and renewal

## INTENT
The game master sees each segment's fate and each renewal's odds, where a renewal teaches.

## THE RULE / LOGIC
The report gives per segment what it gave as one figure for a single segment (the idle run's customers and bad-service customer-minutes, the healthy run's customers, lowest active Apdex, mean response time and settle level of remembered satisfaction), and, for each renewal, the drawn value and the probability in the healthy and the idle runs (in the JSON, for the game master); for an offer, its accept run's outcome and customers beside the idle run's. The per-segment blocks appear only for a scenario not shaped as v0.1's (several segments, a journey mix, peak_end satisfaction or renewals); the renewals and an event's accept run are left out when there are none; so a v0.1-shaped scenario's report is unchanged. Beyond one segment with one journey the healthy run's overall lowest active Apdex and mean response time are null, the per-segment figures carrying them; the text report prints that null as "none (see each segment below)", and no overall figure is defined.

## TECHNICAL INTERFACE
archgm validate output; validation.json.

## EXPECTATION
The report of a fixture with two segments and a renewal matches its expected report, renewal odds included.
