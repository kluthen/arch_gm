---
id: rule_validator_runs_in_parallel
status: DRAFT
type: RULE
layer: BUSINESS
version: 0.3
priority: 2
human_name: Validator runs in parallel
dependents: []
tags: [v0.3, validator, determinism, performance]
parents:
  - [[req_deterministic_simulation]]
  - [[req_validator]]
---

# Validator runs in parallel

## INTENT
Validating a richer scenario stays quick without giving up determinism.

## THE RULE / LOGIC
The validator's runs (idle, healthy, ablation, accept) are independent and may run in parallel, each on its own goroutine; nothing is shared between runs, and a tick still runs on one goroutine, so every run's result is the same as run alone. Each offer costs one more run.

## TECHNICAL INTERFACE
archgm validate.

## EXPECTATION
The determinism stage passes with the runs in parallel, and the report is identical to the one with the runs in sequence.
