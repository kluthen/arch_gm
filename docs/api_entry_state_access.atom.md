---
id: api_entry_state_access
status: STABLE
parents:
  - [[req_box_states]]
  - [[rule_box_changes_unannounced]]
  - [[rule_player_action_replaces_pending_recovery]]
dependents: []
type: API
version: 0.4
human_name: The game state the entries reach: box states and changes
tags: [v0.1, architecture, catalogue, box-states]
layer: ARCHITECTURE
priority: 2
---

# The game state the entries reach: box states and changes

## INTENT
Entries change the game only through a narrow surface the simulation implements, so the box state machine stays the simulation's and no entry can break it.

## THE RULE / LOGIC
- Game is the interface the simulation passes to Action.Apply and EventKind.Fire. Its methods: Tick() int64, the tick being processed; BoxState(box int) BoxState; BoxSize(box int) string, the box's current size id; BootTime(box int) time.Duration, from its component's parameters; Change(box int, c BoxChange); StartPush(segment int, p Push), which starts a marketing push on the segment from the current tick (specification_marketing_push_state), and is callable only from an event's Fire, the push's origin being the event being fired; OpenOffer(), which opens the offer of the event being fired at the current tick (specification_offer_state), callable only from an event's Fire. The hardware (api_hardware_game_surface): FailPart(part int) (effect bool), ReplacePart(part int, model string), RestorePart(part int), InstallPart(id string, place PartPlace, at int, model string) (part int); CutPower(site int, d DurationRange) (effect bool) and StartOutage(site int, d DurationRange) (effect bool), a drawn duration drawn on the stream of the event being fired and its occurrence, so callable only from an event's Fire; ChangeModel(model string, c ModelChange), which sets each field c gives on the shop's model of that id from the current tick (specification_shop_state).
- A box is addressed by its index in the scenario's order of boxes, the index the ledger uses, a segment by its index in the scenario's order of segments, a part by its index in the game's part list (specification_hardware_state_section), a site by its index in hardware.sites, a model by its id; the simulation resolves an action's or an event's target id to it.
- BoxState is one of BoxUp, BoxDown, BoxRestarting, BoxResizing.
- BoxChange holds To (down, restarting or resizing), For (time.Duration until the box is back up; 0 means no scheduled return, as for a manual crash) and Size (for resizing only, the new size id).
- Change is the simulation's box state machine: from the current tick the box is in state To, its backlog is dropped, and its generation counter is bumped so that every completion scheduled before is ignored (a pending auto-recovery or out-of-memory restart is replaced). When For is above 0 an internal completion is queued that brings the box up For later. A resize meters and bills the box at Size from the current tick and brings it up at Size.
- Who made a change is the simulation's to know, never the entry's: a change made inside Action.Apply is the player's own (shown in progress while it runs, its completion announced by action_completed); a change made inside EventKind.Fire, and the simulation's own out-of-memory restart, are no one's, and nothing announces them.
- Entries get no other access: no customer, cash or hidden quantity is reachable through Game; StartPush adds visitors and OpenOffer adds an offer, neither reads a figure; the hardware methods change parts, a site's power or network, or the shop, and emit no notice. Objectives and sensors receive their inputs as values (api_registry_entry_interfaces). An offer's effects act on the game through registry.EffectGame alone, never through Game (specification_offer_effects_registry).

## TECHNICAL INTERFACE
internal/registry/engine.go: Game, BoxState and its four values, BoxChange, Push, PartPlace, ModelChange; internal/registry/params.go: DurationRange. Implemented in internal/sim/boxes.go by an adapter the simulation hands each Action.Apply and EventKind.Fire call, which knows whether the change it makes is the player's.

## EXPECTATION
- A restart applied during an auto-recovery wait brings the box up after its boot time; the stale recovery changes nothing.
- A crash, an out-of-memory restart and an auto-recovery emit no notice; the completion of a player's restart or resize emits action_completed.
- A resize bills the box at its new size from the tick it is applied.
