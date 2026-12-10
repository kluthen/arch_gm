---
id: rule_event_declares_felt_or_unnoticed
status: STABLE
dependents:
  - [[module_validate]]
  - [[rule_catalogue_change_event]]
  - [[rule_event_target_and_expect_by_kind]]
  - [[rule_network_outage_event]]
  - [[rule_part_failure_event]]
  - [[rule_power_cut_event]]
  - [[specification_event_target_kind]]
type: RULE
version: 0.4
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
Every event declares expect, from the values its kind allows: felt or unnoticed for a crash, a part_failure, a power_cut and a network_outage; felt for a marketing push; offered for an opportunity; unnoticed for a catalogue_change. It is the game master's stated intent. felt and unnoticed are checked by the validator against the event's measured effect on customers; this covers both an event meant to teach by its consequences and one meant to show that only perceived failures count, and catches a "felt" crash that lands at night as surely as an "unnoticed" one that lands at 10 a.m. offered, an opportunity's, is measured and never judged: the offer's accept run says what it does. A catalogue_change's unnoticed is judged only to fire: it changes the shop, never what customers feel.

## TECHNICAL INTERFACE
Scenario event field expect: felt | unnoticed | offered (required; the values allowed depend on the event's kind).

## EXPECTATION
An event without expect, or with a value its kind does not allow, is rejected; an event whose measured effect contradicts its felt or unnoticed declaration fails validation.
