---
id: specification_hardware_state_section
status: REVIEW
priority: 2
tags: [v0.4, architecture, hardware, state-encoding]
dependents: []
human_name: The hardware state section
version: 0.4
parents:
  - [[req_parts_and_failures]]
  - [[rule_part_failure_drawn_once_at_install]]
  - [[rule_state_encoded_only_when_present]]
type: SPECIFICATION
layer: ARCHITECTURE
---

# The hardware state section

## INTENT
Every site and hardware state of a game lives in one optional section of the state encoding, so a game without hardware encodes exactly as before, and a game with hardware restores and replays exactly.

## THE RULE / LOGIC
- One optional section, hardware, registered at the end of the registration order (after push_prospects_lost), present when the scenario has a hardware block. The box section and its closed state code are unchanged.
- The game holds its parts in one list, in the scenario's listing order: each site's parts (switches, lines, UPS, as the file lists them), sites in file order; then each site box's array disks, then its power supplies, boxes in scenario order. A part's index in that list is its address everywhere in the simulation: an event's target, a hardware instant's tie order. A box's support contract is not in the list: it is installed nowhere and never fails. Parts installed during play (Game.InstallPart) are appended to the list after the scenario's, in installation order; each takes the id part-<n> (specification_spares_and_orders_state) and the place its action names, a box or a site.
- Per part of the scenario, in list order: its current model (its index among the scenario's hardware models), its generation (0 for a part present at the start, one more at each repair of its slot), its install instant (seconds from the start, negative for a part installed before it), whether it has failed, and its pending failure tick (-1 for none: failed already, or falling at or past the game's end). Then the parts installed during play, as a length-prefixed sub-list in installation order: per part its id, its place (box or site) and its box's or site's index, then the same fields, then its monthly fee (specification_spares_and_orders_state).
- Per site box, in scenario order: whether its array is lost (set when its failed members exceed its level's tolerance; kept through swaps until the reinstall that brings the box back clears it), and per disk whether it is in sync (false for a disk swapped in and not yet rebuilt).
- Given back by the section, never encoded: each array's state (lost when its lost flag is set; degraded when a member has failed or is not in sync; ok otherwise; rebuilding is the rebuild's own state) and each box's cause (specification_box_cause). The earliest pending hardware instant is derived too (specification_hardware_instants_queue).
- Later state is appended inside the section, in this fixed order, after the parts and the arrays: the sites' power and network state (specification_site_power_state); the shop's models (specification_shop_state); then wave 3's state, in this order: the player's location and trip (specification_player_location_state); the spares, the orders in transit and the lines subscribed (specification_spares_and_orders_state); per site box in scenario order, the count of rebuilds started on it (the n of its stream rebuild:<box>:<n>) and its rebuild or reinstall in progress (none, rebuild or reinstall; when one is, its end tick and, for a rebuild, whether its unrecoverable-read-error draw hit), then whether its boot in progress is the player's (started by the player's swap; cleared when the boot ends or a power loss cuts it); the tickets (specification_suppliers_and_tickets_state); the hardware revision (specification_known_hardware_projection). Inside the section the encoding's primitives apply: a list whose length play changes is length-prefixed, a count the scenario fixes is not.
- Decoding reads the section where the scenario has a hardware block, under the encoding's checks: a model index, a tick or a flag out of range is refused, nothing is left over, and the state re-encodes to the same bytes.

## TECHNICAL INTERFACE
internal/sim/site/parts.go and arrays.go: the part list and the arrays; internal/sim/site/front.go and parts_codec.go: the section's encoder and decoder; internal/sim/site_joins.go and encode.go: its registration in optionalSections; internal/sim/state.go and internal/sim/site/front.go (Hardware.Build): the section built by sim.New from the scenario's hardware block, each part's first draw made there (internal/sim/site/parts.go); internal/sim/site/power.go, shop.go, location.go, orders.go, rebuild.go (each site box's work row: its rebuild count, its work in progress and the player's-boot flag), tickets.go and known.go, all under internal/sim/site (hardware_rev): the parts of the section they add, each with its decoder.

## EXPECTATION
- A scenario without a hardware block encodes byte for byte as before; the golden replays keep their checkpoints.
- A game with hardware restores from its encoding, directly and through a snapshot, to a state that re-encodes to the same bytes, every part's generation and pending failure included.
- A swap changes the swapped part's bytes and its box's array bytes only.
