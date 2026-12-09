---
id: rule_event_declares_felt_or_unnoticed
status: STABLE
dependents:
  - [[module_validate]]
  - [[rule_event_target_and_expect_by_kind]]
  - [[specification_event_target_kind]]
type: RULE
version: 0.1
tags: [v0.1, catalogue, events, validator]
parents:
  - [[req_simplest_catalogue]]
layer: BUSINESS
priority: 2
human_name: Every event declares whether it is felt
---

# Every event declares whether it is felt

## INTENT
The game master states whether customers should notice each event, and the validator holds them to it.

## THE RULE / LOGIC
Every event declares expect: felt or unnoticed. It is the game master's stated intent, checked by the validator. This covers both an event meant to teach by its consequences and one meant to show that only perceived failures count, and catches a "felt" crash that lands at night as surely as an "unnoticed" one that lands at 10 a.m.

## TECHNICAL INTERFACE
Scenario event field expect: felt | unnoticed (required).

## EXPECTATION
An event without expect is rejected; an event whose measured effect contradicts its declaration fails validation.
