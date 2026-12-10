---
id: rule_part_failure_event
status: DRAFT
layer: BUSINESS
priority: 2
human_name: Event: a scripted part failure
tags: [v0.4, hardware, failures, events]
parents:
  - [[req_parts_and_failures]]
  - [[rule_event_declares_felt_or_unnoticed]]
dependents:
  - [[api_hardware_game_surface]]
type: RULE
version: 0.4
---

# Event: a scripted part failure

## INTENT
The game master can make a lesson land at a chosen moment, on a chosen part.

## THE RULE / LOGIC
Event kind part_failure targets a part and fails it at its timing; it declares felt or unnoticed, judged by ablation like a crash. A part already failed is unaffected: the event fires without effect. It adds to the background draw, which continues.

## TECHNICAL INTERFACE
Scenario event {kind: part_failure, target: <part id>, timing, expect: felt | unnoticed}.

## EXPECTATION
- A part_failure on a working disk of a mirrored pair degrades the array; on an already failed part it fires without effect.
- The part's own drawn failure still applies after a scripted one is repaired.
