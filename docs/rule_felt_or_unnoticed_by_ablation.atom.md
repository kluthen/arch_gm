---
id: rule_felt_or_unnoticed_by_ablation
status: STABLE
layer: BUSINESS
version: 0.3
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
For an event e, the idle run (all events) and the ablation run (all events but e) are compared at every minute's end, up to the earlier of their ends, on the whole customer state of every segment (satisfaction and what customers remember, customers, customers won, lost and not won, accounts, delay lines and pushes, the reputation) and on the cash. unnoticed holds when that state is bit-identical and the cash the same at every minute (exact equality is meaningful because the engine is deterministic). felt holds when some segment's remembered satisfaction differs by at least 0.01 at some minute, or a customer count, the customers not won, an account's outcome or the cash differs. Anything in between is neither, and the validator rejects it ("the crash at 08:58 is barely felt: move it, or declare it unnoticed and move it out of active hours"). For the simplest models the remembered satisfaction is the satisfaction stock, so their verdicts are unchanged.

## TECHNICAL INTERFACE
Validator stage 6; each event's felt measurement in the report.

## EXPECTATION
A crash at night declared unnoticed passes; the same crash declared felt fails; a barely-felt crash is rejected as ambiguous; a crash felt by one segment and not by another is felt.
