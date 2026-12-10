---
id: rule_published_model_never_changes_meaning
status: DRAFT
tags: [v0.4, hardware, catalogue]
parents:
  - [[req_hardware_catalogue]]
type: RULE
version: 0.4
priority: 2
human_name: A published part model never changes meaning
dependents: []
layer: BUSINESS
---

# A published part model never changes meaning

## INTENT
A scenario already written keeps the hardware it was tuned for.

## THE RULE / LOGIC
A part model, once published, never changes meaning: a correction, or a new price for everyone, is a new model id. The catalogue check lists which scenarios use each model, since a change to a model a committed scenario uses changes that scenario's hash.

## TECHNICAL INTERFACE
archgm hardware check, listing the scenarios using each model.

## EXPECTATION
The check lists, for each model, every committed scenario that uses it.
