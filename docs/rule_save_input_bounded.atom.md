---
id: rule_save_input_bounded
status: STABLE
type: RULE
layer: BUSINESS
version: 0.1
human_name: A save is read as bounded, strict JSON
priority: 2
tags: [v0.1, saves, guards]
parents:
  - [[req_save_and_replay]]
dependents:
  - [[module_save]]
---

# A save is read as bounded, strict JSON

## INTENT
A corrupt or hostile save cannot exhaust or confuse the engine.

## THE RULE / LOGIC
A save is read like a scenario given as JSON: at most 16 MiB, size-checked before parsing, unknown fields refused, nothing allowed after the document.

## TECHNICAL INTERFACE
Every command and route that loads a save.

## EXPECTATION
A save over 16 MiB, with an unknown field, or with trailing data is refused.
