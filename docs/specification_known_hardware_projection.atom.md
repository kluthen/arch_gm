---
id: specification_known_hardware_projection
status: REVIEW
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
- The known-state projection: per site, whether it is known (attended: the player on it or remote hands; or covered by the hardware_health sensor the scenario grants and reached by the player, online(S) from afar or internal(S) on it), and, where known, its power and the end of its battery, each of its parts' status and each of its site boxes' array state (a member failing mid-rebuild beyond the tolerance shows the array lost at once there; a replacement failing within it shows the array degraded at once); plus, wherever the site: the player's place and trip; each part's model and install instant; the spares, the orders in transit and the lines subscribed; each ticket's status and instants; and per box the box action the view shows, its kind and end, among rebuild, reinstall and boot only (the player's own rebuild and reinstall; the boot after a swap the player made, whoever did it, held as the player's in the box's state until it ends or a power loss cuts it; a boot the player did not start only where its site is known; a swap of a site's part, a line or a UPS, marks no box's boot). Unknown values are none, never working. Lists are length-prefixed, so two projections are equal exactly when the player could tell no difference.
- Computed by internal/sim/site/known.go as a function of the state at a tick, never stored: the views read it for the player's hardware fields.
- hardware_rev: after the flow phase of any tick that applied a queue entry (a hardware instant, an event, an action, a billing or any other), changed a box's state in its run phase (a restore or reinstall ending, a region outage ending) or killed a box out of memory, the simulation computes the projection and compares it with the one it kept from the last such tick; when they differ, hardware_rev goes up by one. Nothing else moves it; no event, action or instant calls a hook of its own.
- The player's readings: Game.Value is an observable's value as the player view holds it (a box's sensor readings no data for a minute that ended while the player could not reach the box, recorded per box at each minute's end; a hardware sensor's observables no data while the player cannot reach their site); Game.OmniscientValue is the real value, whatever the player's reach, which the validator reads. The per-box no-data flag is derived again at restore from the boxes' reach at the minute that ended last. A hardware observable exists only on a site the sensor covers, for either view.
- hardware_rev is encoded, last of the hardware section's state (specification_hardware_state_section); the projection kept for the comparison is derived again from the state at restore. A game without a hardware block has neither, and its frames carry no hardware_rev.
- The frame carries hardware_rev in the player view and the omniscient view alike; it is the player's projection in both. Game.HardwareRev() gives it, read by the frame cutter through Session.HardwareRev(); the omniscient view and stream read Game.OmniscientValue.

## TECHNICAL INTERFACE
internal/sim/site/known.go: the projection, its comparison, KnownSite, ShownAction, HardwareRev and the per-box no-data flag; internal/sim/observables.go: Value, OmniscientValue and the hardware observables; internal/sim/site/rebuild.go: the player's-boot flag in a site box's work row; internal/sim/tick.go: the comparison after the flow phase; internal/sim/site/known.go and front.go: hardware_rev in the section; internal/session/observe.go: Session.HardwareRev and the views' readings; internal/stream/frames.go and messages.go: the frame's hardware_rev.

## EXPECTATION
- A failure on an unattended, unsensed site leaves hardware_rev still, unless it halts the player's rebuild: the box's shown action then ends and hardware_rev moves.
- With the sensor and the site reachable, the same failure moves it by one.
- A game restored from its encoding gives the same hardware_rev at every later tick as the game played on.
