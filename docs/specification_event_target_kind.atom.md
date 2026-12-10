---
id: specification_event_target_kind
status: REVIEW
human_name: An event kind's target kind and accepted expect values
type: SPECIFICATION
layer: ARCHITECTURE
tags: [v0.3, events]
version: 0.4
priority: 2
parents:
  - [[rule_event_declares_felt_or_unnoticed]]
  - [[rule_event_target_and_expect_by_kind]]
dependents: []
---

# An event kind's target kind and accepted expect values

## INTENT
Each event kind says what it acts on and what a game master may expect of it, so a scenario's events are checked against their kind and a kind that acts on a segment, or on nothing, fits beside the crash without changing it.

## THE RULE / LOGIC
- Every event kind's registry entry declares its target kind, one of box, segment, part, site and none, and the expect values it accepts: crash, box with felt and unnoticed; part_failure, part with felt and unnoticed; power_cut and network_outage, site with felt and unnoticed.
- Stage 3 checks each event against its kind: a target is required for a box, segment, part or site kind (target_required, at the event) and refused for a none kind (target_refused, at its target); a target resolves among the boxes for a box kind, among the segments for a segment kind, among the hardware block's part ids (every site's parts, every box's disks and power supplies) for a part kind and among its site ids for a site kind, as any reference does (unknown_reference; none resolves without a hardware block); an expect outside the kind's values is refused (expect_not_for_kind, at its expect).
- The scenario's event keeps its fields: target a string, optional in the format, and expect a string.
- At load each event holds its target's index within its kind's list: a box's index among the boxes, a segment's among the segments, a part's in the game's part list (specification_hardware_state_section), a site's among hardware.sites, -1 for a none kind. Fire receives that index; crash reads it as the box's index, as before.

## TECHNICAL INTERFACE
internal/registry/engine.go: the EventKind entry's target kind and accepted expect values, and Fire(g Game, target int, p Block) (effect bool); internal/scenario/semantics.go: the stage-3 checks; internal/sim/state.go: the events' targets resolved at load.

## EXPECTATION
- Every committed crash scenario validates and plays as before.
- A crash without a target, with a segment as its target, or with expect offered, is refused.
