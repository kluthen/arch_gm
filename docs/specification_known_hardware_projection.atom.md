---
id: specification_known_hardware_projection
status: DRAFT
parents:
  - [[rule_hardware_health_sensor]]
  - [[rule_hardware_rev_moves_on_known_change]]
  - [[rule_hardware_status_known_only_where_someone_looks]]
tags: [v0.4, architecture, hardware, visibility, stream, state-encoding]
dependents: []
layer: ARCHITECTURE
priority: 2
human_name: What the player can know of the hardware
type: SPECIFICATION
version: 0.4
---

# What the player can know of the hardware

## INTENT
What the player can know of the hardware is one projection of the state, computed in one place, and hardware_rev follows it, so no chunk that changes hardware has to remember to signal it.

## THE RULE / LOGIC
- The known-state projection: per site, whether it is known (attended: the player on it or remote hands; or covered by the hardware_health sensor the scenario grants and reached by the player, online(S) from afar or internal(S) on it), and, where known, each of its parts' status, each of its boxes' array state and its power; plus, wherever the site, the orders delivered, the tickets' statuses and the box actions the view shows (the player's own rebuild and reinstall; the boot after a swap the player made, whoever did it, held as the player's in the box's state until it ends or a power loss cuts it; a boot the player did not start only where its site is known), each with its kind and end. Unknown values are none, never working.
- Computed by internal/sim/known.go as a function of the state at a tick, never stored: the views read it for the player's hardware fields.
- hardware_rev: after the queue phase of any tick in which a hardware instant applied, a hardware event fired, a hardware action applied or the player's location changed, the simulation computes the projection and compares it with the one it kept from the last such tick; when they differ, hardware_rev goes up by one. Nothing else moves it; no event, action or instant calls a hook of its own.
- hardware_rev is encoded, last of the hardware section's state (specification_hardware_state_section); the projection kept for the comparison is derived again from the state at restore. A game without a hardware block has neither, and its frames carry no hardware_rev.
- The frame carries hardware_rev in the player view and the omniscient view alike; it is the player's projection in both.

## TECHNICAL INTERFACE
internal/sim/known.go: the projection and its comparison; internal/sim/tick.go: the comparison after the queue phase; internal/sim/hardware.go: hardware_rev in the section; the stream's frame: hardware_rev.

## EXPECTATION
- A failure on an unattended, unsensed site moves nothing the projection holds and leaves hardware_rev still.
- With the sensor and the site reachable, the same failure moves it by one.
- A game restored from its encoding gives the same hardware_rev at every later tick as the game played on.
