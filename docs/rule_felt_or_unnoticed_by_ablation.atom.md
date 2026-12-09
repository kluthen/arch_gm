---
id: rule_felt_or_unnoticed_by_ablation
status: STABLE
layer: BUSINESS
version: 0.1
priority: 2
human_name: Felt or unnoticed, by ablation
tags: [v0.1, validator, events]
dependents:
  - [[module_validate]]
  - [[rule_felt_on_whole_customer_state]]
type: RULE
parents:
  - [[req_validator]]
---

# Felt or unnoticed, by ablation

## INTENT
An event's declared effect on customers is proved by comparing the game with and without it; an ambiguous event teaches nothing.

## THE RULE / LOGIC
For an event e, the idle run (all events) and the ablation run (all events but e) are compared minute by minute, up to the earlier of their ends. unnoticed holds when the two runs have bit-identical satisfaction at every minute, the same customer count at every minute, and the same ledger (exact equality is meaningful because the engine is deterministic). felt holds when satisfaction differs by at least 0.01 at some minute, or the customer count differs at some minute. A smaller difference with identical customer counts is neither, and the validator rejects it ("the crash at 08:58 is barely felt: move it, or declare it unnoticed and move it out of active hours").

## TECHNICAL INTERFACE
Validator stage 6; each event's felt measurement in the report.

## EXPECTATION
A crash at night declared unnoticed passes; the same crash declared felt fails; a barely-felt crash is rejected as ambiguous.
