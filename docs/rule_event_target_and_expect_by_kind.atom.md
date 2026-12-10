---
id: rule_event_target_and_expect_by_kind
status: DRAFT
layer: BUSINESS
version: 0.3
priority: 2
dependents:
  - [[specification_event_target_kind]]
type: RULE
human_name: Event targets and expect by kind
tags: [v0.3, events, scenario-format, validator]
parents:
  - [[req_simplest_catalogue]]
  - [[rule_event_declares_felt_or_unnoticed]]
---

# Event targets and expect by kind

## INTENT
Each event kind says what it acts on and what the game master may declare of it, so a scenario cannot be written half-meaningfully.

## THE RULE / LOGIC
An event's target is required or refused by its kind: a crash targets a box, a marketing push a segment, an opportunity nothing. Its expect takes only the values its kind allows: felt or unnoticed for a crash, felt for a marketing push, offered for an opportunity. Events fire in the queue phase's event class, in file order; so does each occurrence of a background event.

## TECHNICAL INTERFACE
Scenario event fields target and expect.

## EXPECTATION
An opportunity with a target, a marketing push without one, a push declared unnoticed, or a crash declared offered, is refused.
