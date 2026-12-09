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
The report gives per segment what it gave as one figure for a single segment, and, for each renewal, the drawn value and the probability in the healthy and the idle runs (in the JSON, for the game master).

## TECHNICAL INTERFACE
archgm validate output; validation.json.

## EXPECTATION
The report of a fixture with two segments and a renewal matches its expected report, renewal odds included.
