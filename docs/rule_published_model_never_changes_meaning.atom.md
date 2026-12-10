---
id: rule_published_model_never_changes_meaning
status: DRAFT
tags: [v0.4, hardware, catalogue]
parents:
  - [[req_hardware_catalogue]]
type: RULE
version: 0.4
priority: 2
human_name: A part model keeps its identity
dependents:
  - [[module_hardware_catalogue]]
layer: BUSINESS
---

# A part model keeps its identity

## INTENT
A scenario's hardware stays what it was written with, while a wrong number can still be put right.

## THE RULE / LOGIC
A part model's id keeps its identity: what it is (its kind, and for a disk its capacity and class) never changes, and a different part is a new model id. Its numbers (price, lead time, life, failure rates) may be corrected in place. The catalogue check lists the scenarios that use each model, so that those a correction touches are validated again; their saves are re-recorded as needed.

## TECHNICAL INTERFACE
archgm hardware check, listing the scenarios using each model.

## EXPECTATION
The check lists, for each model, every committed scenario that uses it.
