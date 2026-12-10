---
id: api_hardware_game_surface
status: REVIEW
dependents: []
human_name: What events and actions change of the hardware
priority: 2
version: 0.4
parents:
  - [[req_parts_and_failures]]
  - [[rule_event_target_and_expect_by_kind]]
  - [[rule_network_outage_event]]
  - [[rule_part_failure_event]]
  - [[rule_power_cut_event]]
type: API
layer: ARCHITECTURE
tags: [v0.4, architecture, hardware, registry, events]
---

# What events and actions change of the hardware

## INTENT
Events now and actions in wave 3 change a game's hardware through one surface, fixed before either is built.

## THE RULE / LOGIC
- Event kinds gain two target kinds: TargetPart, a part, its index in the game's part list (specification_hardware_state_section), and TargetSite, a site, its index in hardware.sites. Stage 3 resolves a part target among the hardware block's part ids and a site target among its site ids, as any reference (unknown_reference); the event keeps its target as a string.
- registry.Game gains: FailPart(part int) (effect bool): a working part fails at the current tick, its pending failure dropped, and its consequences follow; a part already failed is left as it is, false. ReplacePart(part int, model string): a new part of that model in the slot, installed now, its generation one more, a new draw from age 0, working; a disk swapped in is not in sync. RestorePart(part int): its generation one more, its install instant kept, a new draw from its current age, working. InstallPart(id string, place PartPlace, at int, model string) (part int): a part of that model, with that id, added to the end of the list at a place, a box (PlaceBox, at its index among the boxes: a power supply) or a site (PlaceSite, at its index among the sites), installed now, generation 0, a new draw from age 0; it returns the new part's index. CutPower(site int, d DurationRange) (effect bool) and StartOutage(site int, d DurationRange) (effect bool): a power cut or a network outage at the site from the current tick (specification_site_power_state).
- A drawn duration (registry.DurationRange{From, To} with From before To, the value of a parameter of type registry.DurationOrRange; a fixed duration has both ends equal) is drawn by the simulation, uniformly in whole seconds over [from, to], both ends included, on the stream power:<event id>:<n>, n the firing's occurrence number counted from 1 (1 for an event that fires once). A fixed duration draws nothing.
- After any of these, in the same tick: the arrays' states, the boxes' states and the earliest pending instant follow. A box whose array is lost or whose last power supply failed goes down through the box state machine (Change: its backlog dropped, its generation bumped, no return); a box down for want of a power supply boots when one is replaced (restarting for its boot time); a replaced disk never boots a box whose array is lost, which needs the reinstall.
- part_failure's Fire calls FailPart; a drawn failure applies through the same path. ReplacePart, RestorePart and InstallPart are built and tested here, and called by wave 3's actions and ticket resolutions.
- Nothing here emits a notice, and a change made through it is no one's (api_entry_state_access).

## TECHNICAL INTERFACE
internal/registry/engine.go: TargetPart, TargetSite, PartPlace, and Game's FailPart, ReplacePart, RestorePart, InstallPart, CutPower, StartOutage; internal/registry/params.go: DurationRange; internal/sim/boxes.go: the adapter; internal/sim/hardware.go (the parts), internal/sim/power.go (CutPower and the drawn duration) and internal/sim/reach.go (StartOutage): their implementations; internal/scenario/semantics.go and internal/sim/state.go: part and site targets resolved.

## EXPECTATION
- A part_failure on a working disk of a raid1 of two degrades the array and returns true; on a failed part it returns false and changes nothing.
- ReplacePart leaves every other part's pending failure unchanged.
- A part_failure naming a box id, or a power_cut naming a part id, is refused with unknown_reference.
