---
id: rule_validator_report_contents
status: STABLE
type: RULE
version: 0.1
tags: [v0.1, validator]
dependents:
  - [[entity_validation_report]]
  - [[module_validate]]
  - [[rule_validator_report_per_segment]]
layer: BUSINESS
priority: 2
human_name: The validation report
parents:
  - [[req_validator]]
---

# The validation report

## INTENT
The game master sees what the scenario will do before anyone plays it.

## THE RULE / LOGIC
The report is readable text by default; --json gives the same content as a JSON document with a committed schema; --write stores the JSON as scenarios/<id>/validation.json. On success it gives: the idle run's summary (outcome, reason, end cash, the lowest balance and when it was reached, customers, bad customer-minutes); the runway at zero customers (the starting cash divided by the monthly costs at the start, hosting at the starting sizes plus recurring expenses, in months); the healthy run's summary (outcome, customers at the end, the lowest minute Apdex in active time, the mean response time, and the settle level of satisfaction: its mean over the run's last seven days); and for each event its drawn tick (windowed events), its fired status and its felt measurement (maximum satisfaction difference, customers lost to it).

## TECHNICAL INTERFACE
archgm validate output; validation.json.

## EXPECTATION
The report of a valid fixture matches its expected report.
