---
id: rule_validator_runs_with_hardware
status: DRAFT
type: RULE
layer: BUSINESS
priority: 2
parents:
  - [[domain_hardware_failure_fairness]]
  - [[req_validator]]
version: 0.4
human_name: Validator runs with hardware
tags: [v0.4, validator, hardware, failures]
dependents:
  - [[specification_run_without_drawn_failures]]
---

# Validator runs with hardware

## INTENT
The game master sees every failure the students will meet, before they meet it.

## THE RULE / LOGIC
The healthy run has no hardware failure, no power cut and no network outage: nothing goes wrong. The idle run has the background failures, and the report lists each one drawn: its instant, the part, its effect. part_failure, power_cut and network_outage are judged felt or unnoticed by ablation, as a crash is.

## TECHNICAL INTERFACE
The validation report's list of drawn hardware failures.

## EXPECTATION
The report of a scenario with a mirrored pair lists every disk failure the idle run draws, and the healthy run reports none.
