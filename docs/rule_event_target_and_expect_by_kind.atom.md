---
id: rule_event_target_and_expect_by_kind
status: STABLE
layer: BUSINESS
version: 0.5
priority: 2
dependents:
  - [[api_hardware_game_surface]]
  - [[specification_event_target_kind]]
type: RULE
human_name: Event targets and expect by kind
tags: [v0.3, v0.4, events, scenario-format, validator]
parents:
  - [[req_simplest_catalogue]]
  - [[rule_event_declares_felt_or_unnoticed]]
---

# Event targets and expect by kind

## INTENT
Each event kind says what it acts on and what the game master may declare of it, so a scenario cannot be written half-meaningfully.

## THE RULE / LOGIC
An event's target is required or refused by its kind: a crash targets a box, a marketing push a segment, an opportunity nothing, a part_failure a part, a power_cut and a network_outage a site, a catalogue_change nothing, a data_deleted a data, a ransomware nothing, a region_outage nothing, a backup_broken a policy target, a data or an image. Its expect takes only the values its kind allows: felt or unnoticed for a crash, a part_failure, a power_cut and a network_outage; felt for a marketing push; offered for an opportunity; unnoticed for a catalogue_change. Events fire in the queue phase's event class, in file order; so does each occurrence of a background event.

## TECHNICAL INTERFACE
Scenario event fields target and expect.

## EXPECTATION
An opportunity with a target, a marketing push without one, a push declared unnoticed, a crash declared offered, a part_failure targeting a box, a power_cut targeting a part, or a catalogue_change with a target or declared felt, is refused.
